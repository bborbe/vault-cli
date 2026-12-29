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
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/cli"
)

// captureStdout runs fn while capturing os.Stdout.
func captureLogStdout(run func() error) (string, error) {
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

// writeLogConfig writes a vault config naming the standard test folders and
// appending the supplied per-vault extra YAML block.
func writeLogConfig(configPath, vaultDir, extra string) {
	configData := fmt.Sprintf(`current_user: user@example.com
vaults:
  test:
    name: test
    path: %s
    topics_dir: 23 Topics
    goals_dir: 24 Goals
    tasks_dir: 25 Tasks
%s`, vaultDir, extra)
	Expect(os.WriteFile(configPath, []byte(configData), 0o600)).To(Succeed())
}

var _ = Describe("Log append", func() {
	var (
		ctx        context.Context
		tempDir    string
		vaultDir   string
		configPath string
		pagePath   string
		logPath    string
		pageBefore []byte
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		tempDir, err = os.MkdirTemp("", "vault-cli-log-append-test-*")
		Expect(err).To(BeNil())

		vaultDir = filepath.Join(tempDir, "vault")
		Expect(os.MkdirAll(filepath.Join(vaultDir, "23 Topics"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir, "24 Goals"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir, "25 Tasks"), 0o750)).To(Succeed())

		configPath = filepath.Join(tempDir, "config.yaml")
		writeLogConfig(configPath, vaultDir, "")

		pagePath = filepath.Join(vaultDir, "23 Topics", "Fleet.md")
		pageBefore = []byte("---\ntitle: Fleet\nTags: topic\n---\n# Fleet\n")
		Expect(os.WriteFile(pagePath, pageBefore, 0o600)).To(Succeed())
		logPath = filepath.Join(vaultDir, "logs", "topics", "Fleet Log.md")
	})

	AfterEach(func() {
		_ = os.RemoveAll(tempDir)
	})

	It("Log append writes the entry and the log link", func() {
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"log", "append", "Fleet", "--text", "did the thing", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(Equal(logPath + "\n"))

		logBytes, err := os.ReadFile(logPath)
		Expect(err).To(BeNil())
		today := time.Now().Format("2006-01-02")
		Expect(string(logBytes)).To(Equal(
			"---\npage_type: log\n---\n\n- " + today + " — did the thing\n",
		))

		pageBytes, err := os.ReadFile(pagePath)
		Expect(err).To(BeNil())
		Expect(string(pageBytes)).To(ContainSubstring("Log: [[Fleet Log]]"))
		Expect(string(pageBytes)).To(ContainSubstring("title: Fleet"))
		Expect(string(pageBytes)).To(ContainSubstring("# Fleet"))
	})

	It("Log append a second time adds one link and both entries", func() {
		_, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"log", "append", "Fleet", "--text", "did the thing", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		_, err = captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"log", "append", "Fleet", "--text", "did another thing", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())

		pageBytes, err := os.ReadFile(pagePath)
		Expect(err).To(BeNil())
		Expect(strings.Count(string(pageBytes), "Log: [[Fleet Log]]")).To(Equal(1))

		logBytes, err := os.ReadFile(logPath)
		Expect(err).To(BeNil())
		today := time.Now().Format("2006-01-02")
		Expect(string(logBytes)).To(Equal(
			"---\npage_type: log\n---\n\n" +
				"- " + today + " — did the thing\n" +
				"- " + today + " — did another thing\n",
		))
	})

	It("Log append json prints the log path", func() {
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"log", "append", "Fleet", "--text", "did the thing",
				"--vault", "test", "--output", "json",
			})
		})
		Expect(err).To(BeNil())

		var payload map[string]any
		Expect(json.Unmarshal([]byte(out), &payload)).To(Succeed())
		Expect(payload["path"]).To(Equal(logPath))
		Expect(payload).To(HaveLen(1))
	})
})

