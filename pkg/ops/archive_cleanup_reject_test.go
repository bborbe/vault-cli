// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops_test

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/ops"
)

func archiveInstallRejectAllHook(fixture *archiveRulesFixture) {
	hooksDir := filepath.Join(fixture.remoteDir, "hooks")
	Expect(os.MkdirAll(hooksDir, 0750)).To(Succeed())
	script := "#!/bin/sh\necho \"reject all pushes\" >&2\nexit 1\n"
	hookPath := filepath.Join(hooksDir, "pre-receive")
	Expect(os.WriteFile(hookPath, []byte(script), 0755)).To(Succeed())
}

func archiveSeedSingleEligiblePage(fixture *archiveRulesFixture) string {
	content := "---\nstatus: completed\ncompleted_date: 2026-12-15T12:00:00Z\n---\n\nBody\n"
	fixture.commitAt("2026-12-15T12:00:00Z", map[string]string{
		"25 Tasks/Page.md": content,
	}, "seed")
	return content
}

func archiveExpectPageStillLive(fixture *archiveRulesFixture, content string) {
	paths := fixture.remotePaths()
	Expect(paths).To(ContainElement("25 Tasks/Page.md"))
	for _, pathName := range paths {
		Expect(pathName).NotTo(ContainSubstring("25 Tasks/archive/"))
	}
	Expect(fixture.remoteContent("25 Tasks/Page.md")).To(Equal(content))
}

var _ = Describe("Archive cleanup rejecting remote", func() {
	It("Archive cleanup skips page after default 5 rejected attempts", func() {
		fixture := newArchiveRulesFixture()
		content := archiveSeedSingleEligiblePage(fixture)
		archiveInstallRejectAllHook(fixture)
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Attempts).To(Equal(5))
		Expect(result.Moved).To(Equal(0))
		Expect(result.Pushes).To(Equal(0))
		Expect(result.Skipped).To(Equal([]ops.ArchiveSkipped{{
			Name:   "Page",
			Reason: "push rejected after 5 attempts",
		}}))
		archiveExpectPageStillLive(fixture, content)
	})

	It("Archive cleanup skips page after configured 2 rejected attempts", func() {
		fixture := newArchiveRulesFixture()
		content := archiveSeedSingleEligiblePage(fixture)
		archiveInstallRejectAllHook(fixture)
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}
		options := fixture.options()
		options.MaxAttempts = 2

		result, err := fixture.run(options, runner)

		Expect(err).To(BeNil())
		Expect(result.Attempts).To(Equal(2))
		Expect(result.Moved).To(Equal(0))
		Expect(result.Pushes).To(Equal(0))
		Expect(result.Skipped).To(Equal([]ops.ArchiveSkipped{{
			Name:   "Page",
			Reason: "push rejected after 2 attempts",
		}}))
		archiveExpectPageStillLive(fixture, content)
	})

	It("Archive cleanup returns nil error when no push fails", func() {
		fixture := newArchiveRulesFixture()
		archiveSeedSingleEligiblePage(fixture)
		runner := &recordingArchiveGitRunner{inner: ops.NewExecArchiveGitRunner()}

		result, err := fixture.run(fixture.options(), runner)

		Expect(err).To(BeNil())
		Expect(result.Moved).To(Equal(1))
		Expect(result.Pushes).To(Equal(1))
		Expect(result.Attempts).To(Equal(1))
		Expect(result.Skipped).To(BeEmpty())
	})
})
