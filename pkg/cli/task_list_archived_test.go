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

var _ = Describe("task list Archive", func() {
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

	writeFile := func(relPath, content string) {
		fullPath := filepath.Join(vaultDir, relPath)
		Expect(os.MkdirAll(filepath.Dir(fullPath), 0o750)).To(Succeed())
		Expect(os.WriteFile(fullPath, []byte(content), 0o600)).To(Succeed())
	}

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		tempDir, err = os.MkdirTemp("", "vault-cli-task-list-archived-test-*")
		Expect(err).To(BeNil())

		vaultDir = filepath.Join(tempDir, "vault")
		Expect(os.MkdirAll(vaultDir, 0o750)).To(Succeed())

		configPath = filepath.Join(tempDir, "config.yaml")
		configData := fmt.Sprintf(`vaults:
  test:
    name: test
    path: %s
    tasks_dir: Tasks
`, vaultDir)
		Expect(os.WriteFile(configPath, []byte(configData), 0o600)).To(Succeed())

		writeFile("Tasks/Live.md", "---\nstatus: next\n---\n# Live\n")
		writeFile(
			"Tasks/archive/2026/12/15/Archived.md",
			"---\nstatus: completed\n---\n# Archived\n",
		)
	})

	AfterEach(func() {
		_ = os.RemoveAll(tempDir)
	})

	It("Archive default task list lists only the live task", func() {
		out, err := captureStdout(func() error {
			return cli.Run(ctx, []string{"--config", configPath, "task", "list", "--vault", "test"})
		})
		Expect(err).To(BeNil())
		Expect(out).To(ContainSubstring("[next] Live"))
		Expect(out).NotTo(ContainSubstring("Archived"))
	})

	It("Archive --archived task list lists only the archived task", func() {
		out, err := captureStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "task", "list", "--archived", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(ContainSubstring("[completed] Archived"))
		Expect(out).NotTo(ContainSubstring("Live"))
	})

	It("Archive --archived JSON output carries archive_path", func() {
		out, err := captureStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "task", "list", "--archived",
				"--output", "json", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		var items []map[string]any
		Expect(json.Unmarshal([]byte(out), &items)).To(Succeed())
		Expect(items).To(HaveLen(1))
		Expect(items[0]["name"]).To(Equal("Archived"))
		Expect(items[0]["archive_path"]).To(Equal("Tasks/archive/2026/12/15/Archived.md"))
	})
})