var _ = Describe("Log page resolution", func() {
	var (
		ctx        context.Context
		tempDir    string
		vaultDir   string
		configPath string
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		tempDir, err = os.MkdirTemp("", "vault-cli-log-resolve-test-*")
		Expect(err).To(BeNil())

		vaultDir = filepath.Join(tempDir, "vault")
		Expect(os.MkdirAll(filepath.Join(vaultDir, "23 Topics"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir, "24 Goals"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir, "25 Tasks"), 0o750)).To(Succeed())

		configPath = filepath.Join(tempDir, "config.yaml")
		writeLogConfig(configPath, vaultDir, "")

		page := []byte("---\nTags: x\n---\n# Page\n")
		Expect(os.WriteFile(filepath.Join(vaultDir, "23 Topics", "Topic.md"), page, 0o600)).
			To(Succeed())
		Expect(os.WriteFile(filepath.Join(vaultDir, "24 Goals", "Goal.md"), page, 0o600)).
			To(Succeed())
		Expect(os.WriteFile(filepath.Join(vaultDir, "25 Tasks", "Task.md"), page, 0o600)).
			To(Succeed())
	})

	AfterEach(func() {
		_ = os.RemoveAll(tempDir)
	})

	It("Log page resolution resolves a page in each folder", func() {
		cases := []struct {
			page    string
			logPath string
		}{
			{"Topic", filepath.Join(vaultDir, "logs", "topics", "Topic Log.md")},
			{"Goal", filepath.Join(vaultDir, "logs", "goals", "Goal Log.md")},
			{"Task", filepath.Join(vaultDir, "logs", "tasks", "Task Log.md")},
		}
		for _, tc := range cases {
			out, err := captureLogStdout(func() error {
				return cli.Run(ctx, []string{
					"--config", configPath,
					"log", "append", tc.page, "--text", "entry", "--vault", "test",
				})
			})
			Expect(err).To(BeNil())
			Expect(out).To(Equal(tc.logPath + "\n"))
			Expect(tc.logPath).To(BeAnExistingFile())
		}
	})

	It("Log page resolution refuses an unknown name", func() {
		_, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"log", "append", "Nope", "--text", "entry", "--vault", "test",
			})
		})
		Expect(err).NotTo(BeNil())
		Expect(err.Error()).To(ContainSubstring("Nope"))
		Expect(filepath.Join(vaultDir, "logs")).NotTo(BeAnExistingFile())
	})

	It("Log page resolution refuses a name found in two folders", func() {
		page := []byte("---\nTags: x\n---\n# Twin\n")
		topicPath := filepath.Join(vaultDir, "23 Topics", "Twin.md")
		goalPath := filepath.Join(vaultDir, "24 Goals", "Twin.md")
		Expect(os.WriteFile(topicPath, page, 0o600)).To(Succeed())
		Expect(os.WriteFile(goalPath, page, 0o600)).To(Succeed())

		_, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"log", "append", "Twin", "--text", "entry", "--vault", "test",
			})
		})
		Expect(err).NotTo(BeNil())
		Expect(err.Error()).To(ContainSubstring(topicPath))
		Expect(err.Error()).To(ContainSubstring(goalPath))
		Expect(filepath.Join(vaultDir, "logs")).NotTo(BeAnExistingFile())
	})

	It("Log page resolution refuses a name containing a slash or dot dot", func() {
		for _, name := range []string{"../evil", "a/b"} {
			_, err := captureLogStdout(func() error {
				return cli.Run(ctx, []string{
					"--config", configPath,
					"log", "append", name, "--text", "entry", "--vault", "test",
				})
			})
			Expect(err).NotTo(BeNil())
		}
		Expect(filepath.Join(vaultDir, "logs")).NotTo(BeAnExistingFile())
	})
})

