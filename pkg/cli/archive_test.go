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

func archiveTestGit(ctx context.Context, dir string, args ...string) string {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(
		os.Environ(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	out, err := cmd.CombinedOutput()
	Expect(err).To(BeNil(), "git %v: %s", args, string(out))
	return strings.TrimSpace(string(out))
}

func archiveTestCaptureStdout(run func() error) (string, error) {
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

var _ = Describe("Archive cleanup command", func() {
	var (
		ctx          context.Context
		tempDir      string
		vaultDir     string
		configPath   string
		remoteDir    string
		tempCacheDir string
	)

	initGitVault := func(ctx context.Context, dir string) {
		Expect(os.MkdirAll(dir, 0750)).To(Succeed())
		archiveTestGit(ctx, dir, "init", "-b", "main")
		Expect(os.WriteFile(filepath.Join(dir, "README.md"), []byte("hi\n"), 0600)).
			To(Succeed())
		archiveTestGit(ctx, dir, "add", "README.md")
		archiveTestGit(ctx, dir, "commit", "-m", "initial")
	}

	writeConfig := func(extra string) {
		configData := fmt.Sprintf(`vaults:
  test:
    name: test
    path: %s
    tasks_dir: Tasks
%s`, vaultDir, extra)
		Expect(os.WriteFile(configPath, []byte(configData), 0600)).To(Succeed())
	}

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		tempDir, err = os.MkdirTemp("", "vault-cli-archive-cli-test-*")
		Expect(err).To(BeNil())
		DeferCleanup(func() { _ = os.RemoveAll(tempDir) })

		vaultDir = filepath.Join(tempDir, "vault")
		configPath = filepath.Join(tempDir, "config.yaml")
		remoteDir = filepath.Join(tempDir, "remote.git")
		tempCacheDir = filepath.Join(tempDir, "cache-home")
		for key, value := range map[string]string{
			"GIT_CONFIG_GLOBAL":   "/dev/null",
			"GIT_CONFIG_NOSYSTEM": "1",
			"HOME":                tempDir,
		} {
			prev, had := os.LookupEnv(key)
			Expect(os.Setenv(key, value)).To(Succeed())
			DeferCleanup(func() {
				if had {
					_ = os.Setenv(key, prev)
				} else {
					_ = os.Unsetenv(key)
				}
			})
		}
	})

	Context("Archive disabled vault", func() {
		BeforeEach(func() {
			initGitVault(ctx, vaultDir)
			writeConfig("")
		})

		It("Archive cleanup prints disabled and leaves the repository untouched", func() {
			beforeStatus := archiveTestGit(ctx, vaultDir, "status", "--porcelain")
			beforeLog := archiveTestGit(ctx, vaultDir, "log", "--oneline")

			out, err := archiveTestCaptureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{"--config", configPath, "archive", "cleanup", "--vault", "test"},
				)
			})
			Expect(err).To(BeNil())
			Expect(out).To(Equal("archive: disabled\n"))
			Expect(archiveTestGit(ctx, vaultDir, "status", "--porcelain")).To(Equal(beforeStatus))
			Expect(archiveTestGit(ctx, vaultDir, "log", "--oneline")).To(Equal(beforeLog))
		})

		It("Archive cleanup json reports enabled false", func() {
			out, err := archiveTestCaptureStdout(func() error {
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

	Context("Archive config list json", func() {
		It("Archive config list emits the archive block", func() {
			initGitVault(ctx, vaultDir)
			writeConfig(`    archive:
      enabled: true
      after_days: 7
`)

			out, err := archiveTestCaptureStdout(func() error {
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

	Context("Archive flag validation", func() {
		BeforeEach(func() {
			initGitVault(ctx, vaultDir)
			writeConfig("")
		})

		It("Archive rejects max pages per commit zero", func() {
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

		It("Archive rejects max pages per run zero", func() {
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

		It("Archive rejects max fallback pages per run zero", func() {
			err := cli.Run(
				ctx,
				[]string{
					"--config", configPath,
					"archive", "cleanup", "--vault", "test",
					"--max-fallback-pages-per-run", "0",
				},
			)
			Expect(err).NotTo(BeNil())
			Expect(err.Error()).To(ContainSubstring("max-fallback-pages-per-run"))
		})

		It("Archive rejects max attempts zero", func() {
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

	Context("Archive enabled dry run", func() {
		BeforeEach(func() {
			Expect(os.MkdirAll(remoteDir, 0750)).To(Succeed())
			archiveTestGit(ctx, remoteDir, "init", "--bare", "-b", "main")

			initGitVault(ctx, vaultDir)
			archiveTestGit(ctx, vaultDir, "remote", "add", "origin", remoteDir)
			archiveTestGit(ctx, vaultDir, "push", "-u", "origin", "main")

			writeConfig(`    archive:
      enabled: true
      after_days: 7
`)
		})

		It("Archive cleanup dry run fetches into its own cache clone", func() {
			GinkgoT().Setenv("XDG_CACHE_HOME", tempCacheDir)

			beforeStatus := archiveTestGit(ctx, vaultDir, "status", "--porcelain")
			beforeLog := archiveTestGit(ctx, vaultDir, "log", "--oneline")
			beforeRemoteLog := archiveTestGit(ctx, remoteDir, "log", "--oneline")

			out, err := archiveTestCaptureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{
						"--config", configPath,
						"archive", "cleanup", "--dry-run", "--vault", "test",
					},
				)
			})
			Expect(err).To(BeNil())
			Expect(out).To(ContainSubstring("would move count=0"))

			cloneDir := filepath.Join(tempCacheDir, "vault-cli", "archive", "test")
			info, statErr := os.Stat(cloneDir)
			Expect(statErr).To(BeNil())
			Expect(info.IsDir()).To(BeTrue())

			Expect(archiveTestGit(ctx, vaultDir, "status", "--porcelain")).To(Equal(beforeStatus))
			Expect(archiveTestGit(ctx, vaultDir, "log", "--oneline")).To(Equal(beforeLog))
			Expect(archiveTestGit(ctx, remoteDir, "log", "--oneline")).To(Equal(beforeRemoteLog))
		})
	})

	Context("Archive enabled with eligible page", func() {
		BeforeEach(func() {
			Expect(os.MkdirAll(remoteDir, 0750)).To(Succeed())
			archiveTestGit(ctx, remoteDir, "init", "--bare", "-b", "main")

			initGitVault(ctx, vaultDir)
			Expect(os.MkdirAll(filepath.Join(vaultDir, "Tasks"), 0750)).To(Succeed())
			Expect(os.WriteFile(
				filepath.Join(vaultDir, "Tasks", "done.md"),
				[]byte("---\nstatus: completed\ncompleted_date: 2020-01-01\n---\n# done\n"),
				0600,
			)).To(Succeed())
			archiveTestGit(ctx, vaultDir, "add", "-A")
			archiveTestGit(ctx, vaultDir, "commit", "-m", "seed eligible")
			archiveTestGit(ctx, vaultDir, "remote", "add", "origin", remoteDir)
			archiveTestGit(ctx, vaultDir, "push", "-u", "origin", "main")

			writeConfig(`    archive:
      enabled: true
      after_days: 7
`)
		})

		It("Archive cleanup dry run prints the move plan", func() {
			GinkgoT().Setenv("XDG_CACHE_HOME", tempCacheDir)
			beforeHead := archiveTestGit(ctx, remoteDir, "rev-parse", "HEAD")

			out, err := archiveTestCaptureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{
						"--config", configPath,
						"archive", "cleanup", "--dry-run", "--vault", "test",
					},
				)
			})
			Expect(err).To(BeNil())
			Expect(out).To(ContainSubstring(
				"would move done -> archive/2020/01/01/done.md\n",
			))
			Expect(out).To(ContainSubstring("would move count=1\n"))
			Expect(archiveTestGit(ctx, remoteDir, "rev-parse", "HEAD")).To(Equal(beforeHead))
			paths := archiveTestGit(ctx, remoteDir, "ls-tree", "-r", "--name-only", "HEAD")
			Expect(paths).To(ContainSubstring("Tasks/done.md"))
			Expect(paths).NotTo(ContainSubstring("Tasks/archive/"))
		})

		It("Archive cleanup real run prints the summary line", func() {
			GinkgoT().Setenv("XDG_CACHE_HOME", tempCacheDir)

			out, err := archiveTestCaptureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{
						"--config", configPath,
						"archive", "cleanup", "--vault", "test",
					},
				)
			})
			Expect(err).To(BeNil())
			Expect(out).To(MatchRegexp(
				`moved=1 pushes=1 attempts=1 elapsed=\d+\.\ds\n$`,
			))
			paths := archiveTestGit(ctx, remoteDir, "ls-tree", "-r", "--name-only", "HEAD")
			Expect(paths).NotTo(ContainSubstring("Tasks/done.md"))
			Expect(paths).To(ContainSubstring("Tasks/archive/2020/01/01/done.md"))
		})
	})

	Context("Archive rejecting remote", func() {
		BeforeEach(func() {
			Expect(os.MkdirAll(remoteDir, 0750)).To(Succeed())
			archiveTestGit(ctx, remoteDir, "init", "--bare", "-b", "main")

			initGitVault(ctx, vaultDir)
			Expect(os.MkdirAll(filepath.Join(vaultDir, "Tasks"), 0750)).To(Succeed())
			Expect(os.WriteFile(
				filepath.Join(vaultDir, "Tasks", "done.md"),
				[]byte("---\nstatus: completed\ncompleted_date: 2020-01-01\n---\n# done\n"),
				0600,
			)).To(Succeed())
			archiveTestGit(ctx, vaultDir, "add", "-A")
			archiveTestGit(ctx, vaultDir, "commit", "-m", "seed eligible")
			archiveTestGit(ctx, vaultDir, "remote", "add", "origin", remoteDir)
			archiveTestGit(ctx, vaultDir, "push", "-u", "origin", "main")

			hookPath := filepath.Join(remoteDir, "hooks", "pre-receive")
			Expect(os.WriteFile(
				hookPath,
				[]byte("#!/bin/sh\necho 'reject all pushes' >&2\nexit 1\n"),
				0755,
			)).To(Succeed())

			writeConfig(`    archive:
      enabled: true
      after_days: 7
`)
		})

		It("Archive cleanup reports skipped page and exits 1 after 5 attempts", func() {
			GinkgoT().Setenv("XDG_CACHE_HOME", tempCacheDir)

			out, err := archiveTestCaptureStdout(func() error {
				return cli.Run(
					ctx,
					[]string{
						"--config", configPath,
						"archive", "cleanup", "--vault", "test",
					},
				)
			})
			Expect(err).NotTo(BeNil())
			Expect(exitCodeOf(err)).To(Equal(1))
			Expect(out).To(ContainSubstring(
				"skipped done: push rejected after 5 attempts\n",
			))
			Expect(out).To(MatchRegexp(
				`moved=0 pushes=0 attempts=5 elapsed=\d+\.\ds\n$`,
			))
		})

		It("Archive cleanup honours --max-attempts 2 and exits 1", func() {
			GinkgoT().Setenv("XDG_CACHE_HOME", tempCacheDir)

			out, err := archiveTestCaptureStdout(func() error {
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
			Expect(exitCodeOf(err)).To(Equal(1))
			Expect(out).To(ContainSubstring(
				"skipped done: push rejected after 2 attempts\n",
			))
			Expect(out).To(MatchRegexp(
				`moved=0 pushes=0 attempts=2 elapsed=\d+\.\ds\n$`,
			))
		})
	})
})
