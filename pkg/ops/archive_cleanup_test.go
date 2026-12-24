// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	libtime "github.com/bborbe/time"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/ops"
)

type archiveGitCall struct {
	dir  string
	args []string
}

type recordingArchiveGitRunner struct {
	inner ops.ArchiveGitRunner
	calls []archiveGitCall
}

func (r *recordingArchiveGitRunner) Run(
	ctx context.Context,
	dir string,
	env []string,
	stdin []byte,
	args ...string,
) ([]byte, []byte, error) {
	r.calls = append(r.calls, archiveGitCall{
		dir:  dir,
		args: append([]string(nil), args...),
	})
	return r.inner.Run(ctx, dir, env, stdin, args...)
}

type archiveFixture struct {
	remoteDir   string
	checkoutDir string
	cacheRoot   string
}

func runArchiveGit(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	Expect(err).To(BeNil(), "git %v in %s failed: %s", args, dir, string(out))
	return string(out)
}

func newArchiveFixture() *archiveFixture {
	tempDir, err := os.MkdirTemp("", "vault-cli-archive-ops-test-*")
	Expect(err).To(BeNil())
	DeferCleanup(func() { _ = os.RemoveAll(tempDir) })

	remoteDir := filepath.Join(tempDir, "remote.git")
	checkoutDir := filepath.Join(tempDir, "checkout")
	cacheRoot := filepath.Join(tempDir, "cache")

	Expect(os.MkdirAll(remoteDir, 0750)).To(Succeed())
	runArchiveGit(remoteDir, "init", "--bare")

	Expect(os.MkdirAll(checkoutDir, 0750)).To(Succeed())
	runArchiveGit(checkoutDir, "init")
	runArchiveGit(checkoutDir, "config", "user.email", "test@example.com")
	runArchiveGit(checkoutDir, "config", "user.name", "Test")
	Expect(os.MkdirAll(filepath.Join(checkoutDir, "Tasks"), 0750)).To(Succeed())
	Expect(
		os.WriteFile(
			filepath.Join(checkoutDir, "Tasks", "Task.md"),
			[]byte("---\nstatus: completed\n---\n"),
			0600,
		),
	).To(Succeed())
	runArchiveGit(checkoutDir, "add", "-A")
	runArchiveGit(checkoutDir, "commit", "-m", "initial")
	branch := strings.TrimSpace(runArchiveGit(checkoutDir, "rev-parse", "--abbrev-ref", "HEAD"))
	runArchiveGit(checkoutDir, "remote", "add", "origin", remoteDir)
	runArchiveGit(checkoutDir, "push", "-u", "origin", branch)

	return &archiveFixture{
		remoteDir:   remoteDir,
		checkoutDir: checkoutDir,
		cacheRoot:   cacheRoot,
	}
}

func archiveValidOptions(fixture *archiveFixture) ops.ArchiveCleanupOptions {
	return ops.ArchiveCleanupOptions{
		VaultPath:         fixture.checkoutDir,
		VaultName:         "test",
		TasksDir:          "Tasks",
		GoalsDir:          "Goals",
		Enabled:           true,
		AfterDays:         7,
		DryRun:            true,
		MaxPagesPerCommit: 200,
		MaxPagesPerRun:    1000,
		MaxAttempts:       5,
		CacheRoot:         fixture.cacheRoot,
	}
}