var _ = Describe("Log tail", func() {
	var (
		ctx        context.Context
		tempDir    string
		vaultDir   string
		configPath string
		logPath    string
		entries    []string
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		tempDir, err = os.MkdirTemp("", "vault-cli-log-tail-test-*")
		Expect(err).To(BeNil())

		vaultDir = filepath.Join(tempDir, "vault")
		Expect(os.MkdirAll(filepath.Join(vaultDir, "23 Topics"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir, "24 Goals"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir, "25 Tasks"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir, "logs", "topics"), 0o750)).To(Succeed())

		configPath = filepath.Join(tempDir, "config.yaml")
		writeLogConfig(configPath, vaultDir, "")

		Expect(os.WriteFile(
			filepath.Join(vaultDir, "23 Topics", "Fleet.md"),
			[]byte("---\nTags: topic\n---\n# Fleet\n"),
			0o600,
		)).To(Succeed())

		logPath = filepath.Join(vaultDir, "logs", "topics", "Fleet Log.md")
		var builder strings.Builder
		builder.WriteString("---\npage_type: log\n---\n\n")
		entries = make([]string, 0, 25)
		for i := 1; i <= 25; i++ {
			entry := fmt.Sprintf("- 2026-12-01 — entry %02d", i)
			entries = append(entries, entry)
			builder.WriteString(entry + "\n")
		}
		Expect(os.WriteFile(logPath, []byte(builder.String()), 0o600)).To(Succeed())
	})

	AfterEach(func() {
		_ = os.RemoveAll(tempDir)
	})

	It("Log tail -n 20 prints the newest 20 entries oldest to newest", func() {
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"log", "tail", "Fleet", "-n", "20", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(Equal(strings.Join(entries[5:], "\n") + "\n"))
	})

	It("Log tail defaults to 20 entries", func() {
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"log", "tail", "Fleet", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(Equal(strings.Join(entries[5:], "\n") + "\n"))
	})

	It("Log tail -n 3 prints the newest 3 entries", func() {
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"log", "tail", "Fleet", "-n", "3", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(Equal(strings.Join(entries[22:], "\n") + "\n"))
	})

	It("Log tail json prints an array of the newest 20 entries", func() {
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"log", "tail", "Fleet", "--vault", "test", "--output", "json",
			})
		})
		Expect(err).To(BeNil())

		var payload []string
		Expect(json.Unmarshal([]byte(out), &payload)).To(Succeed())
		Expect(payload).To(Equal(entries[5:]))
	})

	It("Log tail of a page with no log file prints nothing", func() {
		Expect(os.Remove(logPath)).To(Succeed())
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"log", "tail", "Fleet", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(BeEmpty())
	})
})

