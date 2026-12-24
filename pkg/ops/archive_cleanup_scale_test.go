// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops_test

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/ops"
)

func archiveSeedScaleRemote(fixture *archiveRulesFixture, total, eligible int) {
	commitTime := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	unix := commitTime.Unix()
	var buffer bytes.Buffer
	fmt.Fprintf(&buffer, "commit refs/heads/%s\n", fixture.branch)
	fmt.Fprintf(&buffer, "author Test <test@example.com> %d +0000\n", unix)
	fmt.Fprintf(&buffer, "committer Test <test@example.com> %d +0000\n", unix)
	message := "seed scale\n"
	fmt.Fprintf(&buffer, "data %d\n%s", len(message), message)
	for i := 0; i < total; i++ {
		content := "---\nstatus: in_progress\n---\n"
		if i < eligible {
			content = "---\nstatus: completed\n---\n"
		}
		name := fmt.Sprintf("Task-%05d.md", i)
		fmt.Fprintf(&buffer, "M 100644 inline 25 Tasks/%s\n", name)
		fmt.Fprintf(&buffer, "data %d\n%s", len(content), content)
	}
	cmd := exec.Command("git", "fast-import", "--quiet")
	cmd.Dir = fixture.remoteDir
	cmd.Stdin = &buffer
	out, err := cmd.CombinedOutput()
	Expect(err).To(BeNil(), "git fast-import failed: %s", string(out))

	runArchiveGit(fixture.checkoutDir, "fetch", "origin", fixture.branch)
	head := strings.TrimSpace(runArchiveGit(fixture.checkoutDir, "rev-parse", "FETCH_HEAD"))
	runArchiveGit(fixture.checkoutDir, "update-ref", "refs/heads/"+fixture.branch, head)
}

var _ = Describe("Archive cleanup scale", func() {
	It("Archive cleanup moves 1000 of 40000 pages in one run", func() {
		fixture := newArchiveRulesFixture()
		archiveSeedScaleRemote(fixture, 40000, 1000)
		oldHead := fixture.remoteHead()
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		start := time.Now()
		result, err := fixture.run(fixture.options(), runner)
		elapsed := time.Since(start)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1000))
		Expect(result.Pushes).To(BeNumerically("<=", 5))
		Expect(result.Attempts).To(Equal(result.Pushes))
		Expect(result.Skipped).To(BeEmpty())
		GinkgoWriter.Printf(
			"Archive scale: moved=%d pushes=%d attempts=%d elapsed=%s\n",
			result.Moved, result.Pushes, result.Attempts, elapsed,
		)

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
		}
		Expect(totalRenames).To(Equal(1000))

		paths := archiveSplitLines(
			runArchiveGit(fixture.remoteDir, "ls-tree", "-r", "--name-only", fixture.branch),
		)
		archived := 0
		live := 0
		for _, pathName := range paths {
			if strings.HasPrefix(pathName, "25 Tasks/archive/2026/12/15/") {
				archived++
			} else if strings.HasPrefix(pathName, "25 Tasks/Task-") {
				live++
			}
		}
		Expect(archived).To(Equal(1000))
		Expect(live).To(Equal(39000))
		Expect(archiveCountCalls(runner.calls, "log")).To(BeNumerically("<=", 1))

		line := fmt.Sprintf(
			"moved=%d pushes=%d attempts=%d elapsed=%.1fs",
			result.Moved, result.Pushes, result.Attempts, result.ElapsedSeconds,
		)
		Expect(line).To(MatchRegexp(`^moved=1000 pushes=\d+ attempts=\d+ elapsed=\d+\.\ds$`))
	})
})
