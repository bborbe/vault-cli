// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops

import (
	"bytes"
	"context"
	stderrors "errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"sort"
	"strings"
	"time"

	"github.com/bborbe/errors"
)

// runArchiveCleanup evaluates the fetched snapshot, selects eligible pages and
// either prints the dry-run plan or moves them in batched guarded commits.
func (o *archiveCleanupOperation) runArchiveCleanup(
	ctx context.Context,
	clone archiveClone,
	options ArchiveCleanupOptions,
) (ArchiveCleanupResult, error) {
	now := o.currentDateTime.Now().Time()
	result := ArchiveCleanupResult{Enabled: true, DryRun: options.DryRun}
	snapshot, err := loadArchiveSnapshot(
		ctx, o.git, clone.dir, clone.head,
		options.TasksDir, options.GoalsDir, nil,
	)
	if err != nil {
		return ArchiveCleanupResult{}, err
	}
	candidates, err := evaluateArchiveSnapshot(
		ctx, o.git, clone.dir, clone.head, options, now, snapshot, nil,
	)
	if err != nil {
		return ArchiveCleanupResult{}, err
	}
	candidates = archiveSelectCandidates(candidates, options.MaxPagesPerRun)
	if options.DryRun {
		moves, err := archiveDryRunMoves(ctx, options.TasksDir, candidates)
		if err != nil {
			return ArchiveCleanupResult{}, err
		}
		result.Moves = moves
		return result, nil
	}
	head := clone.head
	for start := 0; start < len(candidates); start += options.MaxPagesPerCommit {
		end := start + options.MaxPagesPerCommit
		if end > len(candidates) {
			end = len(candidates)
		}
		head, err = o.processArchiveBatch(
			ctx, clone, head, options, now, candidates[start:end], &result,
		)
		if err != nil {
			return ArchiveCleanupResult{}, err
		}
	}
	return result, nil
}

// archiveSelectCandidates sorts by filename and applies the per-run limit.
func archiveSelectCandidates(
	candidates []archiveCandidate,
	maxPagesPerRun int,
) []archiveCandidate {
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Name < candidates[j].Name
	})
	if len(candidates) > maxPagesPerRun {
		return candidates[:maxPagesPerRun]
	}
	return candidates
}

// archiveDryRunMoves validates and returns the dry-run plan.
func archiveDryRunMoves(
	ctx context.Context,
	tasksDir string,
	candidates []archiveCandidate,
) ([]ArchiveMove, error) {
	moves := make([]ArchiveMove, 0, len(candidates))
	for _, candidate := range candidates {
		move := candidate.archiveMove()
		if _, _, err := validateArchiveMovePaths(ctx, tasksDir, move); err != nil {
			return nil, err
		}
		moves = append(moves, move)
	}
	return moves, nil
}

// processArchiveBatch guards, commits, pushes and retries one batch.
func (o *archiveCleanupOperation) processArchiveBatch(
	ctx context.Context,
	clone archiveClone,
	head string,
	options ArchiveCleanupOptions,
	now time.Time,
	batch []archiveCandidate,
	result *ArchiveCleanupResult,
) (string, error) {
	remaining := batch
	attempts := 0
	for {
		checked, err := o.recheckArchiveBatch(ctx, clone.dir, head, options, now, remaining)
		if err != nil {
			return head, err
		}
		if len(checked) == 0 {
			return head, nil
		}
		commit, err := buildArchiveCommit(ctx, o.git, clone.dir, head, options.TasksDir, checked)
		if err != nil {
			return head, err
		}
		attempts++
		result.Attempts++
		rejected, err := o.pushArchiveCommit(ctx, clone, commit)
		if err != nil {
			return head, err
		}
		if !rejected {
			result.Pushes++
			archiveRecordMoved(result, checked)
			return commit, nil
		}
		if attempts >= options.MaxAttempts {
			archiveRecordSkipped(result, checked, attempts)
			return head, nil
		}
		head, err = o.retryAfterArchiveRejection(ctx, clone, attempts)
		if err != nil {
			return head, err
		}
		remaining = checked
	}
}

