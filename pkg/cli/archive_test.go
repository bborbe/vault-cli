// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli_test

import (
	"context"
	stderrors "errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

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

	initArchiveVault := func(dir string, files map[string]string) string {
		Expect(os.MkdirAll(dir, 0750)).To(Succeed())
		runGit(dir, "init")
		runGit(dir, "config", "user.email", "test@example.com")
		runGit(dir, "config", "user.name", "Test")
		for pathName, content := range files {
			fullPath := filepath.Join(dir, filepath.FromSlash(pathName))
			Expect(os.MkdirAll(filepath.Dir(fullPath), 0750)).To(Succeed())
			Expect(os.WriteFile(fullPath, []byte(content), 0600)).To(Succeed())
		}
		runGit(dir, "add", "-A")
		runGit(dir, "commit", "-m", "initial")
		return strings.TrimSpace(runGit(dir, "rev-parse", "--abbrev-ref", "HEAD"))
	}

	setupArchiveRemote := func(files map[string]string) (string, string) {
		remoteDir := filepath.Join(tempDir, "remote.git")
		Expect(os.MkdirAll(remoteDir, 0750)).To(Succeed())
		runGit(remoteDir, "init", "--bare")
		branch := initArchiveVault(vaultDir, files)
		runGit(vaultDir, "remote", "add", "origin", remoteDir)
		runGit(vaultDir, "push", "-u", "origin", branch)
		return remoteDir, branch
	}

	installRejectAllHook := func(remoteDir string) {
		hooksDir := filepath.Join(remoteDir, "hooks")
		Expect(os.MkdirAll(hooksDir, 0750)).To(Succeed())
		script := "#!/bin/sh\necho \"reject all pushes\" >&2\nexit 1\n"
		Expect(os.WriteFile(filepath.Join(hooksDir, "pre-receive"), []byte(script), 0755)).To(Succeed())
	}

	archiveEnabledConfig := func() {
		writeConfig(`    archive:
      enabled: true
      after_days: 7
`)
	}

	eightDaysAgo := func() (string, string) {
		finish := time.Now().UTC().Add(-8 * 24 * time.Hour).Truncate(time.Second)
		return finish.Format(time.RFC3339), finish.Format("2006/01/02")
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

	Context("Archive cleanup dry run plan", func() {
		It("Archive cleanup dry run prints the would-move plan and pushes nothing", func() {
			finishDate, folder := eightDaysAgo()
			files := map[string]string{
				"Tasks/Page.md": "---\nstatus: completed\ncompleted_date: " + finishDate +
					"\ngoals:\n  - \"[[Goal A]]\"\n---\n\nBody\n",
				"Goals/Goal A.md": "---\nstatus: completed\n---\n",
			}
			remoteDir, branch := setupArchiveRemote(files)
			cacheDir := filepath.Join(tempDir, "cache")
			GinkgoT().Setenv("XDG_CACHE_HOME", cacheDir)
			archiveEnabledConfig()
			headBefore := strings.TrimSpace(runGit(remoteDir, "rev-parse", branch))
			countBefore := strings.TrimSpace(runGit(remoteDir, "rev-list", "--all", "--count"))

			out, err := captureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{
						"--config", configPath,
						"archive", "cleanup", "--dry-run", "--vault", "test",
					},
				)
			})

			Expect(err).To(BeNil())
			Expect(out).To(Equal(fmt.Sprintf(
				"would move Page -> archive/%s/Page.md\nwould move count=1\n", folder,
			)))
			Expect(strings.TrimSpace(runGit(remoteDir, "rev-parse", branch))).To(Equal(headBefore))
			Expect(strings.TrimSpace(runGit(remoteDir, "rev-list", "--all", "--count"))).To(
				Equal(countBefore),
			)
			paths := runGit(remoteDir, "ls-tree", "-r", "--name-only", branch)
			Expect(paths).To(ContainSubstring("Tasks/Page.md"))
			Expect(paths).NotTo(ContainSubstring("archive/"))
		})
	})

	Context("Archive cleanup real run", func() {
		It("Archive cleanup moves an eligible page and exits 0", func() {
			finishDate, folder := eightDaysAgo()
			files := map[string]string{
				"Tasks/Page.md": "---\nstatus: completed\ncompleted_date: " +
					finishDate + "\n---\n\nBody\n",
			}
			remoteDir, branch := setupArchiveRemote(files)
			cacheDir := filepath.Join(tempDir, "cache")
			GinkgoT().Setenv("XDG_CACHE_HOME", cacheDir)
			archiveEnabledConfig()

			out, err := captureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{
						"--config", configPath,
						"archive", "cleanup", "--vault", "test",
					},
				)
			})

			Expect(err).To(BeNil())
			Expect(out).To(MatchRegexp(`^moved=1 pushes=1 attempts=1 elapsed=\d+\.\ds\n$`))
			paths := runGit(remoteDir, "ls-tree", "-r", "--name-only", branch)
			Expect(paths).To(ContainSubstring("Tasks/archive/" + folder + "/Page.md"))
			Expect(paths).NotTo(ContainSubstring("Tasks/Page.md"))
		})
	})

	Context("Archive cleanup rejecting remote", func() {
		It("Archive cleanup reports skipped page and exits 1 after 5 attempts", func() {
			finishDate, _ := eightDaysAgo()
			files := map[string]string{
				"Tasks/Page.md": "---\nstatus: completed\ncompleted_date: " +
					finishDate + "\n---\n\nBody\n",
			}
			remoteDir, branch := setupArchiveRemote(files)
			installRejectAllHook(remoteDir)
			cacheDir := filepath.Join(tempDir, "cache")
			GinkgoT().Setenv("XDG_CACHE_HOME", cacheDir)
			archiveEnabledConfig()

			out, err := captureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{
						"--config", configPath,
						"archive", "cleanup", "--vault", "test",
					},
				)
			})

			Expect(err).NotTo(BeNil())
			var coder interface{ ExitCode() int }
			Expect(stderrors.As(err, &coder)).To(BeTrue())
			Expect(coder.ExitCode()).To(Equal(1))
			Expect(out).To(ContainSubstring("skipped Page: push rejected after 5 attempts\n"))
			Expect(out).To(ContainSubstring("moved=0 pushes=0 attempts=5 "))
			Expect(runGit(remoteDir, "ls-tree", "-r", "--name-only", branch)).To(
				ContainSubstring("Tasks/Page.md"),
			)
		})

		It("Archive cleanup honors max-attempts 2 on a rejecting remote", func() {
			finishDate, _ := eightDaysAgo()
			files := map[string]string{
				"Tasks/Page.md": "---\nstatus: completed\ncompleted_date: " +
					finishDate + "\n---\n\nBody\n",
			}
			remoteDir, _ := setupArchiveRemote(files)
			installRejectAllHook(remoteDir)
			cacheDir := filepath.Join(tempDir, "cache")
			GinkgoT().Setenv("XDG_CACHE_HOME", cacheDir)
			archiveEnabledConfig()

			out, err := captureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{
						"--config", configPath,
						"archive", "cleanup", "--vault", "test",
						"--max-attempts", "2",
					},
				)
			})

			Expect(err).NotTo(BeNil())
			var coder interface{ ExitCode() int }
			Expect(stderrors.As(err, &coder)).To(BeTrue())
			Expect(coder.ExitCode()).To(Equal(1))
			Expect(out).To(ContainSubstring("skipped Page: push rejected after 2 attempts\n"))
			Expect(out).To(ContainSubstring("moved=0 pushes=0 attempts=2 "))
		})
	})
})
