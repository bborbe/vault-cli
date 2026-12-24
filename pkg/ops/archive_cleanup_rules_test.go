// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	libtime "github.com/bborbe/time"
	libtimetest "github.com/bborbe/time/test"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/ops"
)

type archiveRulesFixture struct {
	tempDir     string
	remoteDir   string
	checkoutDir string
	cacheRoot   string
	branch      string
	now         libtime.CurrentDateTime
}

func runArchiveGitEnv(dir string, env []string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	Expect(err).To(BeNil(), "git %v in %s failed: %s", args, dir, string(out))
	return string(out)
}

func newArchiveRulesFixture() *archiveRulesFixture {
	tempDir, err := os.MkdirTemp("", "vault-cli-archive-rules-test-*")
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
	branch := strings.TrimSpace(runArchiveGit(checkoutDir, "symbolic-ref", "--short", "HEAD"))
	runArchiveGit(checkoutDir, "remote", "add", "origin", remoteDir)

	now := libtime.NewCurrentDateTime()
	now.SetNow(libtimetest.ParseDateTime("2026-12-23T12:00:00Z"))

	return &archiveRulesFixture{
		tempDir:     tempDir,
		remoteDir:   remoteDir,
		checkoutDir: checkoutDir,
		cacheRoot:   cacheRoot,
		branch:      branch,
		now:         now,
	}
}

func (f *archiveRulesFixture) commitAt(date string, files map[string]string, message string) {
	for pathName, content := range files {
		fullPath := filepath.Join(f.checkoutDir, filepath.FromSlash(pathName))
		Expect(os.MkdirAll(filepath.Dir(fullPath), 0750)).To(Succeed())
		Expect(os.WriteFile(fullPath, []byte(content), 0600)).To(Succeed())
	}
	runArchiveGit(f.checkoutDir, "add", "-A")
	env := []string{
		"GIT_AUTHOR_DATE=" + date,
		"GIT_COMMITTER_DATE=" + date,
	}
	runArchiveGitEnv(f.checkoutDir, env, "commit", "-m", message)
	runArchiveGit(f.checkoutDir, "push", "origin", f.branch)
}

func (f *archiveRulesFixture) options() ops.ArchiveCleanupOptions {
	return ops.ArchiveCleanupOptions{
		VaultPath:         f.checkoutDir,
		VaultName:         "test",
		TasksDir:          "25 Tasks",
		GoalsDir:          "24 Goals",
		Enabled:           true,
		AfterDays:         7,
		DryRun:            false,
		MaxPagesPerCommit: 200,
		MaxPagesPerRun:    1000,
		MaxAttempts:       5,
		CacheRoot:         f.cacheRoot,
	}
}

func (f *archiveRulesFixture) run(
	options ops.ArchiveCleanupOptions,
	runner ops.ArchiveGitRunner,
) (ops.ArchiveCleanupResult, error) {
	operation := ops.NewArchiveCleanupOperation(f.now, runner)
	return operation.Execute(context.Background(), options)
}

func (f *archiveRulesFixture) remotePaths() []string {
	out := strings.TrimSpace(runArchiveGit(f.remoteDir, "ls-tree", "-r", "--name-only", f.branch))
	if out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}

func (f *archiveRulesFixture) remoteContent(pathName string) string {
	return runArchiveGit(f.remoteDir, "show", f.branch+":"+pathName)
}

func (f *archiveRulesFixture) remoteHead() string {
	return strings.TrimSpace(runArchiveGit(f.remoteDir, "rev-parse", f.branch))
}

func (f *archiveRulesFixture) remoteCommitCount() string {
	return strings.TrimSpace(runArchiveGit(f.remoteDir, "rev-list", "--count", f.branch))
}

func (f *archiveRulesFixture) expectMoved(name, content, folder string) {
	archivePath := "25 Tasks/archive/" + folder + "/" + name + ".md"
	livePath := "25 Tasks/" + name + ".md"
	paths := f.remotePaths()
	Expect(paths).To(ContainElement(archivePath))
	Expect(paths).NotTo(ContainElement(livePath))
	Expect(f.remoteContent(archivePath)).To(Equal(content))
}

func (f *archiveRulesFixture) expectNotMoved(name, content string) {
	livePath := "25 Tasks/" + name + ".md"
	paths := f.remotePaths()
	Expect(paths).To(ContainElement(livePath))
	for _, pathName := range paths {
		Expect(strings.HasPrefix(pathName, "25 Tasks/archive/")).To(BeFalse(),
			"unexpected archive path %s", pathName)
	}
	Expect(f.remoteContent(livePath)).To(Equal(content))
}

func archiveCountCalls(calls []archiveGitCall, command string) int {
	count := 0
	for _, call := range calls {
		if len(call.args) > 0 && call.args[0] == command {
			count++
		}
	}
	return count
}