// pushArchiveCommit pushes commit and reports whether the push was rejected.
func (o *archiveCleanupOperation) pushArchiveCommit(
	ctx context.Context,
	clone archiveClone,
	commit string,
) (bool, error) {
	_, stderr, err := o.git.Run(
		ctx, clone.dir, nil, nil,
		"push", "origin", commit+":refs/heads/"+clone.branch,
	)
	if err == nil {
		return false, nil
	}
	if pushErr := archivePushFailure(ctx, err, stderr); pushErr != nil {
		return false, pushErr
	}
	return true, nil
}

// retryAfterArchiveRejection waits, then fetches the new remote head.
func (o *archiveCleanupOperation) retryAfterArchiveRejection(
	ctx context.Context,
	clone archiveClone,
	attempt int,
) (string, error) {
	if err := archiveWaitBeforeRetry(ctx, attempt); err != nil {
		return "", err
	}
	return o.fetchBranch(ctx, clone.dir, clone.branch)
}

// archiveRecordMoved records a successful batch in the result.
func archiveRecordMoved(result *ArchiveCleanupResult, checked []archiveCandidate) {
	result.Moved += len(checked)
	for _, candidate := range checked {
		result.Moves = append(result.Moves, candidate.archiveMove())
	}
}

// archiveRecordSkipped records the pages of an exhausted batch.
func archiveRecordSkipped(
	result *ArchiveCleanupResult,
	checked []archiveCandidate,
	attempts int,
) {
	reason := fmt.Sprintf("push rejected after %d attempts", attempts)
	for _, candidate := range checked {
		result.Skipped = append(
			result.Skipped,
			ArchiveSkipped{Name: candidate.Name, Reason: reason},
		)
	}
}

// recheckArchiveBatch re-evaluates the remaining batch against the head tree.
func (o *archiveCleanupOperation) recheckArchiveBatch(
	ctx context.Context,
	cloneDir string,
	head string,
	options ArchiveCleanupOptions,
	now time.Time,
	batch []archiveCandidate,
) ([]archiveCandidate, error) {
	only := make(map[string]struct{}, len(batch))
	previous := make(map[string]archiveCandidate, len(batch))
	for _, candidate := range batch {
		only[candidate.LivePath] = struct{}{}
		previous[candidate.LivePath] = candidate
	}
	snapshot, err := loadArchiveSnapshot(
		ctx, o.git, cloneDir, head,
		options.TasksDir, options.GoalsDir, only,
	)
	if err != nil {
		return nil, err
	}
	eligible, err := evaluateArchiveSnapshot(
		ctx, o.git, cloneDir, head, options, now, snapshot, previous,
	)
	if err != nil {
		return nil, err
	}
	byPath := make(map[string]archiveCandidate, len(eligible))
	for _, candidate := range eligible {
		byPath[candidate.LivePath] = candidate
	}
	checked := make([]archiveCandidate, 0, len(batch))
	for _, candidate := range batch {
		if updated, ok := byPath[candidate.LivePath]; ok {
			checked = append(checked, updated)
		}
	}
	return checked, nil
}

// buildArchiveCommit builds one commit with plumbing against a temp index.
func buildArchiveCommit(
	ctx context.Context,
	git ArchiveGitRunner,
	cloneDir string,
	head string,
	tasksDir string,
	pages []archiveCandidate,
) (string, error) {
	indexPath, err := archiveTempIndexPath(ctx, cloneDir)
	if err != nil {
		return "", err
	}
	defer func() { _ = os.Remove(indexPath) }()
	env := archivePlumbingEnv(indexPath)
	if _, stderr, err := git.Run(ctx, cloneDir, env, nil, "read-tree", head); err != nil {
		return "", archiveGitError(ctx, err, stderr, "git read-tree "+head)
	}
	indexInfo, err := archiveIndexInfo(ctx, tasksDir, pages)
	if err != nil {
		return "", err
	}
	if _, stderr, err := git.Run(
		ctx, cloneDir, env, indexInfo, "update-index", "--index-info",
	); err != nil {
		return "", archiveGitError(ctx, err, stderr, "git update-index --index-info")
	}
	treeOut, stderr, err := git.Run(ctx, cloneDir, env, nil, "write-tree")
	if err != nil {
		return "", archiveGitError(ctx, err, stderr, "git write-tree")
	}
	treeSHA := strings.TrimSpace(string(treeOut))
	if treeSHA == "" {
		return "", errors.Errorf(ctx, "git write-tree returned an empty tree")
	}
	message := fmt.Sprintf("archive: move %d page(s)", len(pages))
	commitOut, stderr, err := git.Run(
		ctx, cloneDir, env, nil,
		"commit-tree", treeSHA, "-p", head, "-m", message,
	)
	if err != nil {
		return "", archiveGitError(ctx, err, stderr, "git commit-tree")
	}
	commitSHA := strings.TrimSpace(string(commitOut))
	if commitSHA == "" {
		return "", errors.Errorf(ctx, "git commit-tree returned an empty commit")
	}
	return commitSHA, nil
}

