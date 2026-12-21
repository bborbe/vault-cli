// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package integration_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

// stubGHScript stands in for the gh CLI on PATH. It prints $STUB_GH_OUTPUT to
// stdout, or fails with $STUB_GH_ERROR on stderr when that is set.
const stubGHScript = `#!/bin/sh
if [ -n "$STUB_GH_ERROR" ]; then
  printf '%s\n' "$STUB_GH_ERROR" >&2
  exit 1
fi
printf '%s' "$STUB_GH_OUTPUT"
`

var _ = Describe("vault-cli task close open-pull-request gate", func() {
	const taskID = "6f989ef4-9254-49b0-aeec-4d105a13c9e3"

	var vaultPath, configPath, stubDir string
	var cleanup func()

	BeforeEach(func() {
		vaultPath, configPath, cleanup = createTempVault(map[string]string{
			"my-task": "---\nstatus: in_progress\ntask_identifier: " + taskID +
				"\n---\n# My Task\n",
		})
		var err error
		stubDir, err = os.MkdirTemp("", "stub-gh-*")
		Expect(err).NotTo(HaveOccurred())
		stubPath := filepath.Join(stubDir, "gh")
		Expect(os.WriteFile(stubPath, []byte(stubGHScript), 0755)).To(Succeed())
	})

	AfterEach(func() {
		_ = os.RemoveAll(stubDir)
		cleanup()
	})

	run := func(ghOutput, ghError string, args ...string) *gexec.Session {
		cmd := exec.Command(
			binPath,
			append([]string{"--config", configPath, "--vault", "test"}, args...)...,
		)
		env := make([]string, 0, len(os.Environ())+3)
		for _, entry := range os.Environ() {
			if strings.HasPrefix(entry, "PATH=") ||
				strings.HasPrefix(entry, "STUB_GH_OUTPUT=") ||
				strings.HasPrefix(entry, "STUB_GH_ERROR=") {
				continue
			}
			env = append(env, entry)
		}
		env = append(
			env,
			"PATH="+stubDir+":"+os.Getenv("PATH"),
			"STUB_GH_OUTPUT="+ghOutput,
			"STUB_GH_ERROR="+ghError,
		)
		cmd.Env = env
		session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		return session
	}

	openPR := `[{"number":12,"repository":{"nameWithOwner":"bborbe/vault-cli"},"body":"Task: ` +
		taskID + `"}]`

	Context("an open bborbe pull request names the task", func() {
		It("refuses task complete and names the pull request", func() {
			session := run(openPR, "", "task", "complete", "my-task")
			Eventually(session, 10*time.Second).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("bborbe/vault-cli#12"))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "my-task.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
		})

		It("matches an uppercase Task identifier in the pull request body", func() {
			upper := `[{"number":12,"repository":{"nameWithOwner":"bborbe/vault-cli"},"body":"Task: ` +
				strings.ToUpper(taskID) + `"}]`
			session := run(upper, "", "task", "complete", "my-task")
			Eventually(session, 10*time.Second).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("bborbe/vault-cli#12"))
		})

		It("refuses task set status aborted and names the pull request", func() {
			session := run(
				openPR,
				"",
				"task", "set", "my-task", "status", "aborted",
				"--reason", "gate moved",
				"--gate-successor", "none",
			)
			Eventually(session, 10*time.Second).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("bborbe/vault-cli#12"))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "my-task.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
		})

		It("refuses task set status completed and names the pull request", func() {
			session := run(openPR, "", "task", "set", "my-task", "status", "completed")
			Eventually(session, 10*time.Second).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("bborbe/vault-cli#12"))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "my-task.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
		})
	})

	Context("the pull request was merged or closed", func() {
		It("completes the task", func() {
			session := run("[]", "", "task", "complete", "my-task")
			Eventually(session, 10*time.Second).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "my-task.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})

		It("aborts the task", func() {
			session := run(
				"[]",
				"",
				"task", "set", "my-task", "status", "aborted",
				"--reason", "gate moved",
				"--gate-successor", "none",
			)
			Eventually(session, 10*time.Second).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "my-task.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: aborted"))
		})
	})

	Context("GitHub is unreachable", func() {
		It("refuses task complete with a plain GitHub-unreachable message", func() {
			session := run("", "gh: To get started with GitHub CLI, please run: gh auth login",
				"task", "complete", "my-task")
			Eventually(session, 10*time.Second).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("GitHub unreachable"))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "my-task.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
		})

		It("refuses the abort path with a plain GitHub-unreachable message", func() {
			session := run(
				"",
				"gh: To get started with GitHub CLI, please run: gh auth login",
				"task", "set", "my-task", "status", "aborted",
				"--reason", "gate moved",
				"--gate-successor", "none",
			)
			Eventually(session, 10*time.Second).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("GitHub unreachable"))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "my-task.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
		})
	})

	Context("task update would complete the task", func() {
		BeforeEach(func() {
			cleanup()
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"my-task": "---\nstatus: in_progress\ntask_identifier: " + taskID +
					"\n---\n# My Task\n\n- [x] done\n",
			})
		})

		It("refuses while an open pull request names the task", func() {
			session := run(openPR, "", "task", "update", "my-task")
			Eventually(session, 10*time.Second).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("bborbe/vault-cli#12"))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "my-task.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
		})

		It("completes once the pull request is merged or closed", func() {
			session := run("[]", "", "task", "update", "my-task")
			Eventually(session, 10*time.Second).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "my-task.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})
	})

	Context("the task has no task_identifier", func() {
		BeforeEach(func() {
			cleanup()
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"my-task": "---\nstatus: in_progress\n---\n# My Task\n",
			})
		})

		It("skips the GitHub lookup and completes the task", func() {
			session := run("", "gh should not be called", "task", "complete", "my-task")
			Eventually(session, 10*time.Second).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "my-task.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})
	})
})
