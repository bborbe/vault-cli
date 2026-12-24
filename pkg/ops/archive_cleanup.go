// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/bborbe/errors"
	libtime "github.com/bborbe/time"
)

// ArchiveGitRunner runs git with a literal argv (never through a shell).
// dir is the working directory; env is appended to os.Environ(); stdin is
// passed to the command. stdout and stderr are returned separately even on
// error. The command must use exec.CommandContext so ctx cancellation kills it.
type ArchiveGitRunner interface {
	Run(
		ctx context.Context,
		dir string,
		env []string,
		stdin []byte,
		args ...string,
	) (stdout []byte, stderr []byte, err error)
}

// NewExecArchiveGitRunner returns the real git runner.
func NewExecArchiveGitRunner() ArchiveGitRunner {
	return &execArchiveGitRunner{}
}

type execArchiveGitRunner struct{}

// Run executes git with a literal argv, capturing stdout and stderr separately.
func (r *execArchiveGitRunner) Run(
	ctx context.Context,
	dir string,
	env []string,
	stdin []byte,
	args ...string,
) ([]byte, []byte, error) {
	//#nosec G204 -- git argv is literal, never passed through a shell
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}

// ArchiveCleanupOptions configures one archive cleanup run.
type ArchiveCleanupOptions struct {
	VaultPath         string
	VaultName         string
	TasksDir          string
	GoalsDir          string
	Enabled           bool
	AfterDays         int
	DryRun            bool
	MaxPagesPerCommit int
	MaxPagesPerRun    int
	MaxAttempts       int
	// CacheRoot is the base archive cache directory; the cache clone lives at
	// <CacheRoot>/<VaultName>. Empty means the default base:
	// $XDG_CACHE_HOME/vault-cli/archive when XDG_CACHE_HOME is non-empty,
	// otherwise $HOME/.cache/vault-cli/archive.
	CacheRoot string
}

// ArchiveMove is one page move. From and To are relative to tasks_dir.
type ArchiveMove struct {
	Name       string `json:"name"`
	From       string `json:"from"`
	To         string `json:"to"`
	FinishDate string `json:"finish_date"`
}

// ArchiveSkipped reports a page the run could not place.
type ArchiveSkipped struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// ArchiveCleanupResult is the structured outcome of one run.
type ArchiveCleanupResult struct {
	Enabled        bool             `json:"enabled"`
	DryRun         bool             `json:"dry_run"`
	Moved          int              `json:"moved"`
	Pushes         int              `json:"pushes"`
	Attempts       int              `json:"attempts"`
	ElapsedSeconds float64          `json:"elapsed_seconds"`
	Moves          []ArchiveMove    `json:"moves,omitempty"`
	Skipped        []ArchiveSkipped `json:"skipped,omitempty"`
}

// ArchiveCleanupOperation moves eligible finished task pages into dated archive folders.
type ArchiveCleanupOperation interface {
	Execute(ctx context.Context, options ArchiveCleanupOptions) (ArchiveCleanupResult, error)
}

// NewArchiveCleanupOperation creates the operation. currentDateTime supplies
// "now" for eligibility; git runs through the injected runner.
func NewArchiveCleanupOperation(
	currentDateTime libtime.CurrentDateTime,
	git ArchiveGitRunner,
) ArchiveCleanupOperation {
	return &archiveCleanupOperation{
		currentDateTime: currentDateTime,
		git:             git,
	}
}

type archiveCleanupOperation struct {
	currentDateTime libtime.CurrentDateTime
	git             ArchiveGitRunner
}

