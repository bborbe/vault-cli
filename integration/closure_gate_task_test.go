// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package integration_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gbytes"
	"github.com/onsi/gomega/gexec"
)

var _ = Describe("vault-cli task complete closure gate", func() {
	var vaultPath, configPath string
	var cleanup func()

	AfterEach(func() {
		if cleanup != nil {
			cleanup()
		}
	})

	Context("ticked gating sections with an open # Tasks row", func() {
		BeforeEach(func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"my-task": "---\nstatus: in_progress\n---\n" +
					"# Success Criteria\n- [x] sc done\n" +
					"# Definition of Done\n- [x] dod done\n" +
					"# Tasks\n- [ ] open work row\n",
			})
		})

		It("exits 0 and marks the task completed", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "complete", "my-task",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
			content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})
	})

	Context("open box in # Success Criteria", func() {
		BeforeEach(func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"my-task": "---\nstatus: in_progress\n---\n" +
					"# Success Criteria\n- [ ] not done\n",
			})
		})

		It("exits non-zero with the refusal message on stderr", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "complete", "my-task",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))
			Expect(session.Err).To(gbytes.Say("incomplete subtasks:"))
		})

		It("reports reason incomplete_items in json output", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "complete", "my-task",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))

			var parsed map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
			Expect(parsed).To(HaveKeyWithValue("reason", "incomplete_items"))
		})
	})
})
