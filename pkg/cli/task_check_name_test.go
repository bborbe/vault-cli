// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli_test

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/cli"
)

var _ = Describe("task check-name Archive collision checks", func() {
	var (
		ctx         context.Context
		tempDir     string
		vaultDir    string
		configPath  string
		livePath    string
		archivePath string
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
		tempDir, err = os.MkdirTemp("", "vault-cli-task-check-name-archive-test-*")
		Expect(err).To(BeNil())

		vaultDir = filepath.Join(tempDir, "vault")
		Expect(os.MkdirAll(filepath.Join(vaultDir, "Tasks"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(
			filepath.Join(vaultDir, "Tasks", "archive", "2026", "12", "15"),
			0o750,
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

		livePath = filepath.Join(vaultDir, "Tasks", "Taken.md")
		Expect(os.WriteFile(
			livePath,
			[]byte("---\nstatus: next\n---\n"),
			0o600,
		)).To(Succeed())
		archivePath = filepath.Join(
			vaultDir, "Tasks", "archive", "2026", "12", "15", "Archived Taken.md",
		)
		Expect(os.WriteFile(
			archivePath,
			[]byte("---\nstatus: completed\n---\n"),
			0o600,
		)).To(Succeed())
	})

	AfterEach(func() {
		_ = os.RemoveAll(tempDir)
	})

	Context("Archive free name", func() {
		It("Archive check-name Free exits 0 and prints nothing", func() {
			out, err := captureStdout(func() error {
				return cli.Run(ctx, []string{
					"--config", configPath,
					"task", "check-name", "Free", "--vault", "test",
				})
			})
			Expect(err).To(BeNil())
			Expect(out).To(BeEmpty())
		})
	})

	Context("Archive live collision", func() {
		It("Archive check-name live collision prints the path and exits 1", func() {
			out, err := captureStdout(func() error {
				return cli.Run(ctx, []string{
					"--config", configPath,
					"task", "check-name", "Taken", "--vault", "test",
				})
			})
			Expect(err).NotTo(BeNil())
			Expect(exitCodeOf(err)).To(Equal(1))
			Expect(out).To(Equal(livePath + "\n"))
		})
	})

	Context("Archive archived collision", func() {
		It("Archive check-name archived collision prints the archive path and exits 1", func() {
			out, err := captureStdout(func() error {
				return cli.Run(ctx, []string{
					"--config", configPath,
					"task", "check-name", "Archived Taken", "--vault", "test",
				})
			})
			Expect(err).NotTo(BeNil())
			Expect(exitCodeOf(err)).To(Equal(1))
			Expect(out).To(Equal(archivePath + "\n"))
		})
	})

	Context("Archive JSON output", func() {
		It("Archive check-name JSON hit reports found true and existing_path", func() {
			out, err := captureStdout(func() error {
				return cli.Run(ctx, []string{
					"--config", configPath,
					"task", "check-name", "Taken", "--vault", "test", "--output", "json",
				})
			})
			Expect(err).NotTo(BeNil())
			Expect(exitCodeOf(err)).To(Equal(1))
			Expect(out).To(ContainSubstring(`"found": true`))
			Expect(out).To(ContainSubstring(`"existing_path": "` + livePath + `"`))
		})

		It("Archive check-name JSON miss reports found false", func() {
			out, err := captureStdout(func() error {
				return cli.Run(ctx, []string{
					"--config", configPath,
					"task", "check-name", "Free", "--vault", "test", "--output", "json",
				})
			})
			Expect(err).To(BeNil())
			Expect(out).To(ContainSubstring(`"found": false`))
			Expect(out).NotTo(ContainSubstring(`"existing_path"`))
		})
	})
})
