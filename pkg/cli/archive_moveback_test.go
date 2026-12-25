// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/cli"
)

var _ = Describe("task set Archive move-back on reopen", func() {
	var (
		ctx         context.Context
		tempDir     string
		vaultDir    string
		configPath  string
		livePath    string
		archivePath string
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		tempDir, err = os.MkdirTemp("", "vault-cli-archive-moveback-test-*")
		Expect(err).To(BeNil())

		vaultDir = filepath.Join(tempDir, "vault")
		archivePath = filepath.Join(
			vaultDir, "Tasks", "archive", "2026", "12", "15", "Archived.md",
		)
		Expect(os.MkdirAll(filepath.Dir(archivePath), 0o750)).To(Succeed())
		Expect(os.WriteFile(
			archivePath,
			[]byte("---\nstatus: completed\ntask_identifier: id-1\n---\n\narchived body\n"),
			0o600,
		)).To(Succeed())

		configPath = filepath.Join(tempDir, "config.yaml")
		configData := fmt.Sprintf(`current_user: user@example.com
vaults:
  test:
    name: test
    path: %s
    tasks_dir: Tasks
`, vaultDir)
		Expect(os.WriteFile(configPath, []byte(configData), 0o600)).To(Succeed())

		livePath = filepath.Join(vaultDir, "Tasks", "Archived.md")
	})

	AfterEach(func() {
		_ = os.RemoveAll(tempDir)
	})

	It("Archive task set status in_progress moves the archived task to the live path", func() {
		err := cli.Run(ctx, []string{
			"--config", configPath,
			"task", "set", "Archived", "status", "in_progress", "--vault", "test",
		})
		Expect(err).To(BeNil())

		content, readErr := os.ReadFile(livePath)
		Expect(readErr).To(BeNil())
		Expect(string(content)).To(ContainSubstring("status: in_progress"))

		_, statErr := os.Stat(archivePath)
		Expect(os.IsNotExist(statErr)).To(BeTrue())

		matches := make([]string, 0)
		Expect(filepath.WalkDir(vaultDir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && d.Name() == "Archived.md" {
				matches = append(matches, path)
			}
			return nil
		})).To(Succeed())
		Expect(matches).To(Equal([]string{livePath}))
	})
})