// Execute validates the options, prepares the bare cache clone, fetches the
// vault's branch into it and runs the archive cleanup. No mutating git command
// runs in the vault checkout.
func (o *archiveCleanupOperation) Execute(
	ctx context.Context,
	options ArchiveCleanupOptions,
) (ArchiveCleanupResult, error) {
	start := time.Now()
	if !options.Enabled {
		return ArchiveCleanupResult{Enabled: false}, nil
	}
	if err := validateArchiveCleanupOptions(ctx, options); err != nil {
		return ArchiveCleanupResult{}, err
	}
	clone, err := o.prepareCacheClone(ctx, options)
	if err != nil {
		return ArchiveCleanupResult{}, err
	}
	result, err := o.runArchiveCleanup(ctx, clone, options)
	if err != nil {
		return ArchiveCleanupResult{}, err
	}
	result.ElapsedSeconds = time.Since(start).Seconds()
	return result, nil
}

// archiveClone names the bare cache clone prepared for one cleanup run.
type archiveClone struct {
	dir    string
	branch string
	head   string
}

// validateArchiveCleanupOptions rejects non-positive limits before any git call.
func validateArchiveCleanupOptions(ctx context.Context, options ArchiveCleanupOptions) error {
	if options.AfterDays < 1 {
		return errors.Errorf(ctx, "archive.after_days must be at least 1")
	}
	if options.MaxPagesPerCommit < 1 {
		return errors.Errorf(ctx, "--max-pages-per-commit must be at least 1")
	}
	if options.MaxPagesPerRun < 1 {
		return errors.Errorf(ctx, "--max-pages-per-run must be at least 1")
	}
	if options.MaxAttempts < 1 {
		return errors.Errorf(ctx, "--max-attempts must be at least 1")
	}
	return nil
}

// prepareCacheClone reads the remote URL and branch from the vault checkout
// read-only, then creates or updates the bare cache clone and fetches the branch.
func (o *archiveCleanupOperation) prepareCacheClone(
	ctx context.Context,
	options ArchiveCleanupOptions,
) (archiveClone, error) {
	remoteURL, err := o.readRemoteURL(ctx, options.VaultPath)
	if err != nil {
		return archiveClone{}, err
	}
	branch, err := o.readBranch(ctx, options.VaultPath)
	if err != nil {
		return archiveClone{}, err
	}
	cacheBase, err := archiveCacheBaseDir(ctx, options)
	if err != nil {
		return archiveClone{}, err
	}
	cloneDir := filepath.Join(cacheBase, options.VaultName)
	if err := os.MkdirAll(cloneDir, 0700); err != nil {
		return archiveClone{}, errors.Wrapf(ctx, err, "create archive cache dir %s", cloneDir)
	}
	if err := o.ensureOrigin(ctx, cloneDir, remoteURL); err != nil {
		return archiveClone{}, err
	}
	head, err := o.fetchBranch(ctx, cloneDir, branch)
	if err != nil {
		return archiveClone{}, err
	}
	return archiveClone{dir: cloneDir, branch: branch, head: head}, nil
}

// readRemoteURL reads remote.origin.url from the vault checkout read-only.
func (o *archiveCleanupOperation) readRemoteURL(
	ctx context.Context,
	vaultPath string,
) (string, error) {
	stdout, stderr, err := o.git.Run(
		ctx, vaultPath, nil, nil, "config", "--get", "remote.origin.url",
	)
	if err != nil {
		return "", archiveGitError(ctx, err, stderr, "git config remote.origin.url")
	}
	remoteURL := strings.TrimSpace(string(stdout))
	if remoteURL == "" {
		return "", errors.Errorf(ctx, "vault %s: remote.origin.url is empty", vaultPath)
	}
	return remoteURL, nil
}

// readBranch reads the checked-out branch name from the vault checkout read-only.
func (o *archiveCleanupOperation) readBranch(
	ctx context.Context,
	vaultPath string,
) (string, error) {
	stdout, stderr, err := o.git.Run(
		ctx, vaultPath, nil, nil, "rev-parse", "--abbrev-ref", "HEAD",
	)
	if err != nil {
		return "", archiveGitError(ctx, err, stderr, "git rev-parse --abbrev-ref HEAD")
	}
	branch := strings.TrimSpace(string(stdout))
	if branch == "" || branch == "HEAD" {
		return "", errors.Errorf(ctx, "vault %s: cannot determine branch (detached HEAD)", vaultPath)
	}
	return branch, nil
}