var _ = Describe("Log move", func() {
	var (
		ctx         context.Context
		tempDir     string
		vaultDir    string
		configPath  string
		topicPath   string
		goalPath    string
		taskPath    string
		topicBefore []byte
		goalBefore  []byte
		taskBefore  []byte
	)

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		tempDir, err = os.MkdirTemp("", "vault-cli-log-move-test-*")
		Expect(err).To(BeNil())

		vaultDir = filepath.Join(tempDir, "vault")
		Expect(os.MkdirAll(filepath.Join(vaultDir, "23 Topics"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir, "24 Goals"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir, "25 Tasks"), 0o750)).To(Succeed())

		configPath = filepath.Join(tempDir, "config.yaml")

		topicPath = filepath.Join(vaultDir, "23 Topics", "Topic.md")
		topicBefore = []byte("---\nstatus: in_progress\n---\n# Topic\n# Progress\n- 2026-12-01 — topic entry\n")
		Expect(os.WriteFile(topicPath, topicBefore, 0o600)).To(Succeed())

		goalPath = filepath.Join(vaultDir, "24 Goals", "Goal.md")
		goalBefore = []byte("---\nstatus: in_progress\n---\n# Goal\n# Progress\n- 2026-12-01 — goal entry\n")
		Expect(os.WriteFile(goalPath, goalBefore, 0o600)).To(Succeed())

		taskPath = filepath.Join(vaultDir, "25 Tasks", "Task.md")
		taskBefore = []byte("---\nstatus: in_progress\n---\n# Task\n# Progress\n- 2026-12-01 — task entry\n")
		Expect(os.WriteFile(taskPath, taskBefore, 0o600)).To(Succeed())
	})

	AfterEach(func() {
		_ = os.RemoveAll(tempDir)
	})

	topicLog := func() string {
		return filepath.Join(vaultDir, "logs", "topics", "Topic Log.md")
	}
	goalLog := func() string {
		return filepath.Join(vaultDir, "logs", "goals", "Goal Log.md")
	}
	taskLog := func() string {
		return filepath.Join(vaultDir, "logs", "tasks", "Task Log.md")
	}

	It("Log move with no log config block moves nothing", func() {
		writeLogConfig(configPath, vaultDir, "")
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "log", "move", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(BeEmpty())
		Expect(filepath.Join(vaultDir, "logs")).NotTo(BeAnExistingFile())

		got, err := os.ReadFile(topicPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(topicBefore))
		got, err = os.ReadFile(goalPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(goalBefore))
		got, err = os.ReadFile(taskPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(taskBefore))
	})

	It("Log move with topics true moves only the topic entry", func() {
		writeLogConfig(configPath, vaultDir, "    log:\n      move:\n        topics: true\n")
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "log", "move", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(ContainSubstring("moved Topic: - 2026-12-01 — topic entry"))

		logBytes, err := os.ReadFile(topicLog())
		Expect(err).To(BeNil())
		Expect(string(logBytes)).To(Equal(
			"---\npage_type: log\n---\n\n- 2026-12-01 — topic entry\n",
		))

		topicBytes, err := os.ReadFile(topicPath)
		Expect(err).To(BeNil())
		Expect(string(topicBytes)).NotTo(ContainSubstring("topic entry"))
		Expect(string(topicBytes)).To(ContainSubstring("Log: [[Topic Log]]"))

		got, err := os.ReadFile(goalPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(goalBefore))
		got, err = os.ReadFile(taskPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(taskBefore))
		Expect(goalLog()).NotTo(BeAnExistingFile())
		Expect(taskLog()).NotTo(BeAnExistingFile())
	})

	It("Log move with goals true moves only the goal entry", func() {
		writeLogConfig(configPath, vaultDir, "    log:\n      move:\n        goals: true\n")
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "log", "move", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(ContainSubstring("moved Goal: - 2026-12-01 — goal entry"))
		Expect(goalLog()).To(BeAnExistingFile())
		Expect(topicLog()).NotTo(BeAnExistingFile())
		Expect(taskLog()).NotTo(BeAnExistingFile())

		got, err := os.ReadFile(topicPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(topicBefore))
		got, err = os.ReadFile(taskPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(taskBefore))
	})

	It("Log move with --page moves only the named page", func() {
		writeLogConfig(
			configPath,
			vaultDir,
			"    log:\n      move:\n        topics: true\n        goals: true\n",
		)
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "log", "move", "--vault", "test", "--page", "Goal",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(ContainSubstring("moved Goal: - 2026-12-01 — goal entry"))
		Expect(out).NotTo(ContainSubstring("moved Topic"))
		Expect(goalLog()).To(BeAnExistingFile())
		Expect(topicLog()).NotTo(BeAnExistingFile())

		got, err := os.ReadFile(topicPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(topicBefore))
	})

	It("Log move with an unknown --page name fails and moves nothing", func() {
		writeLogConfig(configPath, vaultDir, "    log:\n      move:\n        topics: true\n")
		_, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "log", "move", "--vault", "test", "--page", "Missing",
			})
		})
		Expect(err).ToNot(BeNil())
		Expect(err.Error()).To(ContainSubstring("Missing"))
		Expect(topicLog()).NotTo(BeAnExistingFile())
		got, readErr := os.ReadFile(topicPath)
		Expect(readErr).To(BeNil())
		Expect(got).To(Equal(topicBefore))
	})

	It("Log move with --page validates every vault before moving anything", func() {
		vaultDir2 := filepath.Join(tempDir, "vault2")
		Expect(os.MkdirAll(filepath.Join(vaultDir2, "23 Topics"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir2, "24 Goals"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir2, "25 Tasks"), 0o750)).To(Succeed())
		configData := fmt.Sprintf(`current_user: user@example.com
vaults:
  test:
    name: test
    path: %s
    topics_dir: 23 Topics
    goals_dir: 24 Goals
    tasks_dir: 25 Tasks
    log:
      move:
        topics: true
  test2:
    name: test2
    path: %s
    topics_dir: 23 Topics
    goals_dir: 24 Goals
    tasks_dir: 25 Tasks
    log:
      move:
        topics: true
`, vaultDir, vaultDir2)
		Expect(os.WriteFile(configPath, []byte(configData), 0o600)).To(Succeed())

		_, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "log", "move", "--page", "Topic",
			})
		})
		Expect(err).ToNot(BeNil())
		Expect(topicLog()).NotTo(BeAnExistingFile())
		got, readErr := os.ReadFile(topicPath)
		Expect(readErr).To(BeNil())
		Expect(got).To(Equal(topicBefore))
	})

	It("Log move with tasks true moves only the task entry", func() {
		writeLogConfig(configPath, vaultDir, "    log:\n      move:\n        tasks: true\n")
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "log", "move", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(ContainSubstring("moved Task: - 2026-12-01 — task entry"))
		Expect(taskLog()).To(BeAnExistingFile())
		Expect(topicLog()).NotTo(BeAnExistingFile())
		Expect(goalLog()).NotTo(BeAnExistingFile())

		got, err := os.ReadFile(topicPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(topicBefore))
		got, err = os.ReadFile(goalPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(goalBefore))
	})

	It("Log move reports an unparseable page as skipped", func() {
		writeLogConfig(configPath, vaultDir, "    log:\n      move:\n        topics: true\n")
		brokenPath := filepath.Join(vaultDir, "23 Topics", "Broken.md")
		brokenBefore := []byte("# Broken\n# Progress\n- 2026-12-01 — broken entry\n")
		Expect(os.WriteFile(brokenPath, brokenBefore, 0o600)).To(Succeed())

		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "log", "move", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(ContainSubstring("skipped Broken: "))

		got, err := os.ReadFile(brokenPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(brokenBefore))
		Expect(filepath.Join(vaultDir, "logs", "topics", "Broken Log.md")).
			NotTo(BeAnExistingFile())
	})

	It("Log move dry-run prints the entries and writes nothing", func() {
		writeLogConfig(configPath, vaultDir, "    log:\n      move:\n        topics: true\n")
		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "log", "move", "--dry-run", "--vault", "test",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(ContainSubstring("would move Topic: - 2026-12-01 — topic entry"))
		Expect(filepath.Join(vaultDir, "logs")).NotTo(BeAnExistingFile())

		got, err := os.ReadFile(topicPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(topicBefore))
		got, err = os.ReadFile(goalPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(goalBefore))
		got, err = os.ReadFile(taskPath)
		Expect(err).To(BeNil())
		Expect(got).To(Equal(taskBefore))
	})

	It("Log move with two vaults and json output prints one JSON document", func() {
		vaultDir2 := filepath.Join(tempDir, "vault2")
		Expect(os.MkdirAll(filepath.Join(vaultDir2, "23 Topics"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir2, "24 Goals"), 0o750)).To(Succeed())
		Expect(os.MkdirAll(filepath.Join(vaultDir2, "25 Tasks"), 0o750)).To(Succeed())
		topicPath2 := filepath.Join(vaultDir2, "23 Topics", "Topic2.md")
		topicBefore2 := []byte("---\nstatus: in_progress\n---\n# Topic2\n# Progress\n- 2026-12-01 — topic2 entry\n")
		Expect(os.WriteFile(topicPath2, topicBefore2, 0o600)).To(Succeed())

		configData := fmt.Sprintf(`current_user: user@example.com
vaults:
  test:
    name: test
    path: %s
    topics_dir: 23 Topics
    goals_dir: 24 Goals
    tasks_dir: 25 Tasks
    log:
      move:
        topics: true
  test2:
    name: test2
    path: %s
    topics_dir: 23 Topics
    goals_dir: 24 Goals
    tasks_dir: 25 Tasks
    log:
      move:
        topics: true
`, vaultDir, vaultDir2)
		Expect(os.WriteFile(configPath, []byte(configData), 0o600)).To(Succeed())

		out, err := captureLogStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "--output", "json", "log", "move",
			})
		})
		Expect(err).To(BeNil())
		var parsed []map[string]any
		Expect(json.Unmarshal([]byte(out), &parsed)).To(Succeed())
		Expect(parsed).To(HaveLen(2))
		// The vault order is map iteration order, so compare the set of names.
		names := make([]string, 0, len(parsed))
		for _, entry := range parsed {
			names = append(names, fmt.Sprint(entry["vault"]))
		}
		Expect(names).To(ConsistOf("test", "test2"))

		Expect(topicLog()).To(BeAnExistingFile())
		Expect(filepath.Join(vaultDir2, "logs", "topics", "Topic2 Log.md")).To(BeAnExistingFile())
	})
})
