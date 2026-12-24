// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops_test

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/ops"
)

type archiveTriggerPushRunner struct {
	inner      ops.ArchiveGitRunner
	calls      []archiveGitCall
	triggered  bool
	trigger    func() error
	triggerErr error
}

func (r *archiveTriggerPushRunner) Run(
	ctx context.Context,
	dir string,
	env []string,
	stdin []byte,
	args ...string,
) ([]byte, []byte, error) {
	r.calls = append(r.calls, archiveGitCall{dir: dir, args: append([]string(nil), args...)})
	if !r.triggered && len(args) > 0 && args[0] == "push" {
		r.triggered = true
		r.triggerErr = r.trigger()
	}
	return r.inner.Run(ctx, dir, env, stdin, args...)
}

var _ = Describe("Archive cleanup two runners race", func() {
	It("Archive cleanup race drops pages moved by first runner without force push", func() {
		fixture := newArchiveRulesFixture()
		fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
			"25 Tasks/Page A.md": "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\n---\n\nA\n",
			"25 Tasks/Page B.md": "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\n---\n\nB\n",
		}, "seed")
		oldHead := fixture.remoteHead()
		oldCount := fixture.remoteCommitCount()

		options1 := fixture.options()
		options1.CacheRoot = filepath.Join(fixture.tempDir, "cache-runner-1")
		options1.MaxPagesPerRun = 1
		options2 := fixture.options()
		options2.CacheRoot = filepath.Join(fixture.tempDir, "cache-runner-2")

		runner1 := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}
		var result1 ops.ArchiveCleanupResult
		var err1 error
		runner2 := &archiveTriggerPushRunner{
			inner: ops.NewExecArchiveGitRunner(),
			trigger: func() error {
				operation := ops.NewArchiveCleanupOperation(fixture.now, runner1)
				result1, err1 = operation.Execute(context.Background(), options1)
				return err1
			},
		}
		operation2 := ops.NewArchiveCleanupOperation(fixture.now, runner2)

		result2, err := operation2.Execute(context.Background(), options2)

		Expect(err).To(BeNil())
		Expect(runner2.triggered).To(BeTrue())
		Expect(runner2.triggerErr).To(BeNil())
		Expect(err1).To(BeNil())
		Expect(result1.Moved).To(Equal(1))
		Expect(result1.Pushes).To(Equal(1))
		Expect(result1.Attempts).To(Equal(1))
		Expect(result1.Moves).To(HaveLen(1))
		Expect(result1.Moves[0].Name).To(Equal("Page A"))
		Expect(result1.Skipped).To(BeEmpty())

		Expect(result2.Moved).To(Equal(1))
		Expect(result2.Pushes).To(Equal(1))
		Expect(result2.Attempts).To(Equal(2))
		Expect(result2.Moves).To(HaveLen(1))
		Expect(result2.Moves[0].Name).To(Equal("Page B"))
		Expect(result2.Skipped).To(BeEmpty())

		paths := fixture.remotePaths()
		Expect(paths).To(ConsistOf(
			"25 Tasks/archive/2026/12/15/Page A.md",
			"25 Tasks/archive/2026/12/15/Page B.md",
		))
		newHead := fixture.remoteHead()
		Expect(fixture.remoteCommitCount()).To(Equal(archiveNextCount(archiveNextCount(oldCount))))
		runArchiveGit(fixture.remoteDir, "merge-base", "--is-ancestor", oldHead, newHead)
		Expect(strings.TrimSpace(
			runArchiveGit(fixture.remoteDir, "rev-list", "--merges", oldHead+".."+newHead),
		)).To(BeEmpty())
		commits := archiveSplitLines(
			runArchiveGit(fixture.remoteDir, "rev-list", "--reverse", oldHead+".."+newHead),
		)
		Expect(commits).To(HaveLen(2))
		firstShow := runArchiveGit(
			fixture.remoteDir, "show", "--name-status", "--format=", commits[0],
		)
		Expect(firstShow).To(ContainSubstring("25 Tasks/Page A.md"))
		Expect(firstShow).To(ContainSubstring("25 Tasks/archive/2026/12/15/Page A.md"))
		Expect(strings.Split(strings.TrimSpace(firstShow), "\n")).To(HaveLen(1))
		Expect(strings.TrimSpace(firstShow)).To(HavePrefix("R"))
		secondShow := runArchiveGit(
			fixture.remoteDir, "show", "--name-status", "--format=", commits[1],
		)
		Expect(secondShow).To(ContainSubstring("25 Tasks/Page B.md"))
		Expect(secondShow).To(ContainSubstring("25 Tasks/archive/2026/12/15/Page B.md"))
		Expect(strings.TrimSpace(secondShow)).To(HavePrefix("R"))
		for _, call := range append(runner1.calls, runner2.calls...) {
			for _, arg := range call.args {
				Expect(arg).NotTo(Equal("--force"))
				Expect(arg).NotTo(Equal("-f"))
			}
		}

		liveA := filepath.Join(fixture.checkoutDir, "25 Tasks", "Page A.md")
		archiveA := filepath.Join(
			fixture.checkoutDir, "25 Tasks", "archive", "2026", "12", "15", "Page A.md",
		)
		_, liveErr := os.Stat(liveA)
		Expect(liveErr).To(BeNil())
		runArchiveGit(
			fixture.checkoutDir, "pull", "--ff-only", "origin", fixture.branch,
		)
		_, liveErr = os.Stat(liveA)
		Expect(os.IsNotExist(liveErr)).To(BeTrue())
		_, archiveErr := os.Stat(archiveA)
		Expect(archiveErr).To(BeNil())
	})
})

func archiveNextCount(count string) string {
	n, err := strconv.Atoi(strings.TrimSpace(count))
	Expect(err).To(BeNil())
	return strconv.Itoa(n + 1)
}
