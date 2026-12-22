// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli_test

import (
	"context"
	stderrors "errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"

	"github.com/bborbe/vault-cli/pkg/cli"
	"github.com/bborbe/vault-cli/pkg/ops"
)

func syncTaskLinksCommand() *cobra.Command {
	for _, top := range cli.NewRootCommand(context.Background()).Commands() {
		if top.Name() == "sync-task-links" {
			return top
		}
	}
	Fail("the root command must expose `sync-task-links`")
	return nil
}

func exitCodeOf(err error) int {
	var coder interface{ ExitCode() int }
	Expect(stderrors.As(err, &coder)).To(BeTrue(), "error %v must carry an exit code", err)
	return coder.ExitCode()
}

var _ = Describe("sync-task-links command", func() {
	var (
		ctx        context.Context
		vaultDir   string
		configPath string
	)

	BeforeEach(func() {
		ctx = context.Background()
		vaultDir = GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(vaultDir, "24 Goals"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir, "25 Tasks"), 0o750)).To(Succeed())
		Expect(os.WriteFile(
			filepath.Join(vaultDir, "24 Goals", "Repro Goal.md"),
			[]byte("---\nstatus: in_progress\n---\n\n# Tasks\n\n- [ ] [[Existing Task]]\n"),
			0o600,
		)).To(Succeed())
		configPath = filepath.Join(GinkgoT().TempDir(), "config.yaml")
		configData := fmt.Sprintf(`default_vault: test
vaults:
  test:
    name: test
    path: %s
    tasks_dir: 25 Tasks
    goals_dir: 24 Goals
`, vaultDir)
		Expect(os.WriteFile(configPath, []byte(configData), 0o600)).To(Succeed())
	})

	It("is wired as a root command", func() {
		Expect(syncTaskLinksCommand().Use).To(Equal("sync-task-links"))
	})

	It("writes the missing row for a task file", func() {
		task := filepath.Join(vaultDir, "25 Tasks", "New Task.md")
		Expect(os.WriteFile(task, []byte(
			"---\nstatus: in_progress\ngoals:\n    - '[[Repro Goal]]'\n---\n",
		), 0o600)).To(Succeed())
		err := cli.Run(ctx, []string{
			"--config", configPath,
			"sync-task-links",
			"--task", task,
			"--quiet",
		})
		Expect(err).NotTo(HaveOccurred())
		content, err := os.ReadFile(filepath.Join(vaultDir, "24 Goals", "Repro Goal.md"))
		Expect(err).NotTo(HaveOccurred())
		Expect(string(content)).To(ContainSubstring("- [ ] [[New Task]]"))
	})

	It("exits 2 for a missing task file", func() {
		err := cli.Run(ctx, []string{
			"--config", configPath,
			"sync-task-links",
			"--task", filepath.Join(vaultDir, "25 Tasks", "nope.md"),
		})
		Expect(err).To(HaveOccurred())
		Expect(exitCodeOf(err)).To(Equal(2))
	})

	It("exits 2 for an unknown flag", func() {
		err := cli.Run(ctx, []string{
			"--config", configPath,
			"sync-task-links",
			"--bogus",
		})
		Expect(err).To(HaveOccurred())
		Expect(exitCodeOf(err)).To(Equal(2))
	})

	It("exits 2 for --sync-boxes with --task", func() {
		err := cli.Run(ctx, []string{
			"--config", configPath,
			"sync-task-links",
			"--sync-boxes",
			"--task", filepath.Join(vaultDir, "25 Tasks", "Existing Task.md"),
		})
		Expect(err).To(HaveOccurred())
		Expect(exitCodeOf(err)).To(Equal(2))
	})

	It("renders the plain report with the rules, scope and changes", func() {
		rendered := cli.FormatGoalTaskLinkSyncPlainForTest(ops.GoalTaskLinkSyncResult{
			Vault:         "/vault",
			Scope:         "--sync-boxes",
			Mode:          "DRY RUN (nothing written)",
			DryRun:        true,
			SyncedAtUTC:   "2026-12-22T12:00:00Z",
			SyncedAtLocal: "2026-12-22T13:00:00+0100",
			TasksExamined: 3,
			Changes:       []string{"  x Repro Goal  (1 row)"},
		})
		Expect(rendered).To(ContainSubstring("writer rules:"))
		Expect(rendered).To(ContainSubstring("vault:           /vault\n"))
		Expect(rendered).To(ContainSubstring("mode:            DRY RUN (nothing written)\n"))
		Expect(rendered).To(ContainSubstring("rows written:    1\n"))
		Expect(rendered).To(ContainSubstring("WOULD WRITE (goal  <-  task):\n  x Repro Goal  (1 row)\n"))
		Expect(strings.Count(rendered, "\n")).To(BeNumerically(">", 10))
	})
})
