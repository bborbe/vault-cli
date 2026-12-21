// Copyright (c) 2025 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package integration_test

import (
	"os"
	"path/filepath"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/format"
	"github.com/onsi/gomega/gexec"
)

var binPath string

// defaultGHStubDir holds the suite-wide stub `gh` prepended to PATH in
// BeforeSuite. The open-pull-request gate shells out to `gh search prs` when a
// completed or aborted task has a task_identifier, and WriteTask assigns one on
// the first write — so any spec that completes a task twice would otherwise
// reach the real GitHub API and depend on gh being installed and authenticated
// (it is neither on CI). The stub answers "no open pull requests".
var defaultGHStubDir string

// originalPATH is the PATH before BeforeSuite prepended defaultGHStubDir, so
// AfterSuite can restore it.
var originalPATH string

// defaultGHStubScript prints an empty pull-request list.
const defaultGHStubScript = `#!/bin/sh
printf '[]'
`

func TestIntegration(t *testing.T) {
	format.TruncatedDiff = false
	RegisterFailHandler(Fail)
	RunSpecs(t, "Integration Test Suite")
}

var _ = BeforeSuite(func() {
	var err error
	binPath, err = gexec.Build("github.com/bborbe/vault-cli")
	Expect(err).NotTo(HaveOccurred())

	defaultGHStubDir, err = os.MkdirTemp("", "stub-gh-default-*")
	Expect(err).NotTo(HaveOccurred())
	Expect(
		os.WriteFile(filepath.Join(defaultGHStubDir, "gh"), []byte(defaultGHStubScript), 0755),
	).To(Succeed())
	originalPATH = os.Getenv("PATH")
	Expect(os.Setenv("PATH", defaultGHStubDir+":"+originalPATH)).To(Succeed())
})

var _ = AfterSuite(func() {
	gexec.CleanupBuildArtifacts()
	Expect(os.Setenv("PATH", originalPATH)).To(Succeed())
	_ = os.RemoveAll(defaultGHStubDir)
})
