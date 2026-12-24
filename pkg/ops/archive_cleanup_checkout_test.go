// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops_test

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/ops"
)

func archiveWriteCheckoutEdits(fixture *archiveRulesFixture) map[string][]byte {
	keepPath := filepath.Join(fixture.checkoutDir, "25 Tasks", "Keep.md")
	goalPath := filepath.Join(fixture.checkoutDir, "24 Goals", "Goal A.md")
	Expect(os.WriteFile(
		keepPath,
		[]byte("---\nstatus: in_progress\n---\n\nuncommitted task edit\n"),
		0600,
	)).To(Succeed())
	Expect(os.WriteFile(
		goalPath,
		[]byte("---\nstatus: completed\n---\n\nuncommitted goal edit\n"),
		0600,
	)).To(Succeed())
	contents := map[string][]byte{}
	for _, pathName := range []string{keepPath, goalPath} {
		content, err := os.ReadFile(pathName)
		Expect(err).To(BeNil())
		contents[pathName] = content
	}
	return contents
}

func archiveAddLocalCommit(fixture *archiveRulesFixture) {
	localPath := filepath.Join(fixture.checkoutDir, "25 Tasks", "LocalCommit.md")
	Expect(os.WriteFile(
		localPath,
		[]byte("---\nstatus: in_progress\n---\n\nlocal commit\n"),
		0600,
	)).To(Succeed())
	runArchiveGit(fixture.checkoutDir, "add", "25 Tasks/LocalCommit.md")
	runArchiveGit(fixture.checkoutDir, "commit", "-m", "local unpushed commit")
}

func archiveSeedCheckoutFixture(fixture *archiveRulesFixture) string {
	content := "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\ngoals:\n  - \"[[Goal A]]\"\n---\n\nBody A\n"
	fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
		"25 Tasks/Page A.md": content,
		"25 Tasks/Keep.md":   "---\nstatus: in_progress\n---\n\noriginal\n",
		"24 Goals/Goal A.md": "---\nstatus: completed\n---\n\noriginal\n",
	}, "seed")
	archiveAddLocalCommit(fixture)
	return content
}

func archiveExpectCheckoutUnchanged(
	fixture *archiveRulesFixture,
	runner *recordingArchiveGitRunner,
	statusBefore string,
	logBefore string,
	edited map[string][]byte,
) {
	Expect(runArchiveGit(fixture.checkoutDir, "status", "--porcelain")).To(Equal(statusBefore))
	Expect(runArchiveGit(fixture.checkoutDir, "log", "--oneline")).To(Equal(logBefore))
	for pathName, expected := range edited {
		actual, err := os.ReadFile(pathName)
		Expect(err).To(BeNil())
		Expect(actual).To(Equal(expected))
	}
	for _, call := range runner.calls {
		for _, arg := range call.args {
			Expect(arg).NotTo(Equal("reset"))
			Expect(arg).NotTo(Equal("checkout"))
			Expect(arg).NotTo(Equal("clean"))
		}
		if call.dir == fixture.checkoutDir {
			Expect(archiveReadOnlyCall(call.args)).To(
				BeTrue(), "unexpected call in vault checkout: %v", call.args,
			)
		}
	}
}

func archiveInstallRejectOnceHook(fixture *archiveRulesFixture) {
	hooksDir := filepath.Join(fixture.remoteDir, "hooks")
	Expect(os.MkdirAll(hooksDir, 0750)).To(Succeed())
	marker := filepath.Join(fixture.tempDir, "reject-once-marker")
	script := "#!/bin/sh\n" +
		"if [ ! -f \"" + marker + "\" ]; then\n" +
		"  touch \"" + marker + "\"\n" +
		"  echo \"reject first push\" >&2\n" +
		"  exit 1\n" +
		"fi\n" +
		"exit 0\n"
	hookPath := filepath.Join(hooksDir, "pre-receive")
	Expect(os.WriteFile(hookPath, []byte(script), 0755)).To(Succeed())
}

var _ = Describe("Archive cleanup checkout untouched", func() {
	It("Archive cleanup leaves vault checkout untouched until git pull", func() {
		fixture := newArchiveRulesFixture()
		content := archiveSeedCheckoutFixture(fixture)
		edited := archiveWriteCheckoutEdits(fixture)
		statusBefore := runArchiveGit(fixture.checkoutDir, "status", "--porcelain")
		logBefore := runArchiveGit(fixture.checkoutDir, "log", "--oneline")
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1))
		Expect(result.Pushes).To(Equal(1))
		Expect(result.Attempts).To(Equal(1))
		Expect(result.Skipped).To(BeEmpty())
		archiveExpectCheckoutUnchanged(fixture, runner, statusBefore, logBefore, edited)

		livePath := filepath.Join(fixture.checkoutDir, "25 Tasks", "Page A.md")
		archivePath := filepath.Join(
			fixture.checkoutDir, "25 Tasks", "archive", "2026", "12", "15", "Page A.md",
		)
		_, liveErr := os.Stat(livePath)
		Expect(liveErr).To(BeNil())
		_, archiveErr := os.Stat(archivePath)
		Expect(os.IsNotExist(archiveErr)).To(BeTrue())

		runArchiveGit(
			fixture.checkoutDir, "pull", "--no-rebase", "--no-edit", "origin", fixture.branch,
		)

		_, liveErr = os.Stat(livePath)
		Expect(os.IsNotExist(liveErr)).To(BeTrue())
		archived, archiveErr := os.ReadFile(archivePath)
		Expect(archiveErr).To(BeNil())
		Expect(string(archived)).To(Equal(content))
		for pathName, expected := range edited {
			actual, err := os.ReadFile(pathName)
			Expect(err).To(BeNil())
			Expect(actual).To(Equal(expected))
		}
	})

	It("Archive cleanup retries rejected first push and leaves checkout untouched", func() {
		fixture := newArchiveRulesFixture()
		archiveSeedCheckoutFixture(fixture)
		edited := archiveWriteCheckoutEdits(fixture)
		statusBefore := runArchiveGit(fixture.checkoutDir, "status", "--porcelain")
		logBefore := runArchiveGit(fixture.checkoutDir, "log", "--oneline")
		archiveInstallRejectOnceHook(fixture)
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1))
		Expect(result.Pushes).To(Equal(1))
		Expect(result.Attempts).To(Equal(2))
		Expect(result.Skipped).To(BeEmpty())
		Expect(strings.Join(fixture.remotePaths(), "\n")).To(
			ContainSubstring("25 Tasks/archive/2026/12/15/Page A.md"),
		)
		archiveExpectCheckoutUnchanged(fixture, runner, statusBefore, logBefore, edited)
	})
})
