// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/cli"
)

var _ = Describe("task list Archive behavior", func() {
	var (
		ctx        context.Context
		tempDir    string
		vaultDir   string
		configPath string
	)

	captureStdout := func(run func() error) (string, error) {
		origStdout := os.Stdout
		r, w, err := os.Pipe()
		Expect(err).To(BeNil())
		os.Stdout = w
		DeferCleanup(func() {
			os.Stdout = origStdout
		})
		runErr := run()
		Expect(w.Close()).To(Succeed())
		out, err := io.ReadAll(r)
		Expect(err).To(BeNil())
		return string(out), runErr
	}

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		tempDir, err = os.MkdirTemp("", "vault-cli-task-list-archive-test-*")
		Expect(err).To(BeNil())

		vaultDir = filepath.Join(tempDir, "vault")
		Expect(os.MkdirAll(filepath.Join(vaultDir, "Tasks", "archive", "2026", "12", "15"), 0o750)).
			To(Succeed())

		configPath = filepath.Join(tempDir, "config.yaml")
		configData := fmt.Sprintf(`current_user: user@example.com
vaults:
  test:
    name: test
    path: %s
    tasks_dir: Tasks
`, vaultDir)
		Expect(os.WriteFile(configPath, []byte(configData), 0o600)).To(Succeed())

		Expect(os.WriteFile(
			filepath.Join(vaultDir, "Tasks", "Live.md"),
			[]byte("---\nstatus: next\n---\n# Live\n"),
			0o600,
		)).To(Succeed())
		Expect(os.WriteFile(
			filepath.Join(vaultDir, "Tasks", "archive", "2026", "12", "15", "Archived.md"),
			[]byte("---\nstatus: completed\n---\n# Archived\n"),
			0o600,
		)).To(Succeed())
	})

	AfterEach(func() {
		_ = os.RemoveAll(tempDir)
	})

	Context("Archive default listing", func() {
		It("Archive default task list lists only the live task", func() {
			out, err := captureStdout(func() error {
				return cli.Run(ctx, []string{
					"--config", configPath, "task", "list", "--vault", "test",
				})
			})
			Expect(err).To(BeNil())
			Expect(out).To(ContainSubstring("Live"))
			Expect(out).NotTo(ContainSubstring("Archived"))
		})
	})

	Context("Archive flag listing", func() {
		It("Archive task list --archived lists only the archived task", func() {
			out, err := captureStdout(func() error {
				return cli.Run(ctx, []string{
					"--config", configPath, "task", "list", "--archived", "--vault", "test",
				})
			})
			Expect(err).To(BeNil())
			Expect(out).To(ContainSubstring("[completed] Archived"))
			Expect(out).NotTo(ContainSubstring("Live"))
		})
	})

	Context("Archive JSON listing", func() {
		It("Archive task list --archived json carries the archive path", func() {
			out, err := captureStdout(func() error {
				return cli.Run(ctx, []string{
					"--config", configPath, "task", "list",
					"--archived", "--output", "json", "--vault", "test",
				})
			})
			Expect(err).To(BeNil())

			var items []map[string]any
			Expect(json.Unmarshal([]byte(out), &items)).To(Succeed())
			Expect(items).To(HaveLen(1))
			Expect(items[0]["name"]).To(Equal("Archived"))
			Expect(items[0]["archive_path"]).
				To(Equal("Tasks/archive/2026/12/15/Archived.md"))
		})
	})
})