func archiveFallbackCatFileCalls(calls []archiveGitCall) int {
	logIndex := -1
	for index, call := range calls {
		if len(call.args) > 0 && call.args[0] == "log" {
			logIndex = index
			break
		}
	}
	if logIndex < 0 {
		return 0
	}
	count := 0
	for _, call := range calls[logIndex+1:] {
		if len(call.args) == 0 || call.args[0] != "cat-file" {
			break
		}
		count++
	}
	return count
}

var _ = Describe("Archive cleanup eligibility rules", func() {
	var fixture *archiveRulesFixture

	BeforeEach(func() {
		fixture = newArchiveRulesFixture()
	})

	It("Archive cleanup moves completed page older than threshold with completed goal", func() {
		content := "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\ngoals:\n  - \"[[Goal A]]\"\n---\n\nBody A\n"
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/Page A.md": content,
			"24 Goals/Goal A.md": "---\nstatus: completed\n---\n",
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1))
		Expect(result.Pushes).To(Equal(1))
		Expect(result.Attempts).To(Equal(1))
		Expect(result.Skipped).To(BeEmpty())
		Expect(result.Moves).To(HaveLen(1))
		Expect(result.Moves[0]).To(Equal(ops.ArchiveMove{
			Name:       "Page A",
			From:       "Page A.md",
			To:         "archive/2026/12/15/Page A.md",
			FinishDate: "2026-12-15",
		}))
		fixture.expectMoved("Page A", content, "2026/12/15")
		Expect(archiveCountCalls(runner.calls, "log")).To(Equal(0))
	})

	It("Archive cleanup skips completed page 6 days old", func() {
		content := "---\nstatus: completed\ncompleted_date: 2026-12-17T12:00:00Z\n---\n"
		fixture.commitAt("2026-12-17T12:00:00Z", map[string]string{
			"25 Tasks/Recent.md": content,
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(0))
		fixture.expectNotMoved("Recent", content)
	})

	It("Archive cleanup skips completed page exactly 7 days old", func() {
		content := "---\nstatus: completed\ncompleted_date: 2026-12-16T12:00:00Z\n---\n"
		fixture.commitAt("2026-12-16T12:00:00Z", map[string]string{
			"25 Tasks/Exact.md": content,
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(0))
		fixture.expectNotMoved("Exact", content)
	})

	It("Archive cleanup moves aborted page older than threshold with aborted goal", func() {
		content := "---\nstatus: aborted\ncompleted_date: 2026-12-15T12:00:00Z\ngoals:\n  - \"[[Goal B]]\"\n---\n"
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/Aborted.md": content,
			"24 Goals/Goal B.md":  "---\nstatus: aborted\n---\n",
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1))
		fixture.expectMoved("Aborted", content, "2026/12/15")
	})

	It("Archive cleanup skips in_progress page 30 days old", func() {
		content := "---\nstatus: in_progress\ncompleted_date: 2026-11-23T12:00:00Z\n---\n"
		fixture.commitAt("2026-11-23T12:00:00Z", map[string]string{
			"25 Tasks/Active.md": content,
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(0))
		fixture.expectNotMoved("Active", content)
	})

	It("Archive cleanup skips hold page 30 days old", func() {
		content := "---\nstatus: hold\ncompleted_date: 2026-11-23T12:00:00Z\n---\n"
		fixture.commitAt("2026-11-23T12:00:00Z", map[string]string{
			"25 Tasks/Held.md": content,
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(0))
		fixture.expectNotMoved("Held", content)
	})

	It("Archive cleanup skips completed page whose goal is in_progress", func() {
		content := "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\ngoals:\n  - \"[[Goal C]]\"\n---\n"
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/Waiting.md": content,
			"24 Goals/Goal C.md":  "---\nstatus: in_progress\n---\n",
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(0))
		fixture.expectNotMoved("Waiting", content)
	})

	It("Archive cleanup skips completed page whose declared goal file is missing", func() {
		content := "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\ngoals:\n  - \"[[Missing Goal]]\"\n---\n"
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/MissingGoal.md": content,
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(0))
		fixture.expectNotMoved("MissingGoal", content)
	})

	It("Archive cleanup skips page with live lock in the future", func() {
		content := "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\nlock_id: abc\nlock_valid_until: 2026-12-23T13:00:00Z\n---\n"
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/Locked.md": content,
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(0))
		fixture.expectNotMoved("Locked", content)
	})

	It("Archive cleanup skips page with unparseable lock_valid_until", func() {
		content := "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\nlock_id: abc\nlock_valid_until: not-a-time\n---\n"
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/BadLock.md": content,
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(0))
		fixture.expectNotMoved("BadLock", content)
	})

	It("Archive cleanup moves page whose lock expired two hours ago", func() {
		content := "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\nlock_id: abc\nlock_valid_until: 2026-12-23T10:00:00Z\n---\n"
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/ExpiredLock.md": content,
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1))
		fixture.expectMoved("ExpiredLock", content, "2026/12/15")
	})

	It("Archive cleanup moves completed page with no goals", func() {
		content := "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\n---\n"
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/NoGoals.md": content,
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1))
		fixture.expectMoved("NoGoals", content, "2026/12/15")
	})

	It("Archive cleanup skips recurring page", func() {
		content := "---\nstatus: completed\ncompleted_date: 2026-11-23T12:00:00Z\nrecurring: daily\n---\n"
		fixture.commitAt("2026-11-23T12:00:00Z", map[string]string{
			"25 Tasks/Recurring.md": content,
		}, "seed")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(0))
		fixture.expectNotMoved("Recurring", content)
	})

	It("Archive cleanup uses status-setting commit date when completed_date is absent", func() {
		fixture.commitAt("2026-12-10T12:00:00Z", map[string]string{
			"25 Tasks/History.md": "---\nstatus: in_progress\n---\n\nv1\n",
		}, "c1")
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/History.md": "---\nstatus: completed\n---\n\nv1\n",
		}, "c2")
		fixture.commitAt("2026-12-21T12:00:00Z", map[string]string{
			"25 Tasks/History.md": "---\nstatus: completed\n---\n\nv2\n",
		}, "c3")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1))
		fixture.expectMoved("History", "---\nstatus: completed\n---\n\nv2\n", "2026/12/15")
		Expect(archiveCountCalls(runner.calls, "log")).To(Equal(1))
	})

	It("Archive cleanup uses newest commit date when page was added already completed", func() {
		content := "---\nstatus: completed\n---\n\nAdded terminal\n"
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/AddedTerminal.md": content,
		}, "add terminal")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1))
		fixture.expectMoved("AddedTerminal", content, "2026/12/15")
		Expect(archiveCountCalls(runner.calls, "log")).To(Equal(1))
	})

	It("Archive cleanup dry run reports the plan without committing or pushing", func() {
		content := "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\ngoals:\n  - \"[[Goal A]]\"\n---\n\nBody A\n"
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/Page A.md": content,
			"24 Goals/Goal A.md": "---\nstatus: completed\n---\n",
		}, "seed")
		headBefore := fixture.remoteHead()
		pathsBefore := fixture.remotePaths()
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}
		options := fixture.options()
		options.DryRun = true

		result, err := fixture.run(options, runner)

		Expect(err).To(BeNil())
		Expect(result.Enabled).To(BeTrue())
		Expect(result.DryRun).To(BeTrue())
		Expect(result.Moved).To(Equal(0))
		Expect(result.Pushes).To(Equal(0))
		Expect(result.Attempts).To(Equal(0))
		Expect(result.Moves).To(Equal([]ops.ArchiveMove{{
			Name:       "Page A",
			From:       "Page A.md",
			To:         "archive/2026/12/15/Page A.md",
			FinishDate: "2026-12-15",
		}}))
		Expect(fixture.remoteHead()).To(Equal(headBefore))
		Expect(fixture.remotePaths()).To(Equal(pathsBefore))
		for _, call := range runner.calls {
			for _, arg := range call.args {
				Expect(arg).NotTo(BeElementOf(
					"update-index", "write-tree", "commit-tree", "push",
				))
			}
		}
	})

	It("Archive cleanup handles 1000-page fallback history with one log and one batch", func() {
		files := make(map[string]string, 1000)
		for i := 0; i < 1000; i++ {
			name := fmt.Sprintf("Bulk-%04d.md", i)
			files["25 Tasks/"+name] = "---\nstatus: completed\n---\n"
		}
		fixture.commitAt("2026-12-15T12:00:00Z", files, "bulk")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		start := time.Now()
		result, err := fixture.run(fixture.options(), runner)
		elapsed := time.Since(start)
		GinkgoWriter.Printf("Archive 1000-page fallback elapsed: %s\n", elapsed)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1000))
		Expect(result.Skipped).To(BeEmpty())
		Expect(result.Pushes).To(Equal(5))
		Expect(result.Attempts).To(Equal(5))
		Expect(archiveCountCalls(runner.calls, "log")).To(Equal(1))
		Expect(archiveFallbackCatFileCalls(runner.calls)).To(Equal(1))
		Expect(elapsed).To(BeNumerically("<", 30*time.Second))

		paths := fixture.remotePaths()
		archived := 0
		live := 0
		for _, pathName := range paths {
			if strings.HasPrefix(pathName, "25 Tasks/archive/2026/12/15/") {
				archived++
			} else if strings.HasPrefix(pathName, "25 Tasks/") {
				live++
			}
		}
		Expect(archived).To(Equal(1000))
		Expect(live).To(Equal(0))
	})
})