var _ = Describe("Archive cleanup operation", func() {
	var ctx context.Context

	BeforeEach(func() {
		ctx = context.Background()
	})

	Context("Archive cleanup disabled", func() {
		It("Archive cleanup disabled returns Enabled false without invoking git", func() {
			runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}
			operation := ops.NewArchiveCleanupOperation(libtime.NewCurrentDateTime(), runner)

			result, err := operation.Execute(ctx, ops.ArchiveCleanupOptions{Enabled: false})

			Expect(err).To(BeNil())
			Expect(result.Enabled).To(BeFalse())
			Expect(runner.calls).To(BeEmpty())
		})
	})

	Context("Archive cleanup dry run", func() {
		It("Archive cleanup dry run fetches into cache clone and leaves checkout untouched", func() {
			fixture := newArchiveFixture()
			runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}
			operation := ops.NewArchiveCleanupOperation(libtime.NewCurrentDateTime(), runner)

			statusBefore := runArchiveGit(fixture.checkoutDir, "status", "--porcelain")
			logBefore := runArchiveGit(fixture.checkoutDir, "log", "--oneline")
			remoteBefore := runArchiveGit(fixture.remoteDir, "rev-list", "--all", "--count")

			result, err := operation.Execute(ctx, archiveValidOptions(fixture))

			Expect(err).To(BeNil())
			Expect(result.Enabled).To(BeTrue())
			Expect(result.DryRun).To(BeTrue())
			Expect(result.Moved).To(Equal(0))
			Expect(result.Pushes).To(Equal(0))
			Expect(result.Attempts).To(Equal(0))

			cloneDir := filepath.Join(fixture.cacheRoot, "test")
			info, statErr := os.Stat(cloneDir)
			Expect(statErr).To(BeNil())
			Expect(info.IsDir()).To(BeTrue())

			fetched := false
			for _, call := range runner.calls {
				for _, arg := range call.args {
					Expect(arg).NotTo(Equal("reset"))
					Expect(arg).NotTo(Equal("checkout"))
					Expect(arg).NotTo(Equal("clean"))
				}
				if call.dir == fixture.checkoutDir {
					Expect(archiveReadOnlyCall(call.args)).To(
						BeTrue(),
						"unexpected call in vault checkout: %v",
						call.args,
					)
				}
				if call.dir == cloneDir && len(call.args) > 0 && call.args[0] == "fetch" {
					fetched = true
				}
			}
			Expect(fetched).To(BeTrue())

			Expect(runArchiveGit(fixture.checkoutDir, "status", "--porcelain")).To(Equal(statusBefore))
			Expect(runArchiveGit(fixture.checkoutDir, "log", "--oneline")).To(Equal(logBefore))
			Expect(runArchiveGit(fixture.remoteDir, "rev-list", "--all", "--count")).To(Equal(remoteBefore))
		})
	})

	Context("Archive cleanup option validation", func() {
		It("Archive cleanup rejects AfterDays zero", func() {
			fixture := newArchiveFixture()
			runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}
			operation := ops.NewArchiveCleanupOperation(libtime.NewCurrentDateTime(), runner)
			options := archiveValidOptions(fixture)
			options.AfterDays = 0

			_, err := operation.Execute(ctx, options)

			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(ContainSubstring("after_days"))
			Expect(runner.calls).To(BeEmpty())
		})

		It("Archive cleanup rejects MaxPagesPerCommit zero", func() {
			fixture := newArchiveFixture()
			runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}
			operation := ops.NewArchiveCleanupOperation(libtime.NewCurrentDateTime(), runner)
			options := archiveValidOptions(fixture)
			options.MaxPagesPerCommit = 0

			_, err := operation.Execute(ctx, options)

			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(ContainSubstring("max-pages-per-commit"))
			Expect(runner.calls).To(BeEmpty())
		})

		It("Archive cleanup rejects MaxPagesPerRun zero", func() {
			fixture := newArchiveFixture()
			runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}
			operation := ops.NewArchiveCleanupOperation(libtime.NewCurrentDateTime(), runner)
			options := archiveValidOptions(fixture)
			options.MaxPagesPerRun = 0

			_, err := operation.Execute(ctx, options)

			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(ContainSubstring("max-pages-per-run"))
			Expect(runner.calls).To(BeEmpty())
		})

		It("Archive cleanup rejects MaxAttempts zero", func() {
			fixture := newArchiveFixture()
			runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}
			operation := ops.NewArchiveCleanupOperation(libtime.NewCurrentDateTime(), runner)
			options := archiveValidOptions(fixture)
			options.MaxAttempts = 0

			_, err := operation.Execute(ctx, options)

			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(ContainSubstring("max-attempts"))
			Expect(runner.calls).To(BeEmpty())
		})
	})
})

// archiveReadOnlyCall reports whether args is one of the two read-only
// subcommands allowed in the vault checkout.
func archiveReadOnlyCall(args []string) bool {
	if len(args) >= 2 && args[0] == "config" && args[1] == "--get" {
		return true
	}
	return len(args) == 3 &&
		args[0] == "rev-parse" &&
		args[1] == "--abbrev-ref" &&
		args[2] == "HEAD"
}
