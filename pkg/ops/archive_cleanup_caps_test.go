// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops_test

import (
	"fmt"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/ops"
)

func archiveSeedCompletedPages(fixture *archiveRulesFixture, count int) {
	files := make(map[string]string, count)
	for i := 0; i < count; i++ {
		name := fmt.Sprintf("Task-%04d.md", i)
		files["25 Tasks/"+name] = "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\n---\n"
	}
	fixture.commitAt("2026-12-15T12:00:00Z", files, "seed")
}

var _ = Describe("Archive cleanup batch caps", func() {
	It("Archive cleanup enforces max pages per run", func() {
		fixture := newArchiveRulesFixture()
		archiveSeedCompletedPages(fixture, 30)
		countBefore := fixture.remoteCommitCount()
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}
		options := fixture.options()
		options.MaxPagesPerRun = 10

		result, err := fixture.run(options, runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(10))
		Expect(result.Pushes).To(Equal(1))
		Expect(result.Attempts).To(Equal(1))
		Expect(result.Moves).To(HaveLen(10))
		Expect(result.Moves[0].Name).To(Equal("Task-0000"))
		Expect(result.Moves[9].Name).To(Equal("Task-0009"))
		Expect(fixture.remoteCommitCount()).To(Equal(archiveNextCount(countBefore)))

		archived := 0
		live := 0
		for _, pathName := range fixture.remotePaths() {
			if strings.HasPrefix(pathName, "25 Tasks/archive/2026/12/15/") {
				archived++
			} else if strings.HasPrefix(pathName, "25 Tasks/Task-") {
				live++
			}
		}
		Expect(archived).To(Equal(10))
		Expect(live).To(Equal(20))
	})

	It("Archive cleanup enforces max pages per commit and run", func() {
		fixture := newArchiveRulesFixture()
		archiveSeedCompletedPages(fixture, 1000)
		oldHead := fixture.remoteHead()
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1000))
		Expect(result.Pushes).To(BeNumerically("<=", 5))
		Expect(result.Attempts).To(Equal(result.Pushes))
		Expect(result.Skipped).To(BeEmpty())

		newHead := fixture.remoteHead()
		commits := archiveSplitLines(
			runArchiveGit(fixture.remoteDir, "rev-list", "--reverse", oldHead+".."+newHead),
		)
		Expect(len(commits)).To(BeNumerically(">=", 5))
		totalRenames := 0
		for _, commit := range commits {
			show := runArchiveGit(
				fixture.remoteDir, "show", "--name-status", "--format=", commit,
			)
			renames := 0
			for _, line := range archiveSplitLines(show) {
				if strings.HasPrefix(line, "R") {
					renames++
				}
			}
			Expect(renames).To(BeNumerically("<=", 200))
			totalRenames += renames
			subject := strings.TrimSpace(
				runArchiveGit(fixture.remoteDir, "show", "-s", "--format=%s", commit),
			)
			Expect(subject).To(HavePrefix("archive: move"))
		}
		Expect(totalRenames).To(Equal(1000))
	})
})

func archiveSplitLines(output string) []string {
	trimmed := strings.TrimSpace(output)
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}