// ensureOrigin initializes the bare cache clone when absent and points its
// origin remote at remoteURL.
func (o *archiveCleanupOperation) ensureOrigin(
	ctx context.Context,
	cloneDir string,
	remoteURL string,
) error {
	if !archiveBareRepoExists(cloneDir) {
		if _, stderr, err := o.git.Run(ctx, cloneDir, nil, nil, "init", "--bare"); err != nil {
			return archiveGitError(ctx, err, stderr, "git init --bare")
		}
		if _, stderr, err := o.git.Run(
			ctx, cloneDir, nil, nil, "remote", "add", "origin", remoteURL,
		); err != nil {
			return archiveGitError(ctx, err, stderr, "git remote add origin")
		}
		return nil
	}
	stdout, _, err := o.git.Run(ctx, cloneDir, nil, nil, "remote", "get-url", "origin")
	if err != nil {
		if _, addStderr, addErr := o.git.Run(
			ctx, cloneDir, nil, nil, "remote", "add", "origin", remoteURL,
		); addErr != nil {
			return archiveGitError(ctx, addErr, addStderr, "git remote add origin")
		}
		return nil
	}
	if strings.TrimSpace(string(stdout)) == remoteURL {
		return nil
	}
	if _, setStderr, setErr := o.git.Run(
		ctx, cloneDir, nil, nil, "remote", "set-url", "origin", remoteURL,
	); setErr != nil {
		return archiveGitError(ctx, setErr, setStderr, "git remote set-url origin")
	}
	return nil
}

// fetchBranch fetches branch from origin into the cache clone and resolves the
// fetched head commit.
func (o *archiveCleanupOperation) fetchBranch(
	ctx context.Context,
	cloneDir string,
	branch string,
) (string, error) {
	if _, stderr, err := o.git.Run(
		ctx, cloneDir, nil, nil, "fetch", "origin", branch,
	); err != nil {
		return "", archiveGitError(ctx, err, stderr, "git fetch origin "+branch)
	}
	stdout, stderr, err := o.git.Run(
		ctx, cloneDir, nil, nil, "rev-parse", "FETCH_HEAD",
	)
	if err != nil {
		return "", archiveGitError(ctx, err, stderr, "git rev-parse FETCH_HEAD")
	}
	head := strings.TrimSpace(string(stdout))
	if head == "" {
		return "", errors.Errorf(ctx, "git rev-parse FETCH_HEAD returned an empty commit")
	}
	return head, nil
}

// archiveBareRepoExists reports whether cloneDir already holds a bare repository.
func archiveBareRepoExists(cloneDir string) bool {
	_, err := os.Stat(filepath.Join(cloneDir, "HEAD")) //#nosec G703 -- cloneDir is the archive cache path
	return err == nil
}

// archiveCacheBaseDir resolves the base archive cache directory.
func archiveCacheBaseDir(ctx context.Context, options ArchiveCleanupOptions) (string, error) {
	if options.CacheRoot != "" {
		return options.CacheRoot, nil
	}
	if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
		return filepath.Join(xdg, "vault-cli", "archive"), nil
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", errors.Wrap(ctx, err, "get home directory")
	}
	return filepath.Join(homeDir, ".cache", "vault-cli", "archive"), nil
}

// archiveGitError wraps a git failure, appending the command's stderr when present.
func archiveGitError(ctx context.Context, err error, stderr []byte, what string) error {
	message := strings.TrimSpace(string(stderr))
	if message == "" {
		return errors.Wrapf(ctx, err, "%s", what)
	}
	return errors.Wrapf(ctx, err, "%s: %s", what, message)
}
