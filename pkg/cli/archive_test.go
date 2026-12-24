// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli_test

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/cli"
)

var _ = Describe("vault-cli Archive cleanup", func() {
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

	runGit := func(dir string, args ...string) string {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		Expect(err).To(BeNil(), "git %v in %s failed: %s", args, dir, string(out))
		return string(out)
	}

	initVaultRepo := func(dir string) string {
		Expect(os.MkdirAll(filepath.Join(dir, "Tasks"), 0750)).To(Succeed())
		runGit(dir, "init")
		runGit(dir, "config", "user.email", "test@example.com")
		runGit(dir, "config", "user.name", "Test")
		Expect(
			os.WriteFile(
				filepath.Join(dir, "Tasks", "Task.md"),
				[]byte("---\nstatus: completed\n---\n"),
				0600,
			),
		).To(Succeed())
		runGit(dir, "add", "-A")
		runGit(dir, "commit", "-m", "initial")
		return strings.TrimSpace(runGit(dir, "rev-parse", "--abbrev-ref", "HEAD"))
	}

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		tempDir, err = os.MkdirTemp("", "vault-cli-archive-cli-test-*")
		Expect(err).To(BeNil())
		DeferCleanup(func() {
			_ = os.RemoveAll(tempDir)
		})

		vaultDir = filepath.Join(tempDir, "vault")
		Expect(os.MkdirAll(vaultDir, 0750)).To(Succeed())
		configPath = filepath.Join(tempDir, "config.yaml")
	})

	writeConfig := func(extra string) {
		configData := fmt.Sprintf(`vaults:
  test:
    name: test
    path: %s
    tasks_dir: Tasks
%s`, vaultDir, extra)
		Expect(os.WriteFile(configPath, []byte(configData), 0600)).To(Succeed())
	}

	Context("Archive cleanup disabled", func() {
		BeforeEach(func() {
			initVaultRepo(vaultDir)
			writeConfig("")
		})

		It("Archive cleanup disabled prints archive: disabled and leaves the repo untouched", func() {
			statusBefore := runGit(vaultDir, "status", "--porcelain")
			logBefore := runGit(vaultDir, "log", "--oneline")

			out, err := captureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{"--config", configPath, "archive", "cleanup", "--vault", "test"},
				)
			})

			Expect(err).To(BeNil())
			Expect(out).To(Equal("archive: disabled\n"))
			Expect(runGit(vaultDir, "status", "--porcelain")).To(Equal(statusBefore))
			Expect(runGit(vaultDir, "log", "--oneline")).To(Equal(logBefore))
		})

		It("Archive cleanup disabled emits enabled false as JSON", func() {
			out, err := captureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{
						"--config", configPath,
						"archive", "cleanup", "--vault", "test",
						"--output", "json",
					},
				)
			})

			Expect(err).To(BeNil())
			Expect(out).To(ContainSubstring(`"enabled": false`))
		})
	})

	Context("Archive config JSON output", func() {
		It("Archive config list JSON carries the archive block", func() {
			writeConfig(`    archive:
      enabled: true
      after_days: 7
`)

			out, err := captureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{"--config", configPath, "config", "list", "--output", "json"},
				)
			})

			Expect(err).To(BeNil())
			Expect(out).To(ContainSubstring(`"archive"`))
			Expect(out).To(ContainSubstring(`"after_days": 7`))
		})
	})

	Context("Archive cleanup flag validation", func() {
		BeforeEach(func() {
			writeConfig("")
		})

		It("Archive cleanup rejects max-pages-per-commit zero", func() {
			err := cli.Run(
				ctx,
				[]string{
					"--config", configPath,
					"archive", "cleanup", "--vault", "test",
					"--max-pages-per-commit", "0",
				},
			)
			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(ContainSubstring("max-pages-per-commit"))
		})

		It("Archive cleanup rejects max-pages-per-run zero", func() {
			err := cli.Run(
				ctx,
				[]string{
					"--config", configPath,
					"archive", "cleanup", "--vault", "test",
					"--max-pages-per-run", "0",
				},
			)
			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(ContainSubstring("max-pages-per-run"))
		})

		It("Archive cleanup rejects max-attempts zero", func() {
			err := cli.Run(
				ctx,
				[]string{
					"--config", configPath,
					"archive", "cleanup", "--vault", "test",
					"--max-attempts", "0",
				},
			)
			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(ContainSubstring("max-attempts"))
		})
	})

	Context("Archive cleanup enabled dry run", func() {
		It("Archive cleanup enabled dry run fetches into its own cache clone", func() {
			remoteDir := filepath.Join(tempDir, "remote.git")
			Expect(os.MkdirAll(remoteDir, 0750)).To(Succeed())
			runGit(remoteDir, "init", "--bare")

			branch := initVaultRepo(vaultDir)
			runGit(vaultDir, "remote", "add", "origin", remoteDir)
			runGit(vaultDir, "push", "-u", "origin", branch)

			cacheDir := filepath.Join(tempDir, "cache")
			GinkgoT().Setenv("XDG_CACHE_HOME", cacheDir)

			writeConfig(`    archive:
      enabled: true
      after_days: 7
`)

			statusBefore := runGit(vaultDir, "status", "--porcelain")
			logBefore := runGit(vaultDir, "log", "--oneline")
			remoteBefore := runGit(remoteDir, "rev-list", "--all", "--count")

			_, err := captureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{
						"--config", configPath,
						"archive", "cleanup", "--dry-run", "--vault", "test",
					},
				)
			})

			Expect(err).To(BeNil())

			cloneDir := filepath.Join(cacheDir, "vault-cli", "archive", "test")
			info, statErr := os.Stat(cloneDir)
			Expect(statErr).To(BeNil())
			Expect(info.IsDir()).To(BeTrue())

			Expect(runGit(vaultDir, "status", "--porcelain")).To(Equal(statusBefore))
			Expect(runGit(vaultDir, "log", "--oneline")).To(Equal(logBefore))
			Expect(runGit(remoteDir, "rev-list", "--all", "--count")).To(Equal(remoteBefore))
		})
	})
})