// archiveIndexInfo builds the update-index --index-info stdin payload.
func archiveIndexInfo(
	ctx context.Context,
	tasksDir string,
	pages []archiveCandidate,
) ([]byte, error) {
	var buffer bytes.Buffer
	zeroSHA := strings.Repeat("0", 40)
	for _, page := range pages {
		move := page.archiveMove()
		livePath, archivePath, err := validateArchiveMovePaths(ctx, tasksDir, move)
		if err != nil {
			return nil, err
		}
		if livePath != page.LivePath || archivePath != page.ArchivePath {
			return nil, errors.Errorf(
				ctx, "archive move path mismatch: %s -> %s", livePath, archivePath,
			)
		}
		if page.Mode == "" || page.BlobSHA == "" {
			return nil, errors.Errorf(ctx, "archive move missing mode or blob: %s", livePath)
		}
		fmt.Fprintf(&buffer, "0 %s\t%s\n", zeroSHA, livePath)
		fmt.Fprintf(&buffer, "%s %s\t%s\n", page.Mode, page.BlobSHA, archivePath)
	}
	return buffer.Bytes(), nil
}

// archiveTempIndexPath returns a unique, not-yet-existing index file path.
func archiveTempIndexPath(ctx context.Context, cloneDir string) (string, error) {
	file, err := os.CreateTemp(cloneDir, "archive-index-")
	if err != nil {
		return "", errors.Wrap(ctx, err, "create archive temp index")
	}
	name := file.Name()
	if err := file.Close(); err != nil {
		_ = os.Remove(name)
		return "", errors.Wrap(ctx, err, "close archive temp index")
	}
	if err := os.Remove(name); err != nil {
		return "", errors.Wrap(ctx, err, "remove archive temp index")
	}
	return name, nil
}

// archivePlumbingEnv supplies the temp index and a commit identity.
func archivePlumbingEnv(indexPath string) []string {
	return []string{
		"GIT_INDEX_FILE=" + indexPath,
		"GIT_AUTHOR_NAME=vault-cli",
		"GIT_AUTHOR_EMAIL=vault-cli@localhost",
		"GIT_COMMITTER_NAME=vault-cli",
		"GIT_COMMITTER_EMAIL=vault-cli@localhost",
	}
}

// archivePushFailure returns nil for a rejected push and an error otherwise.
func archivePushFailure(ctx context.Context, err error, stderr []byte) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return errors.Wrap(ctx, ctxErr, "archive push canceled")
	}
	var exitErr *exec.ExitError
	if stderrors.As(err, &exitErr) {
		return nil
	}
	var execErr *exec.Error
	if stderrors.As(err, &execErr) {
		return archiveGitError(ctx, err, stderr, "git push origin")
	}
	var pathErr *os.PathError
	if stderrors.As(err, &pathErr) {
		return archiveGitError(ctx, err, stderr, "git push origin")
	}
	return nil
}

// archiveWaitBeforeRetry waits base*2^(attempt-1) plus bounded random jitter.
func archiveWaitBeforeRetry(ctx context.Context, attempt int) error {
	base := 100 * time.Millisecond
	for i := 1; i < attempt; i++ {
		base *= 2
		if base > 30*time.Second {
			base = 30 * time.Second
			break
		}
	}
	//#nosec G404 -- retry jitter spreads retries, not security-sensitive
	jitter := time.Duration(rand.Int63n(int64(base)))
	timer := time.NewTimer(base + jitter)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return errors.Wrap(ctx, ctx.Err(), "archive retry wait canceled")
	case <-timer.C:
		return nil
	}
}
