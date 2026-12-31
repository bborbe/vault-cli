// Copyright (c) 2025 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package integration_test

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gbytes"
	"github.com/onsi/gomega/gexec"
	"gopkg.in/yaml.v3"
)

// createTempVault creates a temporary vault with tasks, goals, and config file
func createTempVault(
	tasks map[string]string,
) (vaultPath string, configPath string, cleanup func()) {
	return createTempVaultWithGoals(tasks, nil)
}

// duplicateKeyTaskContent returns a task file whose frontmatter declares
// task_identifier n times, so the YAML parse raises n(n-1)/2 duplicate-key
// errors — the shape that produced a 332 MB warning record before spec 059.
func duplicateKeyTaskContent(n int) string {
	var sb strings.Builder
	sb.WriteString("---\n")
	for i := 0; i < n; i++ {
		sb.WriteString("task_identifier: 11111111-1111-4111-a111-111111111111\n")
	}
	sb.WriteString("---\n# Broken\n")
	return sb.String()
}

// createTempVaultWithGoals creates a temporary vault with tasks, goals, and config file
func createTempVaultWithGoals(
	tasks map[string]string,
	goals map[string]string,
) (vaultPath string, configPath string, cleanup func()) {
	var err error
	vaultPath, err = os.MkdirTemp("", "vault-*")
	Expect(err).NotTo(HaveOccurred())

	tasksDir := filepath.Join(vaultPath, "Tasks")
	err = os.MkdirAll(tasksDir, 0755)
	Expect(err).NotTo(HaveOccurred())

	for name, content := range tasks {
		taskPath := filepath.Join(tasksDir, name+".md")
		err = os.WriteFile(taskPath, []byte(content), 0600)
		Expect(err).NotTo(HaveOccurred())
	}

	if goals != nil {
		goalsDir := filepath.Join(vaultPath, "Goals")
		err = os.MkdirAll(goalsDir, 0755)
		Expect(err).NotTo(HaveOccurred())

		for name, content := range goals {
			goalPath := filepath.Join(goalsDir, name+".md")
			err = os.WriteFile(goalPath, []byte(content), 0600)
			Expect(err).NotTo(HaveOccurred())
		}
	}

	configContent := fmt.Sprintf(`default_vault: test
vaults:
  test:
    name: test
    path: %s
    tasks_dir: Tasks
    goals_dir: Goals
`, vaultPath)

	configFile, err := os.CreateTemp("", "vault-config-*.yaml")
	Expect(err).NotTo(HaveOccurred())
	_, err = configFile.WriteString(configContent)
	Expect(err).NotTo(HaveOccurred())
	err = configFile.Close()
	Expect(err).NotTo(HaveOccurred())

	return vaultPath, configFile.Name(), func() {
		_ = os.RemoveAll(vaultPath)
		_ = os.Remove(configFile.Name())
	}
}

// createTempVaultWithCurrentUser creates a temporary vault with tasks, a config
// that names current_user, and a claude_script that is deliberately not installed.
//
// current_user is load-bearing: `task work-on` calls config.GetCurrentUser and
// errors out when it is unset, so the work-on specs need this shape.
// The uninstalled claude_script keeps the work-on path's starter nil, which is the
// same guard createTempVaultWithTopicPages uses — these specs drive the
// cached-session branch, which spawns nothing.
func createTempVaultWithCurrentUser(
	tasks map[string]string,
) (vaultPath string, configPath string, cleanup func()) {
	var err error
	vaultPath, err = os.MkdirTemp("", "vault-*")
	Expect(err).NotTo(HaveOccurred())

	tasksDir := filepath.Join(vaultPath, "Tasks")
	err = os.MkdirAll(tasksDir, 0755)
	Expect(err).NotTo(HaveOccurred())

	for name, content := range tasks {
		taskPath := filepath.Join(tasksDir, name+".md")
		err = os.WriteFile(taskPath, []byte(content), 0600)
		Expect(err).NotTo(HaveOccurred())
	}

	configContent := fmt.Sprintf(`default_vault: test
current_user: tester@example.com
vaults:
  test:
    name: test
    path: %s
    tasks_dir: Tasks
    goals_dir: Goals
    claude_script: "claude-not-installed-for-tests"
`, vaultPath)

	configFile, err := os.CreateTemp("", "vault-config-*.yaml")
	Expect(err).NotTo(HaveOccurred())
	_, err = configFile.WriteString(configContent)
	Expect(err).NotTo(HaveOccurred())
	err = configFile.Close()
	Expect(err).NotTo(HaveOccurred())

	return vaultPath, configFile.Name(), func() {
		_ = os.RemoveAll(vaultPath)
		_ = os.Remove(configFile.Name())
	}
}

// createTempVaultWithTopics creates a temporary vault whose config sets
// topics_dir, and returns the vault path, the config path and a cleanup func.
func createTempVaultWithTopics(topicsDir string) (vaultPath string, configPath string, cleanup func()) {
	var err error
	vaultPath, err = os.MkdirTemp("", "vault-*")
	Expect(err).NotTo(HaveOccurred())

	tasksDir := filepath.Join(vaultPath, "Tasks")
	err = os.MkdirAll(tasksDir, 0755)
	Expect(err).NotTo(HaveOccurred())

	configContent := fmt.Sprintf(`default_vault: test
vaults:
  test:
    name: test
    path: %s
    tasks_dir: Tasks
    topics_dir: "%s"
`, vaultPath, topicsDir)

	configFile, err := os.CreateTemp("", "vault-config-*.yaml")
	Expect(err).NotTo(HaveOccurred())
	_, err = configFile.WriteString(configContent)
	Expect(err).NotTo(HaveOccurred())
	err = configFile.Close()
	Expect(err).NotTo(HaveOccurred())

	return vaultPath, configFile.Name(), func() {
		_ = os.RemoveAll(vaultPath)
		_ = os.Remove(configFile.Name())
	}
}

// createTempVaultWithTopicPages creates a temporary vault whose config sets
// topics_dir, current_user and a claude_script that is deliberately not installed,
// and whose topics and goals directories contain the given pages.
//
// The uninstalled claude_script is load-bearing: ops.NewClaudeSessionStarter calls
// exec.LookPath on it, which fails, so the starter is nil and the work-on path takes
// ErrStarterUnavailable as a soft warning instead of spawning a real headless turn.
func createTempVaultWithTopicPages(
	topicsDir string,
	topics map[string]string,
	goals map[string]string,
) (vaultPath string, configPath string, cleanup func()) {
	var err error
	vaultPath, err = os.MkdirTemp("", "vault-*")
	Expect(err).NotTo(HaveOccurred())

	tasksDir := filepath.Join(vaultPath, "Tasks")
	err = os.MkdirAll(tasksDir, 0755)
	Expect(err).NotTo(HaveOccurred())

	topicsDirPath := filepath.Join(vaultPath, topicsDir)
	err = os.MkdirAll(topicsDirPath, 0755)
	Expect(err).NotTo(HaveOccurred())

	for name, content := range topics {
		topicPath := filepath.Join(topicsDirPath, name+".md")
		err = os.WriteFile(topicPath, []byte(content), 0600)
		Expect(err).NotTo(HaveOccurred())
	}

	goalsDir := filepath.Join(vaultPath, "Goals")
	err = os.MkdirAll(goalsDir, 0755)
	Expect(err).NotTo(HaveOccurred())

	for name, content := range goals {
		goalPath := filepath.Join(goalsDir, name+".md")
		err = os.WriteFile(goalPath, []byte(content), 0600)
		Expect(err).NotTo(HaveOccurred())
	}

	configContent := fmt.Sprintf(`default_vault: test
current_user: tester@example.com
vaults:
  test:
    name: test
    path: %s
    tasks_dir: Tasks
    goals_dir: Goals
    topics_dir: "%s"
    claude_script: "claude-not-installed-for-tests"
`, vaultPath, topicsDir)

	configFile, err := os.CreateTemp("", "vault-config-*.yaml")
	Expect(err).NotTo(HaveOccurred())
	_, err = configFile.WriteString(configContent)
	Expect(err).NotTo(HaveOccurred())
	err = configFile.Close()
	Expect(err).NotTo(HaveOccurred())

	return vaultPath, configFile.Name(), func() {
		_ = os.RemoveAll(vaultPath)
		_ = os.Remove(configFile.Name())
	}
}

// helpLeafNames parses the `Available Commands:` block out of a cobra help output
// and returns the leaf names in the order cobra prints them.
//
// The block runs from the `Available Commands:` line to the next blank line; only
// lines beginning with two spaces and a lowercase letter are leaves. Returning the
// names in print order lets a caller compare two command groups member for member.
func helpLeafNames(help string) []string {
	lines := strings.Split(help, "\n")
	inBlock := false
	var leaves []string
	for _, line := range lines {
		if strings.HasPrefix(line, "Available Commands:") {
			inBlock = true
			continue
		}
		if !inBlock {
			continue
		}
		if strings.TrimSpace(line) == "" {
			break
		}
		if len(line) < 3 || !strings.HasPrefix(line, "  ") {
			continue
		}
		if line[2] < 'a' || line[2] > 'z' {
			continue
		}
		leaves = append(leaves, strings.Fields(line)[0])
	}
	return leaves
}

// showPhaseField runs `<entityType> show <name> --output json` against the given
// config and returns the value at `.fields.phase`.
//
// It fails the spec if the field is absent, so a caller comparing a topic's phase to
// a goal's phase cannot pass vacuously on two missing keys.
func showPhaseField(configPath, entityType, name string) string {
	cmd := exec.Command(
		binPath, "--config", configPath, "--vault", "test",
		entityType, "show", name, "--output", "json",
	)
	session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
	Expect(err).NotTo(HaveOccurred())
	Eventually(session).Should(gexec.Exit(0))

	var parsed map[string]any
	Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
	fields, ok := parsed["fields"].(map[string]any)
	Expect(ok).To(BeTrue(), "%s show emitted no fields object", entityType)
	phase, present := fields["phase"]
	Expect(present).To(BeTrue(), "%s show emitted no phase key", entityType)
	phaseStr, ok := phase.(string)
	Expect(ok).To(BeTrue(), "%s show phase is not a string", entityType)
	return phaseStr
}

// countTagEntries counts the entries under the `tags:` frontmatter key of a page
// file as written on disk, in both the inline (`tags: [a, b]`) and the block
// (`tags:` followed by indented `- a` lines) shapes.
//
// Asserting against the file rather than against the command's own output is what
// makes the add/remove spec a state-transition test.
func countTagEntries(filePath string) int {
	content, err := os.ReadFile(filePath) //#nosec G304 -- test file
	Expect(err).NotTo(HaveOccurred())

	count := 0
	inBlock := false
	for _, line := range strings.Split(string(content), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "tags:") {
			inline := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "tags:")), "[]")
			inBlock = inline == ""
			count += countCommaSeparated(inline)
			continue
		}
		if inBlock && strings.HasPrefix(trimmed, "- ") {
			count++
			continue
		}
		if trimmed != "" {
			inBlock = false
		}
	}
	return count
}

// countCommaSeparated counts the non-empty comma-separated items in s.
func countCommaSeparated(s string) int {
	count := 0
	for _, item := range strings.Split(s, ",") {
		if strings.TrimSpace(item) != "" {
			count++
		}
	}
	return count
}

// createTempVaultWithBrokers creates a temporary vault whose config carries a
// notification section naming the given brokers, and returns the vault path, the
// config path and a cleanup func.
func createTempVaultWithBrokers(
	brokers, topicPrefix string,
) (vaultPath string, configPath string, cleanup func()) {
	var err error
	vaultPath, err = os.MkdirTemp("", "vault-*")
	Expect(err).NotTo(HaveOccurred())

	tasksDir := filepath.Join(vaultPath, "Tasks")
	err = os.MkdirAll(tasksDir, 0755)
	Expect(err).NotTo(HaveOccurred())

	configContent := fmt.Sprintf(`default_vault: test
vaults:
  test:
    name: test
    path: %s
    tasks_dir: Tasks
notification:
  brokers: "%s"
  topic_prefix: "%s"
`, vaultPath, brokers, topicPrefix)

	configFile, err := os.CreateTemp("", "vault-config-*.yaml")
	Expect(err).NotTo(HaveOccurred())
	_, err = configFile.WriteString(configContent)
	Expect(err).NotTo(HaveOccurred())
	err = configFile.Close()
	Expect(err).NotTo(HaveOccurred())

	return vaultPath, configFile.Name(), func() {
		_ = os.RemoveAll(vaultPath)
		_ = os.Remove(configFile.Name())
	}
}

// createTwoTempVaults creates two temporary vaults (alpha and beta) each with
// Tasks and Goals directories, plus a shared config file with
// default_vault: alpha and both vaults configured.
func createTwoTempVaults(
	tasksA, goalsA, tasksB, goalsB map[string]string,
) (vaultPathA, vaultPathB, configPath string, cleanup func()) {
	var err error
	vaultPathA, err = os.MkdirTemp("", "vault-alpha-*")
	Expect(err).NotTo(HaveOccurred())
	vaultPathB, err = os.MkdirTemp("", "vault-beta-*")
	Expect(err).NotTo(HaveOccurred())

	writeVaultFiles := func(vaultPath string, tasks, goals map[string]string) {
		tasksDir := filepath.Join(vaultPath, "Tasks")
		err = os.MkdirAll(tasksDir, 0755)
		Expect(err).NotTo(HaveOccurred())

		for name, content := range tasks {
			taskPath := filepath.Join(tasksDir, name+".md")
			err = os.WriteFile(taskPath, []byte(content), 0600)
			Expect(err).NotTo(HaveOccurred())
		}

		goalsDir := filepath.Join(vaultPath, "Goals")
		err = os.MkdirAll(goalsDir, 0755)
		Expect(err).NotTo(HaveOccurred())

		for name, content := range goals {
			goalPath := filepath.Join(goalsDir, name+".md")
			err = os.WriteFile(goalPath, []byte(content), 0600)
			Expect(err).NotTo(HaveOccurred())
		}
	}

	writeVaultFiles(vaultPathA, tasksA, goalsA)
	writeVaultFiles(vaultPathB, tasksB, goalsB)

	configContent := fmt.Sprintf(`default_vault: alpha
vaults:
  alpha:
    name: alpha
    path: %s
    tasks_dir: Tasks
    goals_dir: Goals
  beta:
    name: beta
    path: %s
    tasks_dir: Tasks
    goals_dir: Goals
`, vaultPathA, vaultPathB)

	configFile, err := os.CreateTemp("", "vault-config-*.yaml")
	Expect(err).NotTo(HaveOccurred())
	_, err = configFile.WriteString(configContent)
	Expect(err).NotTo(HaveOccurred())
	err = configFile.Close()
	Expect(err).NotTo(HaveOccurred())

	return vaultPathA, vaultPathB, configFile.Name(), func() {
		_ = os.RemoveAll(vaultPathA)
		_ = os.RemoveAll(vaultPathB)
		_ = os.Remove(configFile.Name())
	}
}

var _ = Describe("vault-cli integration tests", func() {
	Describe("vault-cli --help", func() {
		It("exits 0 and shows help text", func() {
			cmd := exec.Command(binPath, "--help")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			Expect(session.Out).To(gbytes.Say("vault-cli"))
			Expect(
				string(session.Out.Contents()),
			).To(ContainSubstring("/.config/vault-cli/config.yaml"))
		})
	})

	Describe("command registration", func() {
		DescribeTable("exits 0 for --help",
			func(args ...string) {
				helpArgs := append(args, "--help")
				cmd := exec.Command(binPath, helpArgs...)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))
			},
			// Task subcommands
			Entry("task list", "task", "list"),
			Entry("task show", "task", "show"),
			Entry("task complete", "task", "complete"),
			Entry("task defer", "task", "defer"),
			Entry("task update", "task", "update"),
			Entry("task work-on", "task", "work-on"),
			Entry("task get", "task", "get"),
			Entry("task set", "task", "set"),
			Entry("task check-name", "task", "check-name"),
			Entry("task approve", "task", "approve"),
			Entry("task request-review", "task", "request-review"),
			Entry("task answer", "task", "answer"),
			Entry("task clear", "task", "clear"),
			Entry("task lint", "task", "lint"),
			Entry("task validate", "task", "validate"),
			Entry("task backfill-identifiers", "task", "backfill-identifiers"),
			Entry("task search", "task", "search"),
			Entry("task watch", "task", "watch"),
			Entry("task add", "task", "add"),
			Entry("task remove", "task", "remove"),
			Entry("task append-metrics-session", "task", "append-metrics-session"),
			Entry("task remove-metrics-session", "task", "remove-metrics-session"),
			// Goal subcommands
			Entry("goal list", "goal", "list"),
			Entry("goal lint", "goal", "lint"),
			Entry("goal search", "goal", "search"),
			Entry("goal show", "goal", "show"),
			Entry("goal get", "goal", "get"),
			Entry("goal set", "goal", "set"),
			Entry("goal clear", "goal", "clear"),
			Entry("goal complete", "goal", "complete"),
			Entry("goal counts", "goal", "counts"),
			Entry("goal approve", "goal", "approve"),
			Entry("goal add", "goal", "add"),
			Entry("goal remove", "goal", "remove"),
			Entry("goal work-on", "goal", "work-on"),
			// Topic subcommands
			Entry("topic list", "topic", "list"),
			Entry("topic lint", "topic", "lint"),
			Entry("topic search", "topic", "search"),
			Entry("topic show", "topic", "show"),
			Entry("topic get", "topic", "get"),
			Entry("topic set", "topic", "set"),
			Entry("topic clear", "topic", "clear"),
			Entry("topic complete", "topic", "complete"),
			Entry("topic counts", "topic", "counts"),
			Entry("topic approve", "topic", "approve"),
			Entry("topic defer", "topic", "defer"),
			Entry("topic add", "topic", "add"),
			Entry("topic remove", "topic", "remove"),
			Entry("topic work-on", "topic", "work-on"),
			// Theme subcommands
			Entry("theme list", "theme", "list"),
			Entry("theme lint", "theme", "lint"),
			Entry("theme search", "theme", "search"),
			Entry("theme show", "theme", "show"),
			Entry("theme get", "theme", "get"),
			Entry("theme set", "theme", "set"),
			Entry("theme clear", "theme", "clear"),
			Entry("theme add", "theme", "add"),
			Entry("theme remove", "theme", "remove"),
			// Objective subcommands
			Entry("objective list", "objective", "list"),
			Entry("objective lint", "objective", "lint"),
			Entry("objective search", "objective", "search"),
			Entry("objective show", "objective", "show"),
			Entry("objective get", "objective", "get"),
			Entry("objective set", "objective", "set"),
			Entry("objective clear", "objective", "clear"),
			Entry("objective complete", "objective", "complete"),
			Entry("objective add", "objective", "add"),
			Entry("objective remove", "objective", "remove"),
			// Vision subcommands
			Entry("vision list", "vision", "list"),
			Entry("vision lint", "vision", "lint"),
			Entry("vision search", "vision", "search"),
			Entry("vision show", "vision", "show"),
			Entry("vision get", "vision", "get"),
			Entry("vision set", "vision", "set"),
			Entry("vision clear", "vision", "clear"),
			Entry("vision add", "vision", "add"),
			Entry("vision remove", "vision", "remove"),
			// Decision subcommands
			Entry("decision list", "decision", "list"),
			Entry("decision ack", "decision", "ack"),
			// Root-level commands
			Entry("search", "search"),
			Entry("resolve", "resolve"),
			Entry("watch", "watch"),
			// Rollup subcommands
			Entry("rollup weekly", "rollup", "weekly"),
			// Archive subcommands
			Entry("archive cleanup", "archive", "cleanup"),
			// Log subcommands
			Entry("log append", "log", "append"),
			Entry("log tail", "log", "tail"),
			Entry("log move", "log", "move"),
			// Filename subcommands
			Entry("filename sanitize", "filename", "sanitize"),
			// Config subcommands
			Entry("config list", "config", "list"),
			Entry("config current-user", "config", "current-user"),
			Entry("config set-baseline", "config", "set-baseline"),
			Entry("config set-a2a-default-cluster", "config", "set-a2a-default-cluster"),
		)
	})

	Describe("vault-cli goal counts", func() {
		runCommand := func(configPath string, args ...string) *gexec.Session {
			fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
			session, err := gexec.Start(
				exec.Command(binPath, fullArgs...),
				GinkgoWriter,
				GinkgoWriter,
			)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		It("exits non-zero and prints one line per mismatch on a stale fixture", func() {
			_, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n" +
						"# Status Summary\nSC 0/1 · DoD 1/1\n" +
						"# Success Criteria\n- [x] done\n" +
						"# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			session := runCommand(configPath, "goal", "counts", "my-goal", "--check")
			Eventually(session).Should(gexec.Exit(1))
			out := string(session.Out.Contents())
			Expect(out).To(ContainSubstring("wrote 0/1"))
			Expect(out).To(ContainSubstring("derived 1/1"))
			Expect(strings.Count(out, "wrote ")).To(Equal(1))
		})

		It("exits zero on a correct fixture", func() {
			_, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n" +
						"# Status Summary\nSC 1/1 · DoD 1/1\n" +
						"# Success Criteria\n- [x] done\n" +
						"# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			Eventually(runCommand(configPath, "goal", "counts", "my-goal", "--check")).
				Should(gexec.Exit(0))
		})

		It("emits a JSON object with snake_case keys", func() {
			_, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n" +
						"# Success Criteria\n- [x] done\n" +
						"# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			session := runCommand(configPath, "goal", "counts", "my-goal", "--output", "json")
			Eventually(session).Should(gexec.Exit(0))

			var result map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &result)).To(Succeed())
			Expect(result).To(HaveKey("name"))
			Expect(result).To(HaveKey("file_path"))
			Expect(result).To(HaveKey("child_total"))
			Expect(result).To(HaveKey("sc_ticked"))
			Expect(result).To(HaveKey("dod_ticked"))
			Expect(result).To(HaveKey("mismatches"))
		})

		It("emits exactly one object when the goal lives in the second vault", func() {
			_, _, configPath, cleanup := createTwoTempVaults(
				nil,
				nil,
				nil,
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n" +
						"# Success Criteria\n- [x] done\n" +
						"# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"goal", "counts", "my-goal",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			out := string(session.Out.Contents())
			Expect(strings.Count(out, `"name"`)).To(Equal(1))
			var result map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &result)).To(Succeed())
			Expect(result).To(HaveKeyWithValue("name", "my-goal"))
		})
	})

	Describe("vault-cli config list --output json topics_dir", func() {
		It("config list --output json includes topics_dir for a vault that sets it", func() {
			_, configPath, cleanup := createTempVaultWithTopics("23 Topics")
			defer cleanup()

			cmd := exec.Command(binPath, "--config", configPath, "config", "list", "--output", "json")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			out := string(session.Out.Contents())
			Expect(out).To(ContainSubstring(`"name": "test"`))
			Expect(out).To(ContainSubstring(`"topics_dir": "23 Topics"`))
		})

		It("config list still lists a vault without topics_dir", func() {
			vaultPath, configPath, cleanup := createTempVault(map[string]string{})
			defer cleanup()

			jsonCmd := exec.Command(binPath, "--config", configPath, "config", "list", "--output", "json")
			jsonSession, err := gexec.Start(jsonCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(jsonSession).Should(gexec.Exit(0))
			jsonOut := string(jsonSession.Out.Contents())
			Expect(jsonOut).To(ContainSubstring(`"name": "test"`))
			Expect(jsonOut).NotTo(ContainSubstring("topics_dir"))

			plainCmd := exec.Command(binPath, "--config", configPath, "config", "list")
			plainSession, err := gexec.Start(plainCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(plainSession).Should(gexec.Exit(0))
			Expect(string(plainSession.Out.Contents())).To(ContainSubstring("test\t" + vaultPath))
		})
	})

	Describe("vault-cli rollup weekly", func() {
		rollupFixtureTasks := map[string]string{
			"Rollup Fixture A - 2026-09-08": `---
status: completed
page_type: task
metrics_completed_at: "2026-09-08T10:00:00+02:00"
metrics_interaction_count: 7
metrics_operator_prompt_count: 2
---
Fixture body.
`,
			"Rollup Fixture B - 2026-09-09": `---
status: completed
page_type: task
metrics_completed_at: "2026-09-09T10:00:00+02:00"
metrics_interaction_count: 0
---
Fixture body.
`,
			"Rollup Fixture C - 2026-09-10": `---
status: completed
page_type: task
metrics_completed_at: "2026-09-10T10:00:00+02:00"
---
Fixture body.
`,
		}

		It("rollup weekly prints the four figures with the rule and the grouping", func() {
			_, configPath, cleanup := createTempVault(rollupFixtureTasks)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath,
				"rollup", "weekly", "--week", "2026-W37",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			out := string(session.Out.Contents())
			Expect(out).To(MatchRegexp(`(?m)^Human interactions: `))
			Expect(out).To(MatchRegexp(`(?m)^Operator prompts: `))
			Expect(out).To(ContainSubstring("Operator prompts: 2"))
			Expect(out).To(MatchRegexp(`(?m)^Unattended deliveries: `))
			Expect(out).To(MatchRegexp(`(?m)^Per-family median: `))
			Expect(out).To(ContainSubstring(
				"A task is an unattended delivery when its status is completed and its metrics_interaction_count is exactly 0",
			))
			Expect(out).To(MatchRegexp(`(?m)^Grouping rule: `))
			Expect(out).To(MatchRegexp(`(?m)^  [^:]+: .+$`))

			// The absent-count task is excluded: only the recorded zero counts.
			Expect(out).To(ContainSubstring("Unattended deliveries: 1"))
		})

		It("rollup weekly reports no data for a week with no metrics", func() {
			_, configPath, cleanup := createTempVault(map[string]string{
				"Rollup Plain Task - 2026-05-12": `---
status: completed
page_type: task
---
Fixture body.
`,
			})
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath,
				"rollup", "weekly", "--week", "2026-W20",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			out := string(session.Out.Contents())
			Expect(out).To(ContainSubstring("no data"))
			Expect(out).To(ContainSubstring("Operator prompts: no data"))
			Expect(out).NotTo(MatchRegexp(`(?m)^Operator prompts: 0$`))
			Expect(out).NotTo(MatchRegexp(`(?m)^Human interactions: 0$`))
			Expect(out).NotTo(MatchRegexp(`(?m)^Human interactions: no recorded counts$`))
			Expect(out).NotTo(MatchRegexp(`(?m)^\s+[^:]+: 0$`))
		})

		It("rollup weekly prints the same bytes on two runs", func() {
			_, configPath, cleanup := createTempVault(rollupFixtureTasks)
			defer cleanup()

			run := func(args ...string) string {
				cmd := exec.Command(binPath, append([]string{"--config", configPath}, args...)...)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))
				return string(session.Out.Contents())
			}

			args := []string{"rollup", "weekly", "--week", "2026-W37"}
			Expect(run(args...)).To(Equal(run(args...)))

			jsonArgs := []string{"rollup", "weekly", "--week", "2026-W37", "--output", "json"}
			Expect(run(jsonArgs...)).To(Equal(run(jsonArgs...)))
		})

		It("rollup weekly --output json carries the same four figures as plain", func() {
			_, configPath, cleanup := createTempVault(rollupFixtureTasks)
			defer cleanup()

			run := func(args ...string) []byte {
				cmd := exec.Command(binPath, append([]string{"--config", configPath}, args...)...)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))
				return session.Out.Contents()
			}

			plain := string(run("rollup", "weekly", "--week", "2026-W37"))
			rawJSON := run("rollup", "weekly", "--week", "2026-W37", "--output", "json")

			var figures struct {
				HumanInteractions    string `json:"human_interactions"`
				OperatorPrompts      string `json:"operator_prompts"`
				UnattendedDeliveries string `json:"unattended_deliveries"`
				PerFamilyMedian      string `json:"per_family_median"`
			}
			Expect(json.Unmarshal(rawJSON, &figures)).To(Succeed())

			Expect(figures.HumanInteractions).NotTo(BeEmpty())
			Expect(figures.OperatorPrompts).NotTo(BeEmpty())
			Expect(figures.UnattendedDeliveries).NotTo(BeEmpty())
			Expect(figures.PerFamilyMedian).NotTo(BeEmpty())

			Expect(plain).To(ContainSubstring("Human interactions: " + figures.HumanInteractions))
			Expect(plain).To(ContainSubstring("Operator prompts: " + figures.OperatorPrompts))
			Expect(plain).To(ContainSubstring("Unattended deliveries: " + figures.UnattendedDeliveries))
			Expect(plain).To(ContainSubstring("Per-family median: " + figures.PerFamilyMedian))
		})

		It("rollup weekly without --vault reads only the default vault", func() {
			_, _, configPath, cleanup := createTwoTempVaults(
				map[string]string{
					"Alpha Rollup Task - 2026-09-08": `---
status: completed
page_type: task
metrics_completed_at: "2026-09-08T10:00:00+02:00"
metrics_interaction_count: 5
---
Alpha body.
`,
				},
				nil,
				map[string]string{
					"Beta Rollup Task - 2026-09-08": `---
status: completed
page_type: task
metrics_completed_at: "2026-09-08T10:00:00+02:00"
metrics_interaction_count: 999
---
Beta body.
`,
				},
				nil,
			)
			defer cleanup()

			run := func(args ...string) string {
				cmd := exec.Command(binPath, append([]string{"--config", configPath}, args...)...)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))
				return string(session.Out.Contents())
			}

			defaultOut := run("rollup", "weekly", "--week", "2026-W37")
			Expect(defaultOut).To(ContainSubstring("Human interactions: 5"))
			Expect(defaultOut).NotTo(ContainSubstring("Human interactions: 1004"))
			Expect(defaultOut).NotTo(ContainSubstring("999"))

			betaOut := run("rollup", "weekly", "--vault", "beta", "--week", "2026-W37")
			Expect(betaOut).To(ContainSubstring("Human interactions: 999"))
		})

		It("rollup weekly rejects a malformed --week", func() {
			_, configPath, cleanup := createTempVault(rollupFixtureTasks)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath,
				"rollup", "weekly", "--week", "2026-W5",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))

			Expect(string(session.Err.Contents())).To(ContainSubstring("YYYY-Wnn"))
			out := string(session.Out.Contents())
			Expect(out).NotTo(ContainSubstring("Human interactions:"))
			Expect(out).NotTo(ContainSubstring("Unattended deliveries:"))
			Expect(out).NotTo(ContainSubstring("Per-family median:"))

			// 2026 has 53 ISO weeks, so W53 is a valid token, not an out-of-range one.
			validCmd := exec.Command(
				binPath, "--config", configPath,
				"rollup", "weekly", "--week", "2026-W53",
			)
			validSession, err := gexec.Start(validCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(validSession).Should(gexec.Exit(0))
		})
	})

	Describe("frontmatter round-trip", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		It("preserves known fields through set operations", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"roundtrip-task": `---
status: todo
priority: 2
task_identifier: 10101010-1010-4101-a010-101010101010
---
# Roundtrip Task
Body content here.
`,
			})

			// Set status to in_progress
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "set",
				"roundtrip-task",
				"status", "in_progress",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			// Verify status changed and other fields preserved
			taskPath := filepath.Join(vaultPath, "Tasks", "roundtrip-task.md")
			content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
			Expect(string(content)).To(ContainSubstring("priority: 2"))
			Expect(
				string(content),
			).To(ContainSubstring("task_identifier: 10101010-1010-4101-a010-101010101010"))
			Expect(string(content)).To(ContainSubstring("Body content here."))
		})

		It("preserves unknown frontmatter fields through set operations", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"unknown-fields-task": `---
status: todo
priority: 1
custom_field: my-custom-value
another_field: 42
task_identifier: 20202020-2020-4202-a020-202020202020
---
# Task with unknown fields
`,
			})

			// Set a known field
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "set",
				"unknown-fields-task",
				"status", "in_progress",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			// Verify unknown fields are preserved
			taskPath := filepath.Join(
				vaultPath,
				"Tasks",
				"unknown-fields-task.md",
			)
			content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("custom_field: my-custom-value"))
			Expect(string(content)).To(ContainSubstring("another_field: 42"))
		})

		It("preserves markdown content through set operations", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"content-task": `---
status: todo
priority: 1
task_identifier: 30303030-3030-4303-a030-303030303030
---
# Content Task

This has **bold** and _italic_ text.

- bullet 1
- bullet 2

` + "```go\nfmt.Println(\"hello\")\n```\n",
			})

			// Set status
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "set",
				"content-task",
				"status", "in_progress",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			// Verify markdown content preserved
			taskPath := filepath.Join(vaultPath, "Tasks", "content-task.md")
			content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("**bold**"))
			Expect(string(content)).To(ContainSubstring("- bullet 1"))
			Expect(string(content)).To(ContainSubstring("fmt.Println"))
		})
	})

	Describe("task get/set", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		It("gets a known field value", func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"get-task": `---
status: todo
priority: 3
task_identifier: 40404040-4040-4404-a040-404040404040
---
# Get Task
`,
			})

			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "get",
				"get-task",
				"status",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			Expect(session.Out).To(gbytes.Say("next"))
		})

		It("sets a known field with valid value", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"set-task": `---
status: todo
priority: 1
task_identifier: 50505050-5050-4505-a050-505050505050
---
# Set Task
`,
			})

			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "set",
				"set-task",
				"priority", "5",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			taskPath := filepath.Join(vaultPath, "Tasks", "set-task.md")
			content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("priority: 5"))
		})
	})

	Describe("status normalization", func() {
		var configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		It("normalizes legacy status 'todo' to 'next' on list", func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"legacy-task": `---
status: todo
priority: 1
---
# Legacy Task
`,
			})

			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "list",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			// Task with status "todo" should appear (normalized to next)
			Expect(session.Out).To(gbytes.Say("legacy-task"))
		})
	})

	Describe("vault-cli list", func() {
		var configPath string
		var cleanup func()

		BeforeEach(func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"todo-task": `---
status: todo
priority: 2
---
# Todo Task
This is a todo task.
`,
				"done-task": `---
status: done
priority: 1
---
# Done Task
This is a done task.
`,
			})
		})

		AfterEach(func() {
			cleanup()
		})

		It("shows only non-completed tasks by default", func() {
			cmd := exec.Command(binPath, "--config", configPath, "--vault", "test", "task", "list")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			Expect(session.Out).To(gbytes.Say("todo-task"))
			Expect(session.Out).NotTo(gbytes.Say("done-task"))
		})

		It("shows all tasks with --all flag", func() {
			cmd := exec.Command(
				binPath,
				"--config",
				configPath,
				"--vault",
				"test",
				"task",
				"list",
				"--all",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			Expect(session.Out).To(gbytes.Say("todo-task"))
			Expect(session.Out).To(gbytes.Say("done-task"))
		})
	})

	Describe("vault-cli task list with an unreadable page", func() {
		var configPath string
		var cleanup func()

		BeforeEach(func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"healthy-task": `---
status: todo
priority: 2
---
# Healthy Task
`,
				"broken-task": duplicateKeyTaskContent(2992),
			})
		})

		AfterEach(func() {
			cleanup()
		})

		It("AC4 (059): task list survives a file with thousands of duplicate keys", func() {
			cmd := exec.Command(binPath, "--config", configPath, "--vault", "test", "task", "list")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			// A 2,992-duplicate-key file makes the YAML parser build N(N-1)/2 = 4.47M
			// error entries before the warning truncates them, so the process needs
			// well over Gomega's 1s default on a slow runner. The bound is on stderr,
			// not on speed.
			Eventually(session, "30s").Should(gexec.Exit(0))
			Expect(session.Out).To(gbytes.Say("healthy-task"))
			Expect(len(session.Err.Contents())).To(BeNumerically("<=", 1024))
		})
	})

	Describe("vault-cli lint", func() {
		var configPath string
		var cleanup func()

		Context("with clean vault", func() {
			BeforeEach(func() {
				_, configPath, cleanup = createTempVault(map[string]string{
					"valid-task": `---
status: todo
priority: 2
task_identifier: 60606060-6060-4606-a060-606060606060
---
# Valid Task
This task has valid frontmatter.
`,
				})
			})

			AfterEach(func() {
				cleanup()
			})

			It("exits 0 and reports no issues", func() {
				cmd := exec.Command(
					binPath,
					"--config",
					configPath,
					"--vault",
					"test",
					"task",
					"lint",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))
				Expect(session.Out).To(gbytes.Say("No lint issues found"))
			})
		})

		Context("with invalid status", func() {
			BeforeEach(func() {
				_, configPath, cleanup = createTempVault(map[string]string{
					"invalid-status-task": `---
status: garbage
priority: 2
task_identifier: 70707070-7070-4707-a070-707070707070
---
# Task with invalid status
`,
				})
			})

			AfterEach(func() {
				cleanup()
			})

			It("exits 1 and reports INVALID_STATUS", func() {
				cmd := exec.Command(
					binPath,
					"--config",
					configPath,
					"--vault",
					"test",
					"task",
					"lint",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(1))
				Expect(session.Out).To(gbytes.Say("INVALID_STATUS"))
			})
		})

		Context("with invalid priority", func() {
			BeforeEach(func() {
				_, configPath, cleanup = createTempVault(map[string]string{
					"high-priority-task": `---
status: todo
priority: high
---
# Task with string priority
`,
				})
			})

			AfterEach(func() {
				cleanup()
			})

			It("exits 1 and reports INVALID_PRIORITY", func() {
				cmd := exec.Command(
					binPath,
					"--config",
					configPath,
					"--vault",
					"test",
					"task",
					"lint",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(1))
				Expect(session.Out).To(gbytes.Say("INVALID_PRIORITY"))
			})
		})
	})

	Describe("vault-cli lint --fix", func() {
		var vaultPath, configPath string
		var cleanup func()

		Context("with legacy status: todo (silently accepted alias)", func() {
			BeforeEach(func() {
				vaultPath, configPath, cleanup = createTempVault(map[string]string{
					"legacy-todo-task": `---
status: todo
priority: 2
task_identifier: 80808080-8080-4808-a080-808080808080
---
# Task with legacy todo status
`,
				})
			})

			AfterEach(func() {
				cleanup()
			})

			It("exits 0, reports no issues, and leaves file unchanged", func() {
				cmd := exec.Command(
					binPath,
					"--config",
					configPath,
					"--vault",
					"test",
					"task",
					"lint",
					"--fix",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))
				Expect(session.Out).To(gbytes.Say("No lint issues found"))
				Expect(session.Out).NotTo(gbytes.Say("FIXED"))

				// Verify file was NOT rewritten — alias preserved on disk
				taskPath := filepath.Join(vaultPath, "Tasks", "legacy-todo-task.md")
				content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				Expect(string(content)).To(ContainSubstring("status: todo"))
				Expect(string(content)).NotTo(ContainSubstring("status: next"))
			})
		})

		Context("with priority: high", func() {
			BeforeEach(func() {
				vaultPath, configPath, cleanup = createTempVault(map[string]string{
					"high-priority-task": `---
status: todo
priority: high
task_identifier: 90909090-9090-4909-a090-909090909090
---
# Task with string priority
`,
				})
			})

			AfterEach(func() {
				cleanup()
			})

			It("exits 0 and updates file to priority: 1", func() {
				cmd := exec.Command(
					binPath,
					"--config",
					configPath,
					"--vault",
					"test",
					"task",
					"lint",
					"--fix",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				// Verify file was updated
				taskPath := filepath.Join(vaultPath, "Tasks", "high-priority-task.md")
				content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				Expect(string(content)).To(ContainSubstring("priority: 1"))
				Expect(string(content)).NotTo(ContainSubstring("priority: high"))
			})
		})
	})

	Describe("vault-cli blocked_by scalar detector", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		// scalarTaskFixture is the AC7 fixture: base keys only, so the only issue
		// any run can report is the scalar blocked_by under test.
		scalarTaskFixture := `---
status: in_progress
page_type: task
priority: 1
task_identifier: 22222222-2222-4222-8222-222222222222
blocked_by: Blocker A
---
# Alpha
`

		// listTaskFixture is byte-identical except that blocked_by is a YAML list.
		listTaskFixture := `---
status: in_progress
page_type: task
priority: 1
task_identifier: 22222222-2222-4222-8222-222222222222
blocked_by:
  - "Blocker A"
---
# Alpha
`

		runValidate := func(taskName string, extraArgs ...string) *gexec.Session {
			args := make([]string, 0, 7+len(extraArgs))
			args = append(
				args,
				"--config", configPath,
				"--vault", "test",
				"task", "validate", taskName,
			)
			args = append(args, extraArgs...)
			session, err := gexec.Start(
				exec.Command(binPath, args...),
				GinkgoWriter,
				GinkgoWriter,
			)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		runTaskLint := func(extraArgs ...string) *gexec.Session {
			args := make([]string, 0, 6+len(extraArgs))
			args = append(
				args,
				"--config", configPath,
				"--vault", "test",
				"task", "lint",
			)
			args = append(args, extraArgs...)
			session, err := gexec.Start(
				exec.Command(binPath, args...),
				GinkgoWriter,
				GinkgoWriter,
			)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		runGoalLint := func() *gexec.Session {
			session, err := gexec.Start(
				exec.Command(
					binPath,
					"--config", configPath,
					"--vault", "test",
					"goal", "lint",
				),
				GinkgoWriter,
				GinkgoWriter,
			)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		fileSHA256 := func(path string) string {
			content, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			sum := sha256.Sum256(content)
			return fmt.Sprintf("%x", sum)
		}

		It("AC7: task validate on a scalar blocked_by exits non-zero with exactly one issue line", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": scalarTaskFixture,
			})

			session := runValidate("Alpha")
			Eventually(session).Should(gexec.Exit(1))

			lines := strings.Split(strings.TrimSpace(string(session.Out.Contents())), "\n")
			Expect(lines).To(HaveLen(1))
			Expect(lines[0]).To(ContainSubstring("blocked_by"))
			Expect(lines[0]).To(ContainSubstring("YAML list"))

			// Negative evidence: the scalar still reads as unblocked, so neither
			// the raw list key nor the computed boolean is emitted.
			listCmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "list",
				"--output", "json",
			)
			listSession, err := gexec.Start(listCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(listSession).Should(gexec.Exit(0))
			var items []map[string]any
			Expect(json.Unmarshal(listSession.Out.Contents(), &items)).To(Succeed())
			Expect(items).To(HaveLen(1))
			Expect(items[0]).NotTo(HaveKey("blocked_by"))
			Expect(items[0]).NotTo(HaveKey("blocked"))
		})

		It("AC8a: task validate on a list-shaped blocked_by exits 0 with no blocked_by line", func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": listTaskFixture,
			})

			session := runValidate("Alpha")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("blocked_by"))
		})

		It("AC8b: task validate on the empty scalar blocked_by exits 0", func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": `---
status: in_progress
page_type: task
priority: 1
task_identifier: 22222222-2222-4222-8222-222222222222
blocked_by: ""
---
# Alpha
`,
			})

			session := runValidate("Alpha")
			Eventually(session).Should(gexec.Exit(0))
		})

		It("AC8c: task validate --output json exits 0 and lists the issue", func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": scalarTaskFixture,
			})

			session := runValidate("Alpha", "--output", "json")
			Eventually(session).Should(gexec.Exit(0))

			var result struct {
				Name   string `json:"name"`
				Vault  string `json:"vault"`
				Issues []struct {
					Type        string `json:"type"`
					IssueType   string `json:"issue_type"`
					Description string `json:"description"`
				} `json:"issues"`
			}
			Expect(json.Unmarshal(session.Out.Contents(), &result)).To(Succeed())
			Expect(result.Issues).To(HaveLen(1))
			Expect(result.Issues[0].IssueType).To(Equal("BLOCKED_BY_SCALAR"))
			Expect(result.Issues[0].Type).To(Equal("ERROR"))
			Expect(result.Issues[0].Description).To(ContainSubstring("blocked_by"))
		})

		It("AC9: task lint reports the scalar blocked_by, and --fix leaves the file byte-identical", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": scalarTaskFixture,
			})
			taskPath := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runTaskLint()
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Out.Contents())).To(ContainSubstring("blocked_by"))

			before := fileSHA256(taskPath)

			fixSession := runTaskLint("--fix")
			Eventually(fixSession).Should(gexec.Exit(1))

			Expect(fileSHA256(taskPath)).To(Equal(before))
		})

		It("AC10a: goal lint reports a scalar blocked_by", func() {
			_, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"Beta": `---
status: next
page_type: goal
priority: 1
blocked_by: Blocker C
---
# Beta
`,
				},
			)

			session := runGoalLint()
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Out.Contents())).To(ContainSubstring("blocked_by"))
		})

		It("AC10b: goal lint passes a list-shaped blocked_by", func() {
			_, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"Beta": `---
status: next
page_type: goal
priority: 1
blocked_by:
  - "Blocker C"
---
# Beta
`,
				},
			)

			session := runGoalLint()
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("blocked_by"))
		})
	})

	Describe("vault-cli goal lint — status/phase on goals", func() {
		var configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runGoalLint := func() *gexec.Session {
			session, err := gexec.Start(
				exec.Command(
					binPath,
					"--config", configPath,
					"--vault", "test",
					"goal", "lint",
				),
				GinkgoWriter,
				GinkgoWriter,
			)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		goalFixture := func(status, phase string) string {
			if phase == "" {
				return "---\nstatus: " + status + "\npage_type: goal\npriority: 1\n" +
					"created: \"2026-01-05\"\n---\n# Goal\n"
			}
			return "---\nstatus: " + status + "\nphase: " + phase +
				"\npage_type: goal\npriority: 1\ncreated: \"2026-01-05\"\n---\n# Goal\n"
		}

		countLinesContaining := func(output, substr string) int {
			count := 0
			for _, line := range strings.Split(output, "\n") {
				if strings.Contains(line, substr) {
					count++
				}
			}
			return count
		}

		It("AC8: accepts aborted + done", func() {
			_, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{"Goal": goalFixture("aborted", "done")},
			)

			session := runGoalLint()
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("STATUS_PHASE_MISMATCH"))
		})

		It("AC8: still reports aborted + execution", func() {
			_, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{"Goal": goalFixture("aborted", "execution")},
			)

			session := runGoalLint()
			Eventually(session).Should(gexec.Exit(1))
			Expect(countLinesContaining(
				string(session.Out.Contents()),
				"status is aborted but phase is execution",
			)).To(Equal(1))
		})

		It("AC9: accepts completed with no phase", func() {
			_, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{"Goal": goalFixture("completed", "")},
			)

			session := runGoalLint()
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("STATUS_PHASE_MISMATCH"))
		})

		It("AC9: still reports completed + execution", func() {
			_, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{"Goal": goalFixture("completed", "execution")},
			)

			session := runGoalLint()
			Eventually(session).Should(gexec.Exit(1))
			Expect(countLinesContaining(
				string(session.Out.Contents()),
				"status is completed but phase is execution",
			)).To(Equal(1))
		})

		It("AC10: still reports in_progress + done", func() {
			_, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{"Goal": goalFixture("in_progress", "done")},
			)

			session := runGoalLint()
			Eventually(session).Should(gexec.Exit(1))
			Expect(countLinesContaining(
				string(session.Out.Contents()),
				"phase is done but status is in_progress",
			)).To(Equal(1))
		})
	})

	Describe("vault-cli goal lint — completed goal missing created", func() {
		var configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runGoalLint := func() *gexec.Session {
			session, err := gexec.Start(
				exec.Command(
					binPath,
					"--config", configPath,
					"--vault", "test",
					"goal", "lint",
				),
				GinkgoWriter,
				GinkgoWriter,
			)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		It("AC11: reports a completed goal with no created key", func() {
			_, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"Gamma": `---
status: completed
page_type: goal
priority: 1
---
# Gamma
`,
				},
			)

			session := runGoalLint()
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Out.Contents())).To(ContainSubstring("COMPLETED_GOAL_MISSING_CREATED"))
		})

		It("AC11: accepts a completed goal carrying a created date", func() {
			_, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"Gamma": `---
status: completed
page_type: goal
priority: 1
created: "2026-01-05"
---
# Gamma
`,
				},
			)

			session := runGoalLint()
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("COMPLETED_GOAL_MISSING_CREATED"))
		})
	})

	Describe("vault-cli complete", func() {
		var vaultPath, configPath string
		var cleanup func()

		Context("when task exists", func() {
			BeforeEach(func() {
				vaultPath, configPath, cleanup = createTempVault(map[string]string{
					"my-task": `---
status: todo
priority: 2
aborted_reason: test reason
gate_successor: none
---
# My Task
This is my task.
`,
				})
			})

			AfterEach(func() {
				cleanup()
			})

			It("exits 0 and updates status to completed", func() {
				cmd := exec.Command(
					binPath,
					"--config",
					configPath,
					"--vault",
					"test",
					"task",
					"complete",
					"my-task",
					"--reason",
					"test reason",
					"--gate-successor",
					"none",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				// Verify file was updated
				taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
				content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				Expect(string(content)).To(ContainSubstring("status: completed"))
			})
		})

		Context("when task does not exist", func() {
			BeforeEach(func() {
				vaultPath, configPath, cleanup = createTempVault(map[string]string{})
			})

			AfterEach(func() {
				cleanup()
			})

			It("exits 1", func() {
				cmd := exec.Command(
					binPath,
					"--config",
					configPath,
					"--vault",
					"test",
					"task",
					"complete",
					"non-existent-task",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(1))
			})
		})
	})

	Describe("vault-cli task set status aborted gating", func() {
		var vaultPath, configPath string
		var cleanup func()

		BeforeEach(func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"my-task": "---\nstatus: in_progress\n---\n# My Task\n",
			})
		})

		AfterEach(func() {
			cleanup()
		})

		It("rejects aborted without reason and gate-successor", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "set", "my-task", "status", "aborted",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("aborted_reason"))

			taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
			content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).NotTo(ContainSubstring("status: aborted"))
		})

		It("accepts aborted with --reason and --gate-successor", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "set", "my-task", "status", "aborted",
				"--reason", "gate moved to X",
				"--gate-successor", "none",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
			content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: aborted"))
			Expect(string(content)).To(ContainSubstring("aborted_reason: gate moved to X"))
			Expect(string(content)).To(ContainSubstring("gate_successor: none"))
		})

		It("names the missing field and the succeeding command form in JSON error output", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "set", "my-task", "status", "aborted",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// JSON-mode mutation commands print the error body and return exit 0
			// by pre-existing design; only the body is asserted here.
			Eventually(session.Out).Should(gbytes.Say(`"error"`))
			var parsed map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
			Expect(parsed).To(HaveKeyWithValue("success", false))
			errStr, ok := parsed["error"].(string)
			Expect(ok).To(BeTrue())
			Expect(errStr).To(ContainSubstring("aborted_reason"))
			Expect(errStr).To(ContainSubstring("trigger / gate / threshold / recurring check"))
			Expect(errStr).To(ContainSubstring(`vault-cli task set "my-task" status aborted --reason`))
		})
	})

	Describe("vault-cli task complete gating", func() {
		var vaultPath, configPath string
		var cleanup func()

		Context("field-less task with no incomplete subtasks", func() {
			BeforeEach(func() {
				vaultPath, configPath, cleanup = createTempVault(map[string]string{
					"my-task": "---\nstatus: in_progress\n---\n# My Task\n",
				})
			})

			AfterEach(func() {
				cleanup()
			})

			It("completes without close-out fields", func() {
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
				Expect(string(content)).NotTo(ContainSubstring("aborted_reason:"))
				Expect(string(content)).NotTo(ContainSubstring("gate_successor:"))
			})

			It("completes via task set status completed without close-out fields", func() {
				cmd := exec.Command(
					binPath,
					"--config", configPath,
					"--vault", "test",
					"task", "set", "my-task", "status", "completed",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
				content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				Expect(string(content)).To(ContainSubstring("status: completed"))
				Expect(string(content)).NotTo(ContainSubstring("aborted_reason:"))
				Expect(string(content)).NotTo(ContainSubstring("gate_successor:"))
			})

			It("accepts complete with --reason and --gate-successor", func() {
				cmd := exec.Command(
					binPath,
					"--config", configPath,
					"--vault", "test",
					"task", "complete", "my-task",
					"--reason", "all done",
					"--gate-successor", "none",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
				content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				Expect(string(content)).To(ContainSubstring("status: completed"))
				Expect(string(content)).To(ContainSubstring("aborted_reason: all done"))
				Expect(string(content)).To(ContainSubstring("gate_successor: none"))
			})

			It("persists YAML-special characters in reason via the serializer", func() {
				cmd := exec.Command(
					binPath,
					"--config", configPath,
					"--vault", "test",
					"task", "complete", "my-task",
					"--reason", "multi\nline: quoted",
					"--gate-successor", "none",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				getCmd := exec.Command(
					binPath,
					"--config", configPath,
					"--vault", "test",
					"task", "get", "my-task", "aborted_reason",
					"--output", "json",
				)
				getSession, err := gexec.Start(getCmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(getSession).Should(gexec.Exit(0))

				var parsed map[string]any
				Expect(json.Unmarshal(getSession.Out.Contents(), &parsed)).To(Succeed())
				Expect(parsed).To(HaveKeyWithValue("value", "multi\nline: quoted"))
			})
		})

		Context("field-less task with an incomplete subtask", func() {
			BeforeEach(func() {
				vaultPath, configPath, cleanup = createTempVault(map[string]string{
					"my-task": "---\nstatus: in_progress\n---\n# My Task\n\n- [ ] not done\n",
				})
			})

			AfterEach(func() {
				cleanup()
			})

			It("refuses --force when stdin is not a terminal and leaves the task unchanged", func() {
				cmd := exec.Command(
					binPath,
					"--config", configPath,
					"--vault", "test",
					"task", "complete", "my-task", "--force",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(1))
				Expect(session.Err).To(gbytes.Say("stdin is not a terminal"))

				taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
				content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				Expect(string(content)).To(Equal("---\nstatus: in_progress\n---\n# My Task\n\n- [ ] not done\n"))
			})
		})
	})

	Describe("vault-cli task update close-out gating", func() {
		var vaultPath, configPath string
		var cleanup func()

		BeforeEach(func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"my-task": "---\nstatus: in_progress\n---\n# My Task\n\n- [x] item one\n- [x] item two\n",
			})
		})

		AfterEach(func() {
			cleanup()
		})

		It("completes via checkbox sync without close-out fields", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "update", "my-task",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
			content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
			Expect(string(content)).NotTo(ContainSubstring("aborted_reason:"))
			Expect(string(content)).NotTo(ContainSubstring("gate_successor:"))
		})

		It("accepts checkbox-sync completion once the fields are present", func() {
			for _, args := range [][]string{
				{"task", "set", "my-task", "aborted_reason", "all done"},
				{"task", "set", "my-task", "gate_successor", "none"},
			} {
				setArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				setCmd := exec.Command(binPath, setArgs...)
				setSession, err := gexec.Start(setCmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(setSession).Should(gexec.Exit(0))
			}

			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "update", "my-task",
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

	Describe("vault-cli goal close-out gating", func() {
		var vaultPath, configPath string
		var cleanup func()

		BeforeEach(func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n# My Goal\n" +
						"# Success Criteria\n- [x] done\n",
				},
			)
		})

		AfterEach(func() {
			cleanup()
		})

		It("rejects goal aborted without reason", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"goal", "set", "my-goal", "status", "aborted",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("aborted_reason"))

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).NotTo(ContainSubstring("status: aborted"))
		})

		It("accepts goal aborted with --reason and --gate-successor", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"goal", "set", "my-goal", "status", "aborted",
				"--reason", "no longer needed",
				"--gate-successor", "none",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: aborted"))
			Expect(string(content)).To(ContainSubstring("aborted_reason: no longer needed"))
			Expect(string(content)).To(ContainSubstring("gate_successor: none"))
		})

		It("accepts goal complete with --reason and --gate-successor", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"goal", "complete", "my-goal",
				"--reason", "achieved",
				"--gate-successor", "none",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
			Expect(string(content)).To(ContainSubstring("aborted_reason: achieved"))
			Expect(string(content)).To(ContainSubstring("gate_successor: none"))
		})

		It("accepts goal set status completed without close-out fields", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"goal", "set", "my-goal", "status", "completed",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
			Expect(string(content)).NotTo(ContainSubstring("aborted_reason:"))
			Expect(string(content)).NotTo(ContainSubstring("gate_successor:"))
		})

		It("accepts goal complete without close-out fields", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"goal", "complete", "my-goal",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
			Expect(string(content)).NotTo(ContainSubstring("aborted_reason:"))
			Expect(string(content)).NotTo(ContainSubstring("gate_successor:"))
		})
	})

	Describe("vault-cli goal terminal phase", func() {
		var vaultPath, configPath string
		var cleanup func()

		BeforeEach(func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\nphase: execution\n---\n# My Goal\n" +
						"# Success Criteria\n- [x] done\n",
				},
			)
		})

		AfterEach(func() {
			cleanup()
		})

		runCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		readGoal := func() string {
			content, err := os.ReadFile(filepath.Join(vaultPath, "Goals", "my-goal.md")) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			return string(content)
		}

		It("goal complete lands status completed and phase done", func() {
			Eventually(runCommand("goal", "complete", "my-goal")).Should(gexec.Exit(0))

			content := readGoal()
			Expect(content).To(ContainSubstring("status: completed"))
			Expect(content).To(ContainSubstring("phase: done"))

			phaseSession := runCommand("goal", "get", "my-goal", "phase")
			Eventually(phaseSession).Should(gexec.Exit(0))
			Expect(strings.TrimSpace(string(phaseSession.Out.Contents()))).To(Equal("done"))
		})

		It("goal complete with close-out fields lands all four values", func() {
			Eventually(runCommand(
				"goal", "complete", "my-goal",
				"--reason", "achieved",
				"--gate-successor", "none",
			)).Should(gexec.Exit(0))

			content := readGoal()
			Expect(content).To(ContainSubstring("status: completed"))
			Expect(content).To(ContainSubstring("phase: done"))
			Expect(content).To(ContainSubstring("aborted_reason: achieved"))
			Expect(content).To(ContainSubstring("gate_successor: none"))
		})

		It("goal set status aborted lands phase done", func() {
			Eventually(runCommand(
				"goal", "set", "my-goal", "status", "aborted",
				"--reason", "probe",
				"--gate-successor", "none",
			)).Should(gexec.Exit(0))

			content := readGoal()
			Expect(content).To(ContainSubstring("status: aborted"))
			Expect(content).To(ContainSubstring("phase: done"))

			phaseSession := runCommand("goal", "get", "my-goal", "phase")
			Eventually(phaseSession).Should(gexec.Exit(0))
			Expect(strings.TrimSpace(string(phaseSession.Out.Contents()))).To(Equal("done"))
		})

		It("goal set status completed lands phase done", func() {
			Eventually(runCommand("goal", "set", "my-goal", "status", "completed")).
				Should(gexec.Exit(0))

			content := readGoal()
			Expect(content).To(ContainSubstring("status: completed"))
			Expect(content).To(ContainSubstring("phase: done"))

			phaseSession := runCommand("goal", "get", "my-goal", "phase")
			Eventually(phaseSession).Should(gexec.Exit(0))
			Expect(strings.TrimSpace(string(phaseSession.Out.Contents()))).To(Equal("done"))
		})

		It("non-terminal status leaves the phase untouched", func() {
			Eventually(runCommand("goal", "set", "my-goal", "status", "in_progress")).
				Should(gexec.Exit(0))
			Expect(readGoal()).To(ContainSubstring("phase: execution"))
		})

		It("goal defer leaves the phase untouched", func() {
			Eventually(runCommand("goal", "defer", "my-goal", "+7d")).Should(gexec.Exit(0))
			Expect(readGoal()).To(ContainSubstring("phase: execution"))
		})

		It("goal approve refusal leaves the phase untouched", func() {
			Eventually(runCommand("goal", "approve", "my-goal")).ShouldNot(gexec.Exit(0))
			Expect(readGoal()).To(ContainSubstring("phase: execution"))
		})
	})

	Describe("vault-cli goal and topic closure gate", func() {
		It("goal complete refuses an open Success Criteria box and leaves status in_progress", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n# Success Criteria\n" +
						"- [ ] an open criterion\n# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			readFile := func() string {
				content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				return string(content)
			}
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("goal", "complete", "my-goal")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Out.Contents())).To(ContainSubstring("an open criterion"))
			Expect(readFile()).To(ContainSubstring("status: in_progress"))
		})

		It("goal complete closes a fully ticked goal with terminal linked tasks", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{
					"linked-task": "---\nstatus: completed\ngoals:\n    - '[[my-goal]]'\n---\n# Linked\n",
				},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n# Success Criteria\n" +
						"- [x] done\n# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			Eventually(runCommand("goal", "complete", "my-goal")).Should(gexec.Exit(0))
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})

		It("goal complete closes a goal with an open task linked as a wikilink", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{
					"linked-task": "---\nstatus: todo\ngoals:\n    - '[[my-goal]]'\n---\n# Linked\n",
				},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n# Success Criteria\n" +
						"- [x] done\n# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			taskPath := filepath.Join(vaultPath, "Tasks", "linked-task.md")
			readFile := func() string {
				content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				return string(content)
			}
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			taskBefore := readFile()
			Eventually(runCommand("goal", "complete", "my-goal")).Should(gexec.Exit(0))
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
			Expect(readFile()).To(Equal(taskBefore))
		})

		It("goal complete closes a goal with an open task linked as a bare name", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{
					"linked-task": "---\nstatus: todo\ngoals:\n    - my-goal\n---\n# Linked\n",
				},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n# Success Criteria\n" +
						"- [x] done\n# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			taskPath := filepath.Join(vaultPath, "Tasks", "linked-task.md")
			readFile := func() string {
				content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				return string(content)
			}
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			taskBefore := readFile()
			Eventually(runCommand("goal", "complete", "my-goal")).Should(gexec.Exit(0))
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
			Expect(readFile()).To(Equal(taskBefore))
		})

		It("goal complete closes a pre-cutoff goal with no Definition of Done", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\ncreated: \"2026-01-05\"\n---\n" +
						"# Success Criteria\n- [x] done\n",
				},
			)
			defer cleanup()

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			Eventually(runCommand("goal", "complete", "my-goal")).Should(gexec.Exit(0))
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})

		It("goal complete refuses a goal whose Definition of Done section holds no box", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n# Success Criteria\n" +
						"- [x] done\n# Definition of Done\n",
				},
			)
			defer cleanup()

			_ = vaultPath
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("goal", "complete", "my-goal")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Out.Contents())).To(ContainSubstring("# Definition of Done"))
		})

		It("goal complete refuses a post-cutoff goal with no Definition of Done", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\ncreated: \"2026-07-01\"\n---\n" +
						"# Success Criteria\n- [x] done\n",
				},
			)
			defer cleanup()

			_ = vaultPath
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("goal", "complete", "my-goal")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Out.Contents())).To(ContainSubstring("# Definition of Done"))
		})

		It("topic complete refuses an open Completion Gate box", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"my-topic": "---\nstatus: in_progress\n---\n# Success Criteria\n" +
						"- [x] done\n# Completion Gate\n- [ ] an open gate\n",
				},
				nil,
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "my-topic.md")
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("topic", "complete", "my-topic")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Out.Contents())).To(ContainSubstring("an open gate"))
			content, err := os.ReadFile(topicPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
		})

		It("topic complete closes a topic with an in_progress member goal", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"my-topic": "---\nstatus: in_progress\n---\n# Topic\n## Goals\n" +
						"- [[Member Goal]]\n# Success Criteria\n- [x] done\n" +
						"# Completion Gate\n- [x] gated\n",
				},
				map[string]string{
					"Member Goal": "---\nstatus: in_progress\n---\n# Member Goal\n",
				},
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "my-topic.md")
			memberPath := filepath.Join(vaultPath, "Goals", "Member Goal.md")
			readFile := func(path string) string {
				content, err := os.ReadFile(path) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				return string(content)
			}
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			memberBefore := readFile(memberPath)
			Eventually(runCommand("topic", "complete", "my-topic")).Should(gexec.Exit(0))
			Expect(readFile(topicPath)).To(ContainSubstring("status: completed"))
			Expect(readFile(memberPath)).To(Equal(memberBefore))
		})

		It("topic complete closes a topic whose member sits under a ### sub-heading inside ## Goals", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"my-topic": "---\nstatus: in_progress\n---\n# Topic\n## Goals\n" +
						"### Lever A\n- [[Member Goal]]\n# Success Criteria\n- [x] done\n" +
						"# Completion Gate\n- [x] gated\n",
				},
				map[string]string{
					"Member Goal": "---\nstatus: in_progress\n---\n# Member Goal\n",
				},
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "my-topic.md")
			memberPath := filepath.Join(vaultPath, "Goals", "Member Goal.md")
			readFile := func(path string) string {
				content, err := os.ReadFile(path) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				return string(content)
			}
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			memberBefore := readFile(memberPath)
			Eventually(runCommand("topic", "complete", "my-topic")).Should(gexec.Exit(0))
			Expect(readFile(topicPath)).To(ContainSubstring("status: completed"))
			Expect(readFile(memberPath)).To(Equal(memberBefore))
		})

		It("topic complete closes a topic whose member sits under ## inside # Goals", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"my-topic": "---\nstatus: in_progress\n---\n# Topic\n# Goals\n## Sub\n" +
						"- [[Member Goal]]\n# Success Criteria\n- [x] done\n" +
						"# Completion Gate\n- [x] gated\n",
				},
				map[string]string{
					"Member Goal": "---\nstatus: in_progress\n---\n# Member Goal\n",
				},
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "my-topic.md")
			memberPath := filepath.Join(vaultPath, "Goals", "Member Goal.md")
			readFile := func(path string) string {
				content, err := os.ReadFile(path) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				return string(content)
			}
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			memberBefore := readFile(memberPath)
			Eventually(runCommand("topic", "complete", "my-topic")).Should(gexec.Exit(0))
			Expect(readFile(topicPath)).To(ContainSubstring("status: completed"))
			Expect(readFile(memberPath)).To(Equal(memberBefore))
		})

		It("topic complete closes a fully ticked topic with terminal member goals", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"my-topic": "---\nstatus: in_progress\n---\n# Topic\n## Goals\n" +
						"- [[Member Goal]]\n# Success Criteria\n- [x] done\n" +
						"# Completion Gate\n- [x] gated\n",
				},
				map[string]string{
					"Member Goal": "---\nstatus: completed\n---\n# Member Goal\n",
				},
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "my-topic.md")
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			Eventually(runCommand("topic", "complete", "my-topic")).Should(gexec.Exit(0))
			content, err := os.ReadFile(topicPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})

		It("goal complete prints one line per open item and reports them in open_items", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n# Success Criteria\n" +
						"- [ ] first open item\n- [ ] second open item\n" +
						"# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			_ = vaultPath
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			plain := runCommand("goal", "complete", "my-goal")
			Eventually(plain).Should(gexec.Exit(1))
			lines := strings.Split(strings.TrimSpace(string(plain.Out.Contents())), "\n")
			Expect(lines).To(HaveLen(2))

			jsonSession := runCommand("goal", "complete", "my-goal", "--output", "json")
			Eventually(jsonSession).Should(gexec.Exit(1))
			var payload map[string]any
			Expect(json.Unmarshal(jsonSession.Out.Contents(), &payload)).To(Succeed())
			openItems, ok := payload["open_items"].([]any)
			Expect(ok).To(BeTrue())
			Expect(openItems).To(HaveLen(2))
		})

		It("goal complete is a no-op on an already-completed goal", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: completed\n---\n# My Goal\n",
				},
			)
			defer cleanup()

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			sha256OfFile := func() string {
				data, err := os.ReadFile(goalPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				return fmt.Sprintf("%x", sha256.Sum256(data))
			}
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			before := sha256OfFile()
			Eventually(runCommand("goal", "complete", "my-goal")).Should(gexec.Exit(0))
			Expect(sha256OfFile()).To(Equal(before))
		})

		It("goal complete is a no-op on an aborted goal", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"my-goal": "---\nstatus: aborted\n---\n# My Goal\n",
				},
			)
			defer cleanup()

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			sha256OfFile := func() string {
				data, err := os.ReadFile(goalPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				return fmt.Sprintf("%x", sha256.Sum256(data))
			}
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			before := sha256OfFile()
			Eventually(runCommand("goal", "complete", "my-goal")).Should(gexec.Exit(0))
			Expect(sha256OfFile()).To(Equal(before))
		})

		It("topic complete is a no-op on an aborted topic", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"my-topic": "---\nstatus: aborted\n---\n# My Topic\n",
				},
				nil,
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "my-topic.md")
			sha256OfFile := func() string {
				data, err := os.ReadFile(topicPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				return fmt.Sprintf("%x", sha256.Sum256(data))
			}
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			before := sha256OfFile()
			Eventually(runCommand("topic", "complete", "my-topic")).Should(gexec.Exit(0))
			Expect(sha256OfFile()).To(Equal(before))
		})
	})

	Describe("vault-cli goal to topic cascade membership", func() {
		const (
			memberGoalNoTopics = "---\nstatus: in_progress\n---\n# Success Criteria\n" +
				"- [x] done\n# Definition of Done\n- [x] done\n"
			topicListingGoal = "---\nstatus: in_progress\n---\n## Goals\n- [[my-goal]]\n" +
				"# Success Criteria\n- [x] done\n# Completion Gate\n- [x] done\n"
			controlTopic = "---\nstatus: in_progress\n---\n# Control\n" +
				"This prose names [[my-goal]] outside the Goals section.\n" +
				"## Goals\n# Success Criteria\n- [x] done\n# Completion Gate\n- [x] done\n"
		)

		runCommand := func(configPath string, args ...string) *gexec.Session {
			fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
			session, err := gexec.Start(
				exec.Command(binPath, fullArgs...),
				GinkgoWriter,
				GinkgoWriter,
			)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		It("goal complete closes a topic that names the goal only in its Goals section", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{"my-topic": topicListingGoal},
				map[string]string{"my-goal": memberGoalNoTopics},
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "my-topic.md")

			session := runCommand(configPath, "goal", "complete", "my-goal")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring("parent my-topic: completed"))
			content, err := os.ReadFile(topicPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})

		It("goal complete closes a topic that lists the goal as a path-qualified wikilink", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"my-topic": "---\nstatus: in_progress\n---\n## Goals\n- [[24 Goals/my-goal]]\n" +
						"# Success Criteria\n- [x] done\n# Completion Gate\n- [x] done\n",
				},
				map[string]string{"my-goal": memberGoalNoTopics},
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "my-topic.md")

			session := runCommand(configPath, "goal", "complete", "my-goal")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring("parent my-topic: completed"))
			content, err := os.ReadFile(topicPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})

		It("goal complete leaves a topic that names the goal outside Goals untouched", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"my-topic":   topicListingGoal,
					"zz-control": controlTopic,
				},
				map[string]string{"my-goal": memberGoalNoTopics},
			)
			defer cleanup()

			controlPath := filepath.Join(vaultPath, "Topics", "zz-control.md")

			session := runCommand(configPath, "goal", "complete", "my-goal")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("parent zz-control"))
			content, err := os.ReadFile(controlPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
		})

		It("goal complete with no member topic prints no parent line", func() {
			_, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{"zz-control": controlTopic},
				map[string]string{"my-goal": memberGoalNoTopics},
			)
			defer cleanup()

			session := runCommand(configPath, "goal", "complete", "my-goal")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).NotTo(MatchRegexp(`(?m)^parent `))
		})
	})

	Describe("vault-cli parent closure cascade", func() {
		const (
			linkedTask   = "---\nstatus: todo\ngoals:\n    - '[[my-goal]]'\n---\n# Linked\n"
			completeGoal = "---\nstatus: in_progress\n---\n# Success Criteria\n" +
				"- [x] done\n# Definition of Done\n- [x] done\n"
			goalWithTopic = "---\nstatus: in_progress\ntopics:\n    - '[[my-topic]]'\n---\n" +
				"# Success Criteria\n- [x] done\n# Definition of Done\n- [x] done\n"
			completeTopic = "---\nstatus: in_progress\n---\n# My Topic\n## Goals\n" +
				"- [[my-goal]]\n# Success Criteria\n- [x] done\n# Completion Gate\n- [x] done\n"
		)

		It("task complete cascades a fully checked parent goal", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{"my-task": linkedTask},
				map[string]string{"my-goal": completeGoal},
			)
			defer cleanup()

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("task", "complete", "my-task")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring("parent my-goal: completed"))
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})

		It("goal complete cascades a fully checked parent topic", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{"my-topic": completeTopic},
				map[string]string{"my-goal": goalWithTopic},
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "my-topic.md")
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("goal", "complete", "my-goal")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring("parent my-topic: completed"))
			content, err := os.ReadFile(topicPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})

		It("task complete reports a refused goal and still exits 0", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{"my-task": linkedTask},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\n---\n# Success Criteria\n" +
						"- [ ] an open criterion\n# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("task", "complete", "my-task")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring(
				"parent my-goal: refused — open: an open criterion",
			))
			taskContent, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(taskContent)).To(ContainSubstring("status: completed"))
			goalContent, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(goalContent)).To(ContainSubstring("status: in_progress"))
		})

		It("goal complete reports a refused topic and still exits 0", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"my-topic": "---\nstatus: in_progress\n---\n# My Topic\n## Goals\n" +
						"- [[my-goal]]\n# Success Criteria\n- [x] done\n" +
						"# Completion Gate\n- [ ] an open gate item\n",
				},
				map[string]string{"my-goal": goalWithTopic},
			)
			defer cleanup()

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			topicPath := filepath.Join(vaultPath, "Topics", "my-topic.md")
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("goal", "complete", "my-goal")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring(
				"parent my-topic: refused — open: an open gate item",
			))
			goalContent, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(goalContent)).To(ContainSubstring("status: completed"))
			topicContent, err := os.ReadFile(topicPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(topicContent)).To(ContainSubstring("status: in_progress"))
		})

		It("task complete attempts two goals in document order", func() {
			_, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{
					"my-task": "---\nstatus: todo\ngoals:\n    - '[[goal-one]]'\n" +
						"    - '[[goal-two]]'\n---\n# Linked\n",
				},
				map[string]string{
					"goal-one": completeGoal,
					"goal-two": "---\nstatus: in_progress\n---\n# Success Criteria\n" +
						"- [ ] an open criterion\n# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("task", "complete", "my-task")
			Eventually(session).Should(gexec.Exit(0))
			out := string(session.Out.Contents())
			Expect(regexp.MustCompile(`(?m)^parent `).FindAllString(out, -1)).To(HaveLen(2))
			Expect(strings.Index(out, "parent goal-one: completed")).
				To(BeNumerically("<", strings.Index(out, "parent goal-two: refused")))
		})

		It("task complete cascades the topics of an already-completed goal", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{"my-topic": completeTopic},
				map[string]string{
					"my-goal": "---\nstatus: completed\ntopics:\n    - '[[my-topic]]'\n---\n" +
						"# Success Criteria\n- [x] done\n# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
			Expect(os.WriteFile(taskPath, []byte(linkedTask), 0600)).To(Succeed())

			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			plain := runCommand("task", "complete", "my-task")
			Eventually(plain).Should(gexec.Exit(0))
			Expect(string(plain.Out.Contents())).To(ContainSubstring("parent my-goal: completed"))
			Expect(string(plain.Out.Contents())).To(ContainSubstring("parent my-topic: completed"))

			jsonSession := runCommand("task", "complete", "my-task", "--output", "json")
			Eventually(jsonSession).Should(gexec.Exit(0))
			var payload map[string]any
			Expect(json.Unmarshal(jsonSession.Out.Contents(), &payload)).To(Succeed())
			parents, ok := payload["parents"].([]any)
			Expect(ok).To(BeTrue())
			Expect(parents).To(HaveLen(2))
			entries := map[string]map[string]any{}
			for _, raw := range parents {
				entry, isMap := raw.(map[string]any)
				Expect(isMap).To(BeTrue())
				name, isString := entry["name"].(string)
				Expect(isString).To(BeTrue())
				entries[name] = entry
			}
			Expect(entries).To(HaveKey("my-goal"))
			Expect(entries["my-goal"]["result"]).To(Equal("completed"))
			Expect(entries["my-goal"]).NotTo(HaveKey("open_items"))
			Expect(entries).To(HaveKey("my-topic"))
			Expect(entries["my-topic"]["result"]).To(Equal("completed"))

			topicContent, err := os.ReadFile(filepath.Join(vaultPath, "Topics", "my-topic.md")) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(topicContent)).To(ContainSubstring("status: completed"))
		})

		It("task complete with no goals prints no parent line and omits parents in JSON", func() {
			_, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{"my-task": "---\nstatus: todo\n---\n# Plain\n"},
				nil,
			)
			defer cleanup()

			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			plain := runCommand("task", "complete", "my-task")
			Eventually(plain).Should(gexec.Exit(0))
			Expect(string(plain.Out.Contents())).NotTo(MatchRegexp(`(?m)^parent `))

			jsonSession := runCommand("task", "complete", "my-task", "--output", "json")
			Eventually(jsonSession).Should(gexec.Exit(0))
			var payload map[string]any
			Expect(json.Unmarshal(jsonSession.Out.Contents(), &payload)).To(Succeed())
			Expect(payload).NotTo(HaveKey("parents"))
		})

		It("goal complete with no topics prints no parent line and omits parents in JSON", func() {
			_, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{"my-goal": completeGoal},
			)
			defer cleanup()

			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			plain := runCommand("goal", "complete", "my-goal")
			Eventually(plain).Should(gexec.Exit(0))
			Expect(string(plain.Out.Contents())).NotTo(MatchRegexp(`(?m)^parent `))

			jsonSession := runCommand("goal", "complete", "my-goal", "--output", "json")
			Eventually(jsonSession).Should(gexec.Exit(0))
			var payload map[string]any
			Expect(json.Unmarshal(jsonSession.Out.Contents(), &payload)).To(Succeed())
			Expect(payload).NotTo(HaveKey("parents"))
		})

		It("task complete closes task, goal and topic in one run", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{"my-topic": completeTopic},
				map[string]string{"my-goal": goalWithTopic},
			)
			defer cleanup()

			taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
			Expect(os.WriteFile(taskPath, []byte(linkedTask), 0600)).To(Succeed())

			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			Eventually(runCommand("task", "complete", "my-task")).Should(gexec.Exit(0))

			for _, path := range []string{
				taskPath,
				filepath.Join(vaultPath, "Goals", "my-goal.md"),
				filepath.Join(vaultPath, "Topics", "my-topic.md"),
			} {
				content, err := os.ReadFile(path) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				Expect(string(content)).To(ContainSubstring("status: completed"))
			}
		})

		It("task complete reports the parents array shape in JSON", func() {
			_, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{
					"my-task": "---\nstatus: todo\ngoals:\n    - '[[goal-one]]'\n" +
						"    - '[[goal-two]]'\n---\n# Linked\n",
				},
				map[string]string{
					"goal-one": completeGoal,
					"goal-two": "---\nstatus: in_progress\n---\n# Success Criteria\n" +
						"- [ ] an open criterion\n# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			jsonSession := runCommand("task", "complete", "my-task", "--output", "json")
			Eventually(jsonSession).Should(gexec.Exit(0))
			var payload map[string]any
			Expect(json.Unmarshal(jsonSession.Out.Contents(), &payload)).To(Succeed())
			parents, ok := payload["parents"].([]any)
			Expect(ok).To(BeTrue())
			Expect(parents).To(HaveLen(2))

			entries := map[string]map[string]any{}
			for _, raw := range parents {
				entry, isMap := raw.(map[string]any)
				Expect(isMap).To(BeTrue())
				name, isString := entry["name"].(string)
				Expect(isString).To(BeTrue())
				entries[name] = entry
			}
			Expect(entries["goal-one"]["result"]).To(Equal("completed"))
			Expect(entries["goal-one"]).NotTo(HaveKey("open_items"))
			Expect(entries["goal-two"]["result"]).To(Equal("refused"))
			openItems, isSlice := entries["goal-two"]["open_items"].([]any)
			Expect(isSlice).To(BeTrue())
			Expect(openItems).NotTo(BeEmpty())
			Expect(openItems[0]).To(Equal("an open criterion"))
		})

		It("goal complete reports the parents array shape in JSON", func() {
			_, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"topic-ok": completeTopic,
					"topic-open": "---\nstatus: in_progress\n---\n# My Topic\n## Goals\n" +
						"- [[my-goal]]\n# Success Criteria\n- [x] done\n" +
						"# Completion Gate\n- [ ] an open gate item\n",
				},
				map[string]string{
					"my-goal": "---\nstatus: in_progress\ntopics:\n    - '[[topic-ok]]'\n" +
						"    - '[[topic-open]]'\n---\n# Success Criteria\n- [x] done\n" +
						"# Definition of Done\n- [x] done\n",
				},
			)
			defer cleanup()

			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			jsonSession := runCommand("goal", "complete", "my-goal", "--output", "json")
			Eventually(jsonSession).Should(gexec.Exit(0))
			var payload map[string]any
			Expect(json.Unmarshal(jsonSession.Out.Contents(), &payload)).To(Succeed())
			parents, ok := payload["parents"].([]any)
			Expect(ok).To(BeTrue())
			Expect(parents).To(HaveLen(2))

			entries := map[string]map[string]any{}
			for _, raw := range parents {
				entry, isMap := raw.(map[string]any)
				Expect(isMap).To(BeTrue())
				name, isString := entry["name"].(string)
				Expect(isString).To(BeTrue())
				entries[name] = entry
			}
			Expect(entries["topic-ok"]["result"]).To(Equal("completed"))
			Expect(entries["topic-ok"]).NotTo(HaveKey("open_items"))
			Expect(entries["topic-open"]["result"]).To(Equal("refused"))
			openItems, isSlice := entries["topic-open"]["open_items"].([]any)
			Expect(isSlice).To(BeTrue())
			Expect(openItems).NotTo(BeEmpty())
			Expect(openItems[0]).To(Equal("an open gate item"))
		})

		It("task complete resolves a labelled wikilink goal", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{
					"my-task": "---\nstatus: todo\ngoals:\n    - '[[my-goal|label]]'\n---\n# Linked\n",
				},
				map[string]string{"my-goal": completeGoal},
			)
			defer cleanup()

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("task", "complete", "my-task")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring("parent my-goal: completed"))
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})

		It("task complete resolves a heading wikilink goal", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{
					"my-task": "---\nstatus: todo\ngoals:\n    - '[[my-goal#Heading]]'\n---\n# Linked\n",
				},
				map[string]string{"my-goal": completeGoal},
			)
			defer cleanup()

			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("task", "complete", "my-task")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring("parent my-goal: completed"))
			content, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: completed"))
		})

		It("task complete on a recurring task does not cascade", func() {
			vaultPath, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{
					"my-task": "---\nstatus: todo\nrecurring: 1d\ngoals:\n" +
						"    - '[[my-goal]]'\n---\n# Recurring\n",
				},
				map[string]string{"my-goal": completeGoal},
			)
			defer cleanup()

			taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
			goalPath := filepath.Join(vaultPath, "Goals", "my-goal.md")
			runCommand := func(args ...string) *gexec.Session {
				fullArgs := append([]string{"--config", configPath, "--vault", "test"}, args...)
				session, err := gexec.Start(
					exec.Command(binPath, fullArgs...),
					GinkgoWriter,
					GinkgoWriter,
				)
				Expect(err).NotTo(HaveOccurred())
				return session
			}

			session := runCommand("task", "complete", "my-task")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).NotTo(MatchRegexp(`(?m)^parent `))
			taskContent, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(taskContent)).NotTo(ContainSubstring("status: completed"))
			goalContent, err := os.ReadFile(goalPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(goalContent)).To(ContainSubstring("status: in_progress"))
		})
	})

	Describe("vault-cli non-close-out transitions unaffected", func() {
		var vaultPath, configPath string
		var cleanup func()

		BeforeEach(func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"my-task": "---\nstatus: todo\n---\n# My Task\n",
			})
		})

		AfterEach(func() {
			cleanup()
		})

		It("task set status in_progress works without flags", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "set", "my-task", "status", "in_progress",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
			content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
			Expect(string(content)).NotTo(ContainSubstring("aborted_reason:"))
		})

		It("task set status hold works without flags", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "set", "my-task", "status", "hold",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
			content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: hold"))
		})
	})

	Describe("vault-cli task show with YAML date literal", func() {
		var vaultPath, configPath string
		var cleanup func()

		BeforeEach(func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"aqua": `---
status: todo
priority: 2
defer_date: 2026-04-13
---
# Aqua
`,
			})
		})

		AfterEach(func() {
			cleanup()
		})

		It("outputs defer_date in JSON when YAML has a native date literal", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "show", "aqua",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			Expect(session.Out).To(gbytes.Say(`"defer_date":\s*"2026-04-13"`))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("00:00:00 +0000 UTC"))
		})

		// vaultPath is assigned in BeforeEach to avoid unused variable lint error
		_ = &vaultPath
	})

	Describe("vault-cli task JSON schema", func() {
		var configPath string
		var cleanup func()

		BeforeEach(func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"schema-task": `---
status: in_progress
priority: 2
assignee: bborbe
recurring: weekly
phase: todo
defer_date: 2026-04-13
planned_date: "2026-04-15"
due_date: 2026-04-20T10:30:00Z
completed_date: "2026-03-09T12:30:00Z"
last_completed: 2026-03-08
task_identifier: 043d9cac-d56b-4a36-921e-b0e35819fb66
goals:
  - "[[Example Goal]]"
tags:
  - alpha
---
body
`,
			})
		})

		AfterEach(func() {
			cleanup()
		})

		It("includes all date fields with correct values in task show --output json", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "show", "schema-task",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			var parsed map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
			Expect(parsed).To(HaveKeyWithValue("defer_date", "2026-04-13"))
			Expect(parsed).To(HaveKeyWithValue("planned_date", "2026-04-15"))
			Expect(parsed).To(HaveKeyWithValue("due_date", "2026-04-20T10:30:00Z"))
			Expect(parsed).To(HaveKeyWithValue("completed_date", "2026-03-09T12:30:00Z"))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("00:00:00 +0000 UTC"))
		})

		It("includes all date fields with correct values in task list --output json", func() {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "list",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			Expect(items).To(HaveLen(1))
			item := items[0]
			Expect(item).To(HaveKeyWithValue("defer_date", "2026-04-13"))
			Expect(item).To(HaveKeyWithValue("planned_date", "2026-04-15"))
			Expect(item).To(HaveKeyWithValue("due_date", "2026-04-20T10:30:00Z"))
			Expect(item).To(HaveKeyWithValue("completed_date", "2026-03-09T12:30:00Z"))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("00:00:00 +0000 UTC"))
		})
	})

	Describe("task work-on approval gate", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		sha256OfFile := func(path string) string {
			data, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			sum := sha256.Sum256(data)
			return fmt.Sprintf("%x", sum)
		}

		readFile := func(path string) string {
			content, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			return string(content)
		}

		It("refuses a todo row, names the approve command, and writes nothing", func() {
			vaultPath, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
				"Alpha": `---
page_type: task
phase: todo
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "work-on", "Alpha", "--mode", "headless")
			Eventually(session, 30*time.Second).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("vault-cli task approve"))
			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("still works on a row already at phase planning", func() {
			vaultPath, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
				"Alpha": `---
page_type: task
phase: planning
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "work-on", "Alpha", "--mode", "headless")
			Eventually(session, 30*time.Second).Should(gexec.Exit(0))
			after := readFile(taskFile)
			Expect(after).To(ContainSubstring("phase: planning"))
			Expect(after).To(ContainSubstring("status: in_progress"))
		})
	})

	Describe("vault-cli blocked_by JSON surface", func() {
		var vaultPath, configPath string
		var cleanup func()

		runTaskListJSON := func() []map[string]any {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "list",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			return items
		}

		AfterEach(func() {
			cleanup()
		})

		It("AC1: task list emits the raw blocked_by list and the computed blocked flag", func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"dep-a": `---
status: todo
blocked_by:
  - "A"
  - "B"
---
`,
			})
			items := runTaskListJSON()
			Expect(items).To(HaveLen(1))
			item := items[0]
			Expect(item).To(HaveKeyWithValue("name", "dep-a"))
			Expect(item).To(HaveKeyWithValue("blocked_by", []any{"A", "B"}))
			Expect(item).To(HaveKeyWithValue("blocked", true))
		})

		It("AC2: goal list emits both fields", func() {
			_, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"dep-goal": `---
status: next
blocked_by:
  - "Absent Goal"
---
`,
				},
			)
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"goal", "list",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			Expect(items).To(HaveLen(1))
			item := items[0]
			Expect(item).To(HaveKeyWithValue("name", "dep-goal"))
			Expect(item).To(HaveKeyWithValue("blocked_by", []any{"Absent Goal"}))
			Expect(item).To(HaveKeyWithValue("blocked", true))
		})

		It("AC3: no dependency list means no new keys", func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"plain-task": `---
status: todo
---
`,
			})
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"task", "list",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			Expect(items).To(HaveLen(1))
			item := items[0]
			Expect(item).To(HaveLen(4))
			Expect(item).To(HaveKey("name"))
			Expect(item).To(HaveKey("status"))
			Expect(item).To(HaveKey("vault"))
			Expect(item).To(HaveKey("modified_date"))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("blocked"))
		})

		It("AC5: blocked transitions to unblocked once the blocker is completed", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"dependent": `---
status: todo
blocked_by:
  - "Blocker"
---
`,
			})
			blocked := runTaskListJSON()
			Expect(blocked).To(HaveLen(1))
			Expect(blocked[0]).To(HaveKeyWithValue("blocked", true))

			// Complete the blocker by writing its file directly into the Tasks dir.
			err := os.WriteFile(
				filepath.Join(vaultPath, "Tasks", "Blocker.md"),
				[]byte("---\nstatus: completed\n---\n"),
				0600,
			)
			Expect(err).NotTo(HaveOccurred())

			unblocked := runTaskListJSON()
			Expect(unblocked).To(HaveLen(1))
			Expect(unblocked[0]).To(HaveKey("blocked"))
			Expect(unblocked[0]).To(HaveKeyWithValue("blocked", false))
		})

		It("AC6: wikilink and case-insensitive blocker names resolve through the real binary", func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"dependent": `---
status: todo
blocked_by:
  - "[[blocker-task]]"
---
`,
				"Blocker-Task": `---
status: completed
---
`,
			})
			items := runTaskListJSON()
			Expect(items).To(HaveLen(1))
			Expect(items[0]).To(HaveKeyWithValue("name", "dependent"))
			Expect(items[0]).To(HaveKeyWithValue("blocked", false))
		})

		It("malformed scalar blocked_by is inert", func() {
			_, configPath, cleanup = createTempVault(map[string]string{
				"scalar-dep": `---
status: todo
blocked_by: A
---
`,
			})
			items := runTaskListJSON()
			Expect(items).To(HaveLen(1))
			item := items[0]
			Expect(item).NotTo(HaveKey("blocked"))
			Expect(item).NotTo(HaveKey("blocked_by"))
		})
	})

	Describe("vault-cli list claude_session_id surface", func() {
		It("goal list emits claude_session_id for a goal that carries it", func() {
			_, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"managed-goal": `---
status: next
claude_session_id: manager-sess-abc123
---
`,
				},
			)
			defer cleanup()

			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"goal", "list",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			Expect(items).To(HaveLen(1))
			Expect(items[0]).To(HaveKeyWithValue("name", "managed-goal"))
			Expect(items[0]).To(HaveKeyWithValue("claude_session_id", "manager-sess-abc123"))
		})

		It("topic list emits claude_session_id for a topic that carries it", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopics("Topics")
			defer cleanup()

			topicsDirPath := filepath.Join(vaultPath, "Topics")
			Expect(os.MkdirAll(topicsDirPath, 0755)).To(Succeed())
			Expect(os.WriteFile(
				filepath.Join(topicsDirPath, "Managed Topic.md"),
				[]byte("---\nstatus: in_progress\nclaude_session_id: manager-sess-abc123\n---\n"),
				0600,
			)).To(Succeed())

			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"topic", "list",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			Expect(items).To(HaveLen(1))
			Expect(items[0]).To(HaveKeyWithValue("name", "Managed Topic"))
			Expect(items[0]).To(HaveKeyWithValue("claude_session_id", "manager-sess-abc123"))
		})

		It("omits claude_session_id for a goal that does not carry it", func() {
			_, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"plain-goal": `---
status: next
---
`,
				},
			)
			defer cleanup()

			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"goal", "list",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			Expect(items).To(HaveLen(1))
			Expect(items[0]).NotTo(HaveKey("claude_session_id"))
		})

		It("does not surface the retired manager_session_id", func() {
			_, configPath, cleanup := createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"retired-goal": `---
status: next
manager_session_id: manager-sess-abc123
---
`,
				},
			)
			defer cleanup()

			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				"goal", "list",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			Expect(items).To(HaveLen(1))
			Expect(items[0]).NotTo(HaveKey("manager_session_id"))
			Expect(items[0]).NotTo(HaveKey("claude_session_id"))
		})
	})

	Describe("vault-cli blocked_by list add and remove", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runListJSON := func(entityType string) []map[string]any {
			cmd := exec.Command(
				binPath,
				"--config", configPath,
				"--vault", "test",
				entityType, "list",
				"--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			return items
		}

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		sha256OfFile := func(path string) string {
			data, err := os.ReadFile(path)
			Expect(err).NotTo(HaveOccurred())
			sum := sha256.Sum256(data)
			return fmt.Sprintf("%x", sum)
		}

		It("AC1: task add appends to an existing blocked_by list without clobbering it", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": `---
status: in_progress
page_type: task
priority: 1
task_identifier: 22222222-2222-4222-8222-222222222222
blocked_by:
  - "[[Blocker A]]"
---
`,
			})

			session := runEntityCommand("task", "add", "Alpha", "blocked_by", "[[Blocker B]]")
			Eventually(session).Should(gexec.Exit(0))

			items := runListJSON("task")
			Expect(items).To(HaveLen(1))
			Expect(items[0]).To(HaveKeyWithValue("name", "Alpha"))
			Expect(items[0]).To(HaveKeyWithValue(
				"blocked_by",
				[]any{"[[Blocker A]]", "[[Blocker B]]"},
			))

			raw, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "Alpha.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(raw)).To(ContainSubstring("Blocker A"))
			Expect(string(raw)).To(ContainSubstring("Blocker B"))
		})

		It("AC2: task remove drops exactly one entry from a two-entry blocked_by list", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": `---
status: in_progress
page_type: task
priority: 1
task_identifier: 22222222-2222-4222-8222-222222222222
blocked_by:
  - "[[Blocker A]]"
  - "[[Blocker B]]"
---
`,
			})

			session := runEntityCommand("task", "remove", "Alpha", "blocked_by", "[[Blocker B]]")
			Eventually(session).Should(gexec.Exit(0))

			items := runListJSON("task")
			Expect(items).To(HaveLen(1))
			Expect(items[0]).To(HaveKeyWithValue("blocked_by", []any{"[[Blocker A]]"}))

			raw, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "Alpha.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(raw)).NotTo(ContainSubstring("Blocker B"))
		})

		It("AC3a: goal add appends to an existing blocked_by list", func() {
			_, configPath, cleanup = createTempVaultWithGoals(
				map[string]string{},
				map[string]string{
					"Beta": `---
status: next
page_type: goal
priority: 1
blocked_by:
  - "[[Blocker E]]"
---
`,
				},
			)

			session := runEntityCommand("goal", "add", "Beta", "blocked_by", "[[Blocker C]]")
			Eventually(session).Should(gexec.Exit(0))

			items := runListJSON("goal")
			Expect(items).To(HaveLen(1))
			Expect(items[0]).To(HaveKeyWithValue("name", "Beta"))
			Expect(items[0]).To(HaveKeyWithValue(
				"blocked_by",
				[]any{"[[Blocker E]]", "[[Blocker C]]"},
			))
		})

		It("AC4: task add on a scalar blocked_by is refused and writes nothing", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": `---
status: in_progress
page_type: task
priority: 1
task_identifier: 22222222-2222-4222-8222-222222222222
blocked_by: Blocker A
---
`,
			})

			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "add", "Alpha", "blocked_by", "[[Blocker B]]")
			Eventually(session).Should(gexec.Exit())
			Expect(session.ExitCode()).NotTo(Equal(0))

			stderr := string(session.Err.Contents())
			Expect(stderr).To(ContainSubstring("blocked_by"))
			Expect(stderr).To(ContainSubstring("YAML list"))
			Expect(stderr).To(ContainSubstring("clear"))

			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})
	})

	Describe("vault-cli blocked_by set refusal", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		runTaskListJSON := func() []map[string]any {
			session := runEntityCommand("task", "list", "--output", "json")
			Eventually(session).Should(gexec.Exit(0))
			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			return items
		}

		sha256OfFile := func(path string) string {
			data, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			sum := sha256.Sum256(data)
			return fmt.Sprintf("%x", sum)
		}

		// Alpha holds only the base keys plus a one-entry blocked_by list, so no
		// unrelated issue can appear in any of these assertions.
		alphaWithList := `---
status: in_progress
page_type: task
priority: 1
task_identifier: 22222222-2222-4222-8222-222222222222
blocked_by:
  - "[[Blocker A]]"
---
`

		It("AC5: task set refuses a non-empty blocked_by, names the field, points at add, and writes nothing", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": alphaWithList,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "set", "Alpha", "blocked_by", "[[Blocker A]]")
			Eventually(session).Should(gexec.Exit(1))

			stderr := string(session.Err.Contents())
			Expect(stderr).To(ContainSubstring("blocked_by"))
			Expect(stderr).To(ContainSubstring("add"))

			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("AC5b: task set keeps the tags and goals comma-split coercion", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": alphaWithList,
			})

			Eventually(runEntityCommand("task", "set", "Alpha", "tags", "a,b")).Should(gexec.Exit(0))
			Eventually(runEntityCommand("task", "set", "Alpha", "goals", "g1,g2")).
				Should(gexec.Exit(0))

			items := runTaskListJSON()
			Expect(items).To(HaveLen(1))
			Expect(items[0]).To(HaveKeyWithValue("goals", []any{"g1", "g2"}))

			getSession := runEntityCommand("task", "get", "Alpha", "tags")
			Eventually(getSession).Should(gexec.Exit(0))
			Expect(string(getSession.Out.Contents())).To(ContainSubstring("a,b"))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "Alpha.md")) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(MatchRegexp(`(?m)^[[:space:]]*- a$`))
		})

		It("AC6: task set blocked_by with the empty value stays legal", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": alphaWithList,
			})

			Eventually(runEntityCommand("task", "set", "Alpha", "blocked_by", "")).
				Should(gexec.Exit(0))

			items := runTaskListJSON()
			Expect(items).To(HaveLen(1))
			Expect(items[0]).NotTo(HaveKey("blocked_by"))
			Expect(items[0]).NotTo(HaveKey("blocked"))
		})

		It("AC6b: task clear blocked_by removes the key", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": alphaWithList,
			})

			Eventually(runEntityCommand("task", "clear", "Alpha", "blocked_by")).
				Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "Alpha.md")) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).NotTo(ContainSubstring("blocked_by"))
		})

		It("AC3b: goal set refuses a non-empty blocked_by", func() {
			_, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Beta": `---
status: next
page_type: goal
priority: 1
blocked_by:
  - "[[Blocker E]]"
---
`,
			})

			session := runEntityCommand("goal", "set", "Beta", "blocked_by", "[[Blocker D]]")
			Eventually(session).Should(gexec.Exit(1))

			stderr := string(session.Err.Contents())
			Expect(stderr).To(ContainSubstring("blocked_by"))
			Expect(stderr).To(ContainSubstring("add"))
		})

		It(`AC6c: goal set blocked_by "" and goal clear blocked_by stay legal`, func() {
			_, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Beta": `---
status: next
page_type: goal
priority: 1
blocked_by:
  - "[[Blocker E]]"
---
`,
			})

			Eventually(runEntityCommand("goal", "set", "Beta", "blocked_by", "")).
				Should(gexec.Exit(0))
			Eventually(runEntityCommand("goal", "clear", "Beta", "blocked_by")).
				Should(gexec.Exit(0))
		})

		It("SC5: a refused command prints its error once", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": alphaWithList,
			})

			session := runEntityCommand("task", "set", "Alpha", "blocked_by", "[[Blocker A]]")
			Eventually(session).Should(gexec.Exit(1))

			stderr := string(session.Err.Contents())
			Expect(strings.Count(stderr, "Error: ")).To(Equal(1), "stderr: %s", stderr)
		})
	})

	Describe("goal and topic set phase guard", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		readFile := func(path string) []byte {
			content, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			return content
		}

		sha256OfFile := func(path string) string {
			sum := sha256.Sum256(readFile(path))
			return fmt.Sprintf("%x", sum)
		}

		// Keys are alphabetical because the storage writer re-serializes the whole
		// frontmatter in that order.
		goalInbox := `---
page_type: goal
phase: todo
priority: 1
status: next
---
`

		topicInbox := `---
page_type: topic
phase: todo
priority: 1
status: next
---
`

		It("AC3a: goal set phase planning refuses, names the approve verb, and writes nothing", func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Alpha": goalInbox,
			})
			goalFile := filepath.Join(vaultPath, "Goals", "Alpha.md")
			before := sha256OfFile(goalFile)

			session := runEntityCommand("goal", "set", "Alpha", "phase", "planning")
			Eventually(session).Should(gexec.Exit(1))

			Expect(string(session.Err.Contents())).To(ContainSubstring("vault-cli goal approve"))
			Expect(sha256OfFile(goalFile)).To(Equal(before))
		})

		It("AC3b: topic set phase planning refuses, names the approve verb, and writes nothing", func() {
			vaultPath, configPath, cleanup = createTempVaultWithTopics("Topics")
			Expect(os.MkdirAll(filepath.Join(vaultPath, "Topics"), 0755)).To(Succeed())
			Expect(os.WriteFile(
				filepath.Join(vaultPath, "Topics", "Alpha.md"),
				[]byte(topicInbox),
				0600,
			)).To(Succeed())
			topicFile := filepath.Join(vaultPath, "Topics", "Alpha.md")
			before := sha256OfFile(topicFile)

			session := runEntityCommand("topic", "set", "Alpha", "phase", "planning")
			Eventually(session).Should(gexec.Exit(1))

			Expect(string(session.Err.Contents())).To(ContainSubstring("vault-cli topic approve"))
			Expect(sha256OfFile(topicFile)).To(Equal(before))
		})

		It("AC3c: goal set phase execution stays allowed", func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Alpha": goalInbox,
			})

			Eventually(runEntityCommand("goal", "set", "Alpha", "phase", "execution")).
				Should(gexec.Exit(0))

			getSession := runEntityCommand("goal", "get", "Alpha", "phase")
			Eventually(getSession).Should(gexec.Exit(0))
			Expect(string(getSession.Out.Contents())).To(ContainSubstring("execution"))
		})

		It("AC3d: goal set a non-phase key stays allowed", func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Alpha": goalInbox,
			})

			Eventually(runEntityCommand("goal", "set", "Alpha", "priority", "2")).
				Should(gexec.Exit(0))

			getSession := runEntityCommand("goal", "get", "Alpha", "priority")
			Eventually(getSession).Should(gexec.Exit(0))
			Expect(string(getSession.Out.Contents())).To(ContainSubstring("2"))
		})
	})

	Describe("vault-cli task set flag provenance", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		readTaskFile := func() []byte {
			content, err := os.ReadFile(filepath.Join(vaultPath, "Tasks", "Alpha.md")) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			return content
		}

		BeforeEach(func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": `---
status: next
page_type: task
priority: 1
task_identifier: 33333333-3333-4333-8333-333333333333
---
`,
			})
		})

		It("records the actor named by --by in the same write as the flag", func() {
			Eventually(runEntityCommand("task", "set", "Alpha", "flag", "true", "--by", "agent-x")).
				Should(gexec.Exit(0))

			content := string(readTaskFile())
			Expect(content).To(ContainSubstring("flag: true"))
			Expect(content).To(ContainSubstring("flag_set_by: agent-x"))
		})

		It("records unknown when --by is not given", func() {
			Eventually(runEntityCommand("task", "set", "Alpha", "flag", "true")).
				Should(gexec.Exit(0))

			Expect(string(readTaskFile())).To(ContainSubstring("flag_set_by: unknown"))
		})

		It("rejects --by for a non-flag key, names --by, and writes nothing", func() {
			before := readTaskFile()

			session := runEntityCommand("task", "set", "Alpha", "priority", "3", "--by", "agent-x")
			Eventually(session).Should(gexec.Exit(1))

			Expect(string(session.Err.Contents())).To(ContainSubstring("--by"))
			Expect(readTaskFile()).To(Equal(before))
		})
	})

	Describe("task set approval guard", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		sha256OfFile := func(path string) string {
			data, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			sum := sha256.Sum256(data)
			return fmt.Sprintf("%x", sum)
		}

		It("refuses todo -> planning, names the approve command, and writes nothing", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": `---
page_type: task
phase: todo
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "set", "Alpha", "phase", "planning")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("vault-cli task approve"))
			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("refuses todo -> planning with --force and writes nothing", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": `---
page_type: task
phase: todo
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "set", "Alpha", "phase", "planning", "--force")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("vault-cli task approve"))
			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("still allows execution -> planning on a next-status task", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": `---
page_type: task
phase: execution
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "set", "Alpha", "phase", "planning")
			Eventually(session).Should(gexec.Exit(0))

			content, readErr := os.ReadFile(taskFile) //#nosec G304 -- test file
			Expect(readErr).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("phase: planning"))
		})
	})

	Describe("task append-metrics-session", func() {
		const (
			s1 = "11111111-1111-4111-8111-111111111111"
			s2 = "22222222-2222-4222-8222-222222222222"
			s3 = "33333333-3333-4333-8333-333333333333"
		)

		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		sha256OfFile := func(path string) string {
			data, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			sum := sha256.Sum256(data)
			return fmt.Sprintf("%x", sum)
		}

		readFile := func(path string) string {
			content, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			return string(content)
		}

		// countMetricsEntries counts the entries under the `metrics_sessions:`
		// frontmatter key as written on disk: every block-sequence item opens with a
		// `- session_id:` line.
		countMetricsEntries := func(content string) int {
			count := 0
			for _, line := range strings.Split(content, "\n") {
				if strings.HasPrefix(strings.TrimSpace(line), "- session_id:") {
					count++
				}
			}
			return count
		}

		// frontmatterOf unmarshals only the frontmatter block of a page file.
		// Unmarshalling the whole file would fail on the markdown body.
		frontmatterOf := func(path string) map[string]any {
			text := readFile(path)
			Expect(strings.HasPrefix(text, "---\n")).To(BeTrue(), "no frontmatter opening")
			rest := strings.TrimPrefix(text, "---\n")
			end := strings.Index(rest, "\n---\n")
			Expect(end).To(BeNumerically(">=", 0), "no frontmatter closing")
			var parsed map[string]any
			Expect(yaml.Unmarshal([]byte(rest[:end]), &parsed)).To(Succeed())
			return parsed
		}

		sortedKeys := func(m map[string]any) []string {
			keys := make([]string, 0, len(m))
			for k := range m {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			return keys
		}

		// yaml.v3 resolves a timestamp-shaped plain scalar to !!timestamp and
		// therefore quotes it, so the quote is present by construction.
		quotedStartedAtPattern := regexp.MustCompile(`started_at: "\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}`)
		startedAtTimePattern := regexp.MustCompile(`started_at: "?\d{4}-\d{2}-\d{2}T(\d{2}:\d{2}:\d{2})`)

		// Every fixture's frontmatter keys are authored in alphabetical order, and
		// its metrics_sessions block in the writer's own shape. The storage writer
		// re-serializes the whole frontmatter in alphabetical key order on every
		// write, so a hand-authored non-alphabetical fixture would be reordered and
		// every byte comparison below would be meaningless.
		baseFrontmatter := `---
page_type: task
priority: 1
status: in_progress
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		twoEntryFrontmatter := `---
metrics_sessions:
    - session_id: 11111111-1111-4111-8111-111111111111
      started_at: "2026-09-01T08:00:00Z"
    - session_id: 22222222-2222-4222-8222-222222222222
      started_at: "2026-09-02T08:00:00Z"
page_type: task
priority: 1
status: in_progress
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		betaWithSessionID := `---
claude_session_id: 11111111-1111-4111-8111-111111111111
page_type: task
priority: 1
status: in_progress
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		alphaWithDuplicateSession := `---
claude_session_id: 11111111-1111-4111-8111-111111111111
metrics_sessions:
    - session_id: 11111111-1111-4111-8111-111111111111
      started_at: "2026-09-01T08:00:00Z"
page_type: task
priority: 1
status: in_progress
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		It("AC1: task append-metrics-session appends exactly one entry and preserves every base key", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": baseFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := readFile(taskFile)
			beforeTail := before[strings.Index(before, "page_type:"):]

			session := runEntityCommand("task", "append-metrics-session", "Alpha", s3)
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(taskFile)
			// Every base key and the body are byte-identical, and they are contiguous
			// because metrics_sessions sorts before page_type.
			Expect(strings.Contains(after, beforeTail)).To(BeTrue(),
				"a base key or the body changed:\n%s", after)
			Expect(countMetricsEntries(after)).To(Equal(1))
			Expect(after).To(ContainSubstring("session_id: " + s3))
			Expect(after).To(MatchRegexp(quotedStartedAtPattern.String()))
			match := startedAtTimePattern.FindStringSubmatch(after)
			Expect(match).NotTo(BeNil(), "no started_at line in:\n%s", after)
			Expect(match[1]).NotTo(Equal("00:00:00"))
		})

		It("AC2: task append-metrics-session accumulates with the prior entry blocks byte-identical", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": twoEntryFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := readFile(taskFile)
			beforeBlock := before[strings.Index(before, "metrics_sessions:"):strings.Index(before, "page_type:")]

			Eventually(runEntityCommand("task", "append-metrics-session", "Alpha", s3)).
				Should(gexec.Exit(0))

			after := readFile(taskFile)
			Expect(countMetricsEntries(after)).To(Equal(3))
			Expect(strings.Index(after, "session_id: "+s1)).
				To(BeNumerically("<", strings.Index(after, "session_id: "+s2)))
			Expect(strings.Index(after, "session_id: "+s2)).
				To(BeNumerically("<", strings.Index(after, "session_id: "+s3)))
			Expect(strings.Contains(after, beforeBlock)).To(BeTrue(),
				"the pre-existing entries changed:\n%s", after)
			Expect(strings.Contains(after, before[strings.Index(before, "page_type:"):])).To(BeTrue(),
				"a base key or the body changed:\n%s", after)
		})

		It("AC3: the new verb's entry is schema-identical to the work-on path's entry", func() {
			vaultPath, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
				"Alpha": baseFrontmatter,
				"Beta":  betaWithSessionID,
			})

			Eventually(runEntityCommand("task", "append-metrics-session", "Alpha", s2)).
				Should(gexec.Exit(0))

			// The cached-session branch appends through the existing work-on path and
			// spawns nothing: claude_script is not installed, so the starter is nil.
			session := runEntityCommand("task", "work-on", "Beta", "--mode", "headless")
			Eventually(session, 30*time.Second).Should(gexec.Exit(0))

			alphaSessions, ok := frontmatterOf(
				filepath.Join(vaultPath, "Tasks", "Alpha.md"),
			)["metrics_sessions"].([]any)
			Expect(ok).To(BeTrue(), "Alpha metrics_sessions is not a list")
			Expect(alphaSessions).To(HaveLen(1))

			betaSessions, ok := frontmatterOf(
				filepath.Join(vaultPath, "Tasks", "Beta.md"),
			)["metrics_sessions"].([]any)
			Expect(ok).To(BeTrue(), "Beta metrics_sessions is not a list")
			Expect(betaSessions).To(HaveLen(1))

			alphaEntry, ok := alphaSessions[0].(map[string]any)
			Expect(ok).To(BeTrue(), "Alpha entry is not a map")
			betaEntry, ok := betaSessions[0].(map[string]any)
			Expect(ok).To(BeTrue(), "Beta entry is not a map")

			Expect(sortedKeys(alphaEntry)).To(Equal(sortedKeys(betaEntry)))
			Expect(sortedKeys(alphaEntry)).To(Equal([]string{"session_id", "started_at"}))

			// Values differ by design — assert shapes, not equality.
			for _, entry := range []map[string]any{alphaEntry, betaEntry} {
				sessionID, ok := entry["session_id"].(string)
				Expect(ok).To(BeTrue(), "session_id is not a string")
				Expect(sessionID).NotTo(BeEmpty())
				startedAt, ok := entry["started_at"].(string)
				Expect(ok).To(BeTrue(), "started_at is not a string")
				Expect(startedAt).To(MatchRegexp(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}`))
				Expect(startedAt).NotTo(ContainSubstring("T00:00:00"))
			}
		})

		It("AC4: task set, add and remove each refuse metrics_sessions and leave the file byte-identical", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": baseFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			for _, args := range [][]string{
				{"task", "set", "Alpha", "metrics_sessions", `{"session_id":"x"}`},
				{"task", "add", "Alpha", "metrics_sessions", "x"},
				{"task", "remove", "Alpha", "metrics_sessions", "x"},
			} {
				session := runEntityCommand(args...)
				Eventually(session).Should(gexec.Exit(1))
				stderr := string(session.Err.Contents())
				Expect(stderr).To(ContainSubstring("metrics_sessions"))
				Expect(stderr).To(ContainSubstring("append-metrics-session"))
			}

			forceSession := runEntityCommand(
				"task", "set", "Alpha", "metrics_sessions", "x", "--force",
			)
			Eventually(forceSession).Should(gexec.Exit(1))
			forceStderr := string(forceSession.Err.Contents())
			Expect(forceStderr).To(ContainSubstring("metrics_sessions"))
			Expect(forceStderr).To(ContainSubstring("append-metrics-session"))

			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("AC5: an empty, non-UUID or path-bearing session id is refused with nothing written", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": baseFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			for _, sessionID := range []string{"", "not-a-uuid", "../escape"} {
				session := runEntityCommand("task", "append-metrics-session", "Alpha", sessionID)
				Eventually(session).Should(gexec.Exit(1))
				Expect(string(session.Err.Contents())).
					To(ContainSubstring("expected a well-formed UUID"))
			}

			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("AC8: task work-on appends a second entry for an already-recorded session id", func() {
			vaultPath, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
				"Alpha": alphaWithDuplicateSession,
			})

			session := runEntityCommand("task", "work-on", "Alpha", "--mode", "headless")
			Eventually(session, 30*time.Second).Should(gexec.Exit(0))

			after := readFile(filepath.Join(vaultPath, "Tasks", "Alpha.md"))
			Expect(countMetricsEntries(after)).To(Equal(2))
			// The entry-line prefix is load-bearing: `claude_session_id: <s1>` also
			// contains the substring `session_id: <s1>`, so a bare Count over the
			// file would report 3 and prove nothing about the accumulator.
			Expect(strings.Count(after, "- session_id: "+s1)).To(Equal(2))
		})
	})

	Describe("task remove-metrics-session", func() {
		const (
			s1 = "11111111-1111-4111-8111-111111111111"
			s2 = "22222222-2222-4222-8222-222222222222"
			s3 = "33333333-3333-4333-8333-333333333333"
		)

		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			if cleanup != nil {
				cleanup()
			}
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		sha256OfFile := func(path string) string {
			data, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			sum := sha256.Sum256(data)
			return fmt.Sprintf("%x", sum)
		}

		readFile := func(path string) string {
			content, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			return string(content)
		}

		// countMetricsEntries counts the entries under the `metrics_sessions:`
		// frontmatter key as written on disk: every block-sequence item opens with a
		// `- session_id:` line.
		countMetricsEntries := func(content string) int {
			count := 0
			for _, line := range strings.Split(content, "\n") {
				if strings.HasPrefix(strings.TrimSpace(line), "- session_id:") {
					count++
				}
			}
			return count
		}

		// entryLineCount counts the entry-line prefix for one session id. The prefix
		// is load-bearing: the fixture also carries the id as `task_identifier`, so a
		// bare substring count would match the surviving base key and prove nothing.
		entryLineCount := func(content, sessionID string) int {
			return strings.Count(content, "- session_id: "+sessionID)
		}

		// Every fixture's frontmatter keys are authored in alphabetical order, and
		// its metrics_sessions block in the writer's own shape. The storage writer
		// re-serializes the whole frontmatter in alphabetical key order on every
		// write, so a hand-authored non-alphabetical fixture would be reordered and
		// every byte comparison below would be meaningless.
		baseFrontmatter := `---
page_type: task
priority: 1
status: in_progress
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		twoEntryFrontmatter := `---
metrics_sessions:
    - session_id: 11111111-1111-4111-8111-111111111111
      started_at: "2026-09-01T08:00:00Z"
    - session_id: 22222222-2222-4222-8222-222222222222
      started_at: "2026-09-02T08:00:00Z"
page_type: task
priority: 1
status: in_progress
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		threeEntryDuplicateFrontmatter := `---
metrics_sessions:
    - session_id: 11111111-1111-4111-8111-111111111111
      started_at: "2026-09-01T08:00:00Z"
    - session_id: 11111111-1111-4111-8111-111111111111
      started_at: "2026-09-02T08:00:00Z"
    - session_id: 33333333-3333-4333-8333-333333333333
      started_at: "2026-09-03T08:00:00Z"
page_type: task
priority: 1
status: in_progress
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		It("AC1: removes exactly one entry and preserves the survivor's own id and started_at", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": twoEntryFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			Eventually(runEntityCommand("task", "remove-metrics-session", "Alpha", s1)).
				Should(gexec.Exit(0))

			after := readFile(taskFile)
			Expect(countMetricsEntries(after)).To(Equal(1))
			Expect(entryLineCount(after, s1)).To(Equal(0))
			Expect(entryLineCount(after, s2)).To(Equal(1))
			Expect(after).To(ContainSubstring("2026-09-02T08:00:00Z"))
			Expect(after).NotTo(ContainSubstring("2026-09-01T08:00:00Z"))
		})

		It("AC2: removing the last entry deletes the key and leaves every base key and the body unchanged", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": twoEntryFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			Eventually(runEntityCommand("task", "remove-metrics-session", "Alpha", s1)).
				Should(gexec.Exit(0))
			Eventually(runEntityCommand("task", "remove-metrics-session", "Alpha", s2)).
				Should(gexec.Exit(0))

			after := readFile(taskFile)
			Expect(after).NotTo(ContainSubstring("metrics_sessions"))
			Expect(after).To(ContainSubstring("page_type: task"))
			Expect(after).To(ContainSubstring("priority: 1"))
			Expect(after).To(ContainSubstring("status: in_progress"))
			Expect(after).To(ContainSubstring("task_identifier: " + s1))
			Expect(after).To(ContainSubstring("body line"))
		})

		It("AC3: a duplicate id is removed in full, leaving the other entry", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": threeEntryDuplicateFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			Eventually(runEntityCommand("task", "remove-metrics-session", "Alpha", s1)).
				Should(gexec.Exit(0))

			after := readFile(taskFile)
			Expect(countMetricsEntries(after)).To(Equal(1))
			Expect(entryLineCount(after, s1)).To(Equal(0))
			Expect(entryLineCount(after, s3)).To(Equal(1))
		})

		It("AC4: a call matching nothing fails loudly and writes nothing", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": twoEntryFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "remove-metrics-session", "Alpha", s3)
			Eventually(session).Should(gexec.Exit(1))
			stderr := string(session.Err.Contents())
			Expect(stderr).To(ContainSubstring(s3))
			Expect(stderr).To(ContainSubstring("nothing removed"))

			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("AC5: an empty, non-UUID or path-bearing session id is refused with nothing written", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": twoEntryFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			for _, sessionID := range []string{"", "not-a-uuid", "../escape"} {
				session := runEntityCommand("task", "remove-metrics-session", "Alpha", sessionID)
				Eventually(session).Should(gexec.Exit(1))
				Expect(string(session.Err.Contents())).
					To(ContainSubstring("expected a well-formed UUID"))
			}

			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("AC6: task set, add and remove still refuse metrics_sessions and leave the file byte-identical", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": twoEntryFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			for _, args := range [][]string{
				{"task", "set", "Alpha", "metrics_sessions", "x"},
				{"task", "add", "Alpha", "metrics_sessions", "x"},
				{"task", "remove", "Alpha", "metrics_sessions", "x"},
			} {
				session := runEntityCommand(args...)
				Eventually(session).Should(gexec.Exit(1))
				stderr := string(session.Err.Contents())
				Expect(stderr).To(ContainSubstring("metrics_sessions"))
				Expect(stderr).To(ContainSubstring("append-metrics-session"))
			}

			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("AC7: the JSON output contract holds for a matching and a non-matching id", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": twoEntryFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			matching := runEntityCommand(
				"task", "remove-metrics-session", "Alpha", s1, "--output", "json",
			)
			Eventually(matching).Should(gexec.Exit(0))
			Expect(string(matching.Out.Contents())).To(ContainSubstring(`"success": true`))

			nonMatching := runEntityCommand(
				"task", "remove-metrics-session", "Alpha", s3, "--output", "json",
			)
			Eventually(nonMatching).Should(gexec.Exit(0))
			Expect(string(nonMatching.Out.Contents())).To(ContainSubstring(`"success": false`))

			Expect(countMetricsEntries(readFile(taskFile))).To(Equal(1))
		})

		It("registers the verb and prints its own help", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": baseFrontmatter,
			})
			Expect(vaultPath).NotTo(BeEmpty())

			session := runEntityCommand("task", "remove-metrics-session", "--help")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring("remove-metrics-session"))
		})
	})

	Describe("task approve", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		sha256OfFile := func(path string) string {
			data, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			sum := sha256.Sum256(data)
			return fmt.Sprintf("%x", sum)
		}

		readFile := func(path string) string {
			content, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			return string(content)
		}

		// frontmatterOf unmarshals only the frontmatter block of a page file.
		frontmatterOf := func(path string) map[string]any {
			text := readFile(path)
			Expect(strings.HasPrefix(text, "---\n")).To(BeTrue(), "no frontmatter opening")
			rest := strings.TrimPrefix(text, "---\n")
			end := strings.Index(rest, "\n---\n")
			Expect(end).To(BeNumerically(">=", 0), "no frontmatter closing")
			var parsed map[string]any
			Expect(yaml.Unmarshal([]byte(rest[:end]), &parsed)).To(Succeed())
			return parsed
		}

		// approvalKeyPattern matches the four top-level keys the approval settles:
		// `phase`, `approved_by` and `approved_at`, which it writes, plus `status`,
		// which it preserves. The anchors keep a body line reading `phase: x` out.
		approvalKeyPattern := regexp.MustCompile(`^(status|phase|approved_by|approved_at):`)

		// approvedKeys returns the lines of content whose key is one of the four
		// the approval settles.
		approvedKeys := func(content string) []string {
			var out []string
			for _, line := range strings.Split(content, "\n") {
				if approvalKeyPattern.MatchString(line) {
					out = append(out, line)
				}
			}
			return out
		}

		// withoutApprovalKeys returns content's lines with every approval key
		// removed, so two files can be compared on the keys the approval does not
		// settle.
		withoutApprovalKeys := func(content string) []string {
			var out []string
			for _, line := range strings.Split(content, "\n") {
				if !approvalKeyPattern.MatchString(line) {
					out = append(out, line)
				}
			}
			return out
		}

		// valueOf returns the value of a top-level frontmatter key line, or "".
		valueOf := func(content, key string) string {
			for _, line := range strings.Split(content, "\n") {
				if strings.HasPrefix(line, key+": ") {
					return strings.TrimPrefix(line, key+": ")
				}
			}
			return ""
		}

		// Every fixture's frontmatter keys are authored in alphabetical order: the
		// storage writer re-serializes the whole frontmatter in alphabetical key
		// order on every write, so a hand-authored non-alphabetical fixture would be
		// reordered and every byte comparison below would be meaningless.

		// A task waiting in the operator's inbox.
		todoFrontmatter := `---
page_type: task
phase: todo
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		// AC 2 (058)'s fixture: a row that is already in_progress while still sitting in
		// the approval inbox. Spec 058's command wrote `next` here, so this arm
		// distinguishes "always writes next" from "keeps whatever was there".
		inProgressFrontmatter := `---
page_type: task
phase: todo
priority: 1
status: in_progress
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		// AC 3's fixture: the same todo row plus an assignee, an unknown key, and a
		// task_identifier other commands consume.
		todoWithUnrelatedKeys := `---
assignee: someone
custom_key: keep
page_type: task
phase: todo
priority: 1
status: next
task_identifier: 22222222-2222-2222-2222-222222222222
---
body line
`

		// AC2/AC3's owned fixture: a todo row that already carries an assignee.
		todoWithAssignee := `---
assignee: someone-else
page_type: task
phase: todo
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		planningFrontmatter := `---
page_type: task
phase: planning
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		// AC 4's nil-phase arm: a row with no phase key at all. It carries an owner
		// because a phase-less row is now an inbox row: without one the run would
		// fail the owner guard instead of exercising the inbox gate.
		noPhaseFrontmatter := `---
assignee: someone
page_type: task
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		// The same row, already finished: a terminal status is not the inbox even
		// with no phase, because approving it would pair it with a planning phase.
		noPhaseCompletedFrontmatter := `---
assignee: someone
page_type: task
priority: 1
status: completed
task_identifier: 11111111-1111-4111-8111-111111111112
---
body line
`

		executionFrontmatter := `---
page_type: task
phase: execution
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		// AC 6's three fixtures: one key each, then both. The one-key-each fixtures
		// are load-bearing — a guard that checks only approved_by passes the
		// both-keys fixture, so a single combined fixture cannot distinguish
		// "refuses either key" from "refuses one key".
		approvedByOnlyFrontmatter := `---
approved_by: someone
page_type: task
phase: todo
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		approvedAtOnlyFrontmatter := `---
approved_at: 2026-01-01T00:00:00Z
page_type: task
phase: todo
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		approvedBothFrontmatter := `---
approved_at: 2026-01-01T00:00:00Z
approved_by: someone
page_type: task
phase: todo
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
body line
`

		// terminalRowFrontmatter builds a row that carries an approval record at
		// phase todo while its status is already terminal. status is a parameter
		// because the legacy alias `done` normalizes to `completed` and must be
		// refused identically.
		terminalRowFrontmatter := func(status, identifier string) string {
			return "---\napproved_by: someone\npage_type: task\nphase: todo\npriority: 1\nstatus: " +
				status + "\ntask_identifier: " + identifier + "\n---\nbody line\n"
		}

		It("AC1: task approve writes phase/approved_by/approved_at in one write", func() {
			vaultPath, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
				"Alpha": todoFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(taskFile)
			Expect(approvedKeys(after)).To(HaveLen(4))
			Expect(valueOf(after, "status")).To(Equal("next"))
			Expect(valueOf(after, "phase")).To(Equal("planning"))
			Expect(valueOf(after, "approved_by")).To(Equal("operator"))
			// AC1's ownership half: the ownerless inbox row is filled from the
			// configured current user in the same write that records the approval.
			Expect(valueOf(after, "assignee")).To(Equal("tester@example.com"))

			// yaml.v3 renders a bare time.Time unquoted, but tolerate a quoted form
			// rather than pinning the encoder's choice here.
			approvedAt := strings.Trim(valueOf(after, "approved_at"), `"`)
			parsed, err := time.Parse(time.RFC3339, approvedAt)
			Expect(err).NotTo(HaveOccurred(), "approved_at %q is not RFC3339", approvedAt)
			Expect(parsed.IsZero()).To(BeFalse())
		})

		It("AC2 (058): the write does not depend on the pre-approval status", func() {
			vaultPath, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
				"Alpha": inProgressFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(taskFile)
			Expect(valueOf(after, "status")).To(Equal("in_progress"))
		})

		It("AC2a: task approve --by records the named approver", func() {
			vaultPath, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
				"Alpha": todoFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "approve", "Alpha", "--by", "Manager Layer")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(taskFile)
			var approvedByLines []string
			for _, line := range approvedKeys(after) {
				if strings.HasPrefix(line, "approved_by:") {
					approvedByLines = append(approvedByLines, line)
				}
			}
			Expect(approvedByLines).To(Equal([]string{"approved_by: Manager Layer"}))
		})

		It("AC2b: an empty --by is refused and nothing is written", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": todoFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "approve", "Alpha", "--by", "")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("approved_by"))
			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("AC3: task approve preserves every unrelated key", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": todoWithUnrelatedKeys,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := readFile(taskFile)

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(taskFile)
			for _, key := range []string{"assignee", "priority", "page_type", "task_identifier", "custom_key"} {
				Expect(valueOf(after, key)).To(Equal(valueOf(before, key)), "key %s changed", key)
			}
			Expect(valueOf(after, "task_identifier")).
				To(Equal("22222222-2222-2222-2222-222222222222"))

			// The whole stripped slices must be equal: a count would prove only that
			// nothing was removed, not that nothing stray was added.
			Expect(withoutApprovalKeys(after)).To(Equal(withoutApprovalKeys(before)))
		})

		It("AC2: an existing assignee is kept and no warning is printed", func() {
			// No current_user in this vault's config: the task's own assignee is
			// the only resolvable owner, which is exactly the keep case.
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": todoWithAssignee,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(taskFile)
			Expect(valueOf(after, "assignee")).To(Equal("someone-else"))
			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("assignee not updated"))
		})

		It("AC3: --assignee fills an empty assignee", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": todoFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "approve", "Alpha", "--assignee", "X")
			Eventually(session).Should(gexec.Exit(0))

			Expect(valueOf(readFile(taskFile), "assignee")).To(Equal("X"))
		})

		It("AC3: --assignee overrides an existing assignee", func() {
			// A separate vault from the arm above: the first approve leaves the row
			// at planning, where a second approve would be refused by the phase guard.
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": todoWithAssignee,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "approve", "Alpha", "--assignee", "X")
			Eventually(session).Should(gexec.Exit(0))

			Expect(valueOf(readFile(taskFile), "assignee")).To(Equal("X"))
		})

		It("AC4 (unowned): a resolvable-owner-free approve is refused and nothing is written", func() {
			// createTempVault writes no current_user, and the fixture carries no
			// assignee and no approval record, so the ownership guard — not an
			// earlier one — is what refuses here.
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": todoFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("assignee"))
			Expect(valueOf(readFile(taskFile), "phase")).To(Equal("todo"))
			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("AC7: an assignee can still be cleared after approval", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": todoWithAssignee,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			approveSession := runEntityCommand("task", "approve", "Alpha")
			Eventually(approveSession).Should(gexec.Exit(0))
			Expect(valueOf(readFile(taskFile), "phase")).To(Equal("planning"))

			clearSession := runEntityCommand("task", "set", "Alpha", "assignee", "")
			Eventually(clearSession).Should(gexec.Exit(0))

			// Not valueOf: `task set assignee ""` leaves the key present with an
			// empty string, which renders as the line `assignee: ""`.
			Expect(frontmatterOf(taskFile)["assignee"]).To(Equal(""))
		})

		It("security: a newline in --assignee cannot introduce a sibling frontmatter key", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": todoFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "approve", "Alpha", "--assignee", "line1\nline2")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(taskFile)
			var assigneeLines []string
			for _, line := range strings.Split(after, "\n") {
				if strings.HasPrefix(line, "assignee:") {
					assigneeLines = append(assigneeLines, line)
				}
			}
			Expect(assigneeLines).To(HaveLen(1))

			parsed := frontmatterOf(taskFile)
			assignee, ok := parsed["assignee"].(string)
			Expect(ok).To(BeTrue(), "assignee is not a string")
			Expect(assignee).To(ContainSubstring("line1"))
			Expect(assignee).To(ContainSubstring("line2"))
			Expect(parsed).NotTo(HaveKey("line2"))
		})

		It("AC4: a task past the inbox is refused and nothing is written", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": planningFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(1))
			stderr := string(session.Err.Contents())
			Expect(stderr).To(ContainSubstring("planning"))
			Expect(stderr).To(ContainSubstring("todo"))
			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("AC4 (nil phase): an open row with no phase key is approved", func() {
			// A row with no phase key has never been approved, and the board renders
			// it in its Todo column, so approve is the command that moves it.
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": noPhaseFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))

			parsed := frontmatterOf(taskFile)
			Expect(parsed["phase"]).To(Equal("planning"))
			Expect(parsed).To(HaveKey("approved_by"))
			Expect(parsed).To(HaveKey("approved_at"))
			// Approval is phase-only: the status the row carried is preserved.
			Expect(parsed["status"]).To(Equal("next"))
		})

		It("AC4 (nil phase, finished): a terminal row with no phase key is refused", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": noPhaseCompletedFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("todo"))
			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("AC5: a task further along is refused and nothing is written", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": executionFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(1))
			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("AC6: a task carrying any approval record is advanced, per fixture", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": approvedByOnlyFrontmatter,
				"Beta":  approvedAtOnlyFrontmatter,
				"Gamma": approvedBothFrontmatter,
			})

			for _, name := range []string{"Alpha", "Beta", "Gamma"} {
				taskFile := filepath.Join(vaultPath, "Tasks", name+".md")
				before := frontmatterOf(taskFile)

				session := runEntityCommand("task", "approve", name)
				Eventually(session).Should(gexec.Exit(0))

				after := frontmatterOf(taskFile)
				Expect(after["phase"]).To(Equal("planning"), "fixture %s phase", name)
				// Gomega's Equal refuses a nil-to-nil comparison, so an absent
				// key (a fixture carrying only the other approval key) is
				// asserted with BeNil instead.
				expectUnchanged := func(key string) {
					if before[key] == nil {
						Expect(after[key]).To(BeNil(), "fixture %s %s", name, key)
						return
					}
					Expect(after[key]).To(Equal(before[key]), "fixture %s %s", name, key)
				}
				expectUnchanged("approved_by")
				expectUnchanged("approved_at")
			}
		})

		It("AC1/AC2/AC4: a re-approval writes a timestamp-typed reapproved_at, preserves approved_at, and the field reader returns it", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": approvedBothFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(taskFile)
			reapprovedAt := strings.Trim(valueOf(after, "reapproved_at"), `"`)
			Expect(reapprovedAt).NotTo(BeEmpty(), "reapproved_at must be written on re-approval")
			_, parseErr := time.Parse(time.RFC3339, reapprovedAt)
			Expect(parseErr).NotTo(HaveOccurred(), "reapproved_at %q is not RFC3339", reapprovedAt)
			// AC4: the preserved approval record did not move.
			Expect(valueOf(after, "approved_at")).To(Equal("2026-01-01T00:00:00Z"))
			Expect(valueOf(after, "approved_by")).To(Equal("someone"))
			Expect(valueOf(after, "phase")).To(Equal("planning"))

			// AC2: the existing generic field reader returns the value back. Only a
			// non-empty value is asserted — the reader renders a timestamp-typed value
			// with Go's %v form, not necessarily RFC3339.
			getSession := runEntityCommand("task", "get", "Alpha", "reapproved_at")
			Eventually(getSession).Should(gexec.Exit(0))
			Expect(strings.TrimSpace(string(getSession.Out.Contents()))).NotTo(BeEmpty())
		})

		It("AC3: a first approval writes no reapproved_at", func() {
			vaultPath, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
				"Alpha": todoFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(taskFile)
			Expect(after).NotTo(ContainSubstring("reapproved_at"))
			Expect(valueOf(after, "approved_at")).NotTo(BeEmpty())
		})

		It("AC6b: a terminal row at phase todo is refused, including the `done` alias", func() {
			// Both the canonical terminal status and its legacy alias must refuse
			// end-to-end: `done` normalizes to `completed`, so a raw comparison
			// would let this row through and produce the pair checkPhaseRegression
			// rejects.
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": terminalRowFrontmatter("completed", "11111111-1111-4111-8111-111111111111"),
				"Beta":  terminalRowFrontmatter("done", "22222222-2222-2222-2222-222222222222"),
			})

			for _, name := range []string{"Alpha", "Beta"} {
				taskFile := filepath.Join(vaultPath, "Tasks", name+".md")
				before := frontmatterOf(taskFile)

				session := runEntityCommand("task", "approve", name)
				Eventually(session).Should(gexec.Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring("not re-opened by an approval"),
					"fixture %s should be refused as terminal", name)
				Expect(frontmatterOf(taskFile)["phase"]).To(Equal(before["phase"]),
					"fixture %s phase must be untouched", name)
			}
		})

		It("AC9a: the default plain output names the task and the new phase", func() {
			vaultPath, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
				"Alpha": todoFrontmatter,
			})

			session := runEntityCommand("task", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))
			stdout := string(session.Out.Contents())
			Expect(stdout).To(ContainSubstring("Alpha"))
			Expect(stdout).To(ContainSubstring("planning"))
		})

		It("AC9b: --output json carries the task name and the new phase", func() {
			vaultPath, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
				"Alpha": todoFrontmatter,
			})

			session := runEntityCommand("task", "approve", "Alpha", "--output", "json")
			Eventually(session).Should(gexec.Exit(0))

			var parsed map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
			Expect(parsed["name"]).To(Equal("Alpha"))
			Expect(parsed["phase"]).To(Equal("planning"))
		})

		It("AC9c: a refusal with --output json exits non-zero", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": planningFrontmatter,
			})

			session := runEntityCommand("task", "approve", "Alpha", "--output", "json")
			Eventually(session).Should(gexec.Exit(1))
		})

		It("security: a newline in --by cannot introduce a sibling frontmatter key", func() {
			vaultPath, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
				"Alpha": todoFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "approve", "Alpha", "--by", "line1\nline2")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(taskFile)
			var approvedByLines []string
			for _, line := range approvedKeys(after) {
				if strings.HasPrefix(line, "approved_by:") {
					approvedByLines = append(approvedByLines, line)
				}
			}
			Expect(approvedByLines).To(HaveLen(1))

			parsed := frontmatterOf(taskFile)
			approvedBy, ok := parsed["approved_by"].(string)
			Expect(ok).To(BeTrue(), "approved_by is not a string")
			Expect(approvedBy).To(ContainSubstring("line1"))
			Expect(approvedBy).To(ContainSubstring("line2"))
			Expect(parsed).NotTo(HaveKey("line2"))
		})

		It("registers the verb and prints its own help", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": todoFrontmatter,
			})
			Expect(vaultPath).NotTo(BeEmpty())

			session := runEntityCommand("task", "approve", "--help")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring("approve"))
			Expect(string(session.Out.Contents())).To(ContainSubstring("--assignee"))
		})
	})

	Describe("task request-review", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		executionReadyFrontmatter := `---
page_type: task
phase: execution
priority: 1
status: in_progress
task_identifier: 11111111-1111-4111-8111-111111111111
---
# Success Criteria
- [ ] Operator verdict

# Tasks
- [x] First task
- [x] Second task

# Definition of Done
- [ ] Operator signs off
`

		planningFrontmatter := `---
page_type: task
phase: planning
priority: 1
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
# Tasks
- [x] Done
`

		It("moves an execution task to human_review and prints the JSON shape", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": executionReadyFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "request-review", "Alpha", "--output", "json")
			Eventually(session).Should(gexec.Exit(0))

			var parsed map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
			Expect(parsed["success"]).To(BeTrue())
			Expect(parsed["name"]).To(Equal("Alpha"))
			Expect(parsed["phase"]).To(Equal("human_review"))

			data, err := os.ReadFile(taskFile) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(data)).To(ContainSubstring("phase: human_review"))
		})

		It("refuses a task at phase planning with exit non-zero and a JSON error", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": planningFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before, err := os.ReadFile(taskFile) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())

			session := runEntityCommand("task", "request-review", "Alpha", "--output", "json")
			Eventually(session).Should(gexec.Exit(1))

			var parsed map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
			Expect(parsed["success"]).To(BeFalse())
			Expect(parsed["error"]).To(ContainSubstring("planning"))

			after, err := os.ReadFile(taskFile) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(after)).To(Equal(string(before)))
		})

		It("refuses an execution task with an open # Tasks box and keeps the phase", func() {
			openTasksFrontmatter := strings.Replace(
				executionReadyFrontmatter,
				"- [x] Second task",
				"- [ ] Second task",
				1,
			)
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": openTasksFrontmatter,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before, err := os.ReadFile(taskFile) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())

			session := runEntityCommand("task", "request-review", "Alpha", "--output", "json")
			Eventually(session).Should(gexec.Exit(1))

			var parsed map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
			Expect(parsed["success"]).To(BeFalse())
			Expect(parsed["error"]).To(ContainSubstring("# Tasks"))

			after, err := os.ReadFile(taskFile) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(after)).To(Equal(string(before)))
			Expect(string(after)).To(ContainSubstring("phase: execution"))
		})
	})

	Describe("goal approve", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		sha256OfFile := func(path string) string {
			data, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			sum := sha256.Sum256(data)
			return fmt.Sprintf("%x", sum)
		}

		readFile := func(path string) string {
			content, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			return string(content)
		}

		// valueOf returns the value of a top-level frontmatter key line, or "".
		valueOf := func(content, key string) string {
			for _, line := range strings.Split(content, "\n") {
				if strings.HasPrefix(line, key+": ") {
					return strings.TrimPrefix(line, key+": ")
				}
			}
			return ""
		}

		// withoutApprovalKeys drops the three keys the approval settles, so the
		// remainder of the file can be compared as a whole.
		approvalKeyPattern := regexp.MustCompile(`^(phase|approved_by|approved_at):`)
		withoutApprovalKeys := func(content string) []string {
			var out []string
			for _, line := range strings.Split(content, "\n") {
				if !approvalKeyPattern.MatchString(line) {
					out = append(out, line)
				}
			}
			return out
		}

		// Every fixture's frontmatter keys are authored in alphabetical order: the
		// storage writer re-serializes the whole frontmatter in that order.

		// A goal waiting in the operator's inbox.
		todoFrontmatter := `---
page_type: goal
phase: todo
priority: 1
status: next
---
body line
`

		// A goal carrying an unrelated scalar key alongside the inbox phase.
		todoWithUnrelatedKeys := `---
custom_key: keep
page_type: goal
phase: todo
priority: 1
status: next
---
body line
`

		planningFrontmatter := `---
page_type: goal
phase: planning
priority: 1
status: next
---
body line
`

		executionFrontmatter := `---
page_type: goal
phase: execution
priority: 1
status: next
---
body line
`

		doneFrontmatter := `---
page_type: goal
phase: done
priority: 1
status: next
---
body line
`

		// The nil-phase arm: a goal with no phase key at all.
		noPhaseFrontmatter := `---
page_type: goal
priority: 1
status: next
---
body line
`

		// One-key-each fixtures are load-bearing: a guard that checks only one key
		// passes the both-keys fixture, so a combined fixture cannot distinguish
		// "refuses either key" from "refuses one key".
		approvedByOnlyFrontmatter := `---
approved_by: someone
page_type: goal
phase: todo
priority: 1
status: next
---
body line
`

		approvedAtOnlyFrontmatter := `---
approved_at: 2026-01-01T00:00:00Z
page_type: goal
phase: todo
priority: 1
status: next
---
body line
`

		approvedBothFrontmatter := `---
approved_at: 2026-01-01T00:00:00Z
approved_by: someone
page_type: goal
phase: todo
priority: 1
status: next
---
body line
`

		It("AC1: goal approve records the todo -> planning transition and its record", func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Alpha": todoFrontmatter,
			})
			goalFile := filepath.Join(vaultPath, "Goals", "Alpha.md")

			before := time.Now().UTC()
			session := runEntityCommand("goal", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring("Alpha"))

			after := readFile(goalFile)
			Expect(valueOf(after, "phase")).To(Equal("planning"))
			Expect(valueOf(after, "approved_by")).To(Equal("operator"))

			// yaml.v3 renders a bare time.Time unquoted; tolerate a quoted form rather
			// than pinning the encoder's choice. The raw line is parsed, because
			// `goal get` renders the value through Go's %v form.
			approvedAt := strings.Trim(valueOf(after, "approved_at"), `"`)
			parsed, err := time.Parse(time.RFC3339, approvedAt)
			Expect(err).NotTo(HaveOccurred(), "approved_at %q is not RFC3339", approvedAt)
			Expect(parsed).To(BeTemporally(">=", before))
			Expect(parsed).To(BeTemporally("<=", before.Add(60*time.Second)))

			phaseSession := runEntityCommand("goal", "get", "Alpha", "phase")
			Eventually(phaseSession).Should(gexec.Exit(0))
			Expect(string(phaseSession.Out.Contents())).To(ContainSubstring("planning"))

			bySession := runEntityCommand("goal", "get", "Alpha", "approved_by")
			Eventually(bySession).Should(gexec.Exit(0))
			Expect(string(bySession.Out.Contents())).To(ContainSubstring("operator"))

			atSession := runEntityCommand("goal", "get", "Alpha", "approved_at")
			Eventually(atSession).Should(gexec.Exit(0))
			Expect(strings.TrimSpace(string(atSession.Out.Contents()))).NotTo(BeEmpty())
		})

		It("AC1: goal approve --by records the named approver", func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Alpha": todoFrontmatter,
			})
			goalFile := filepath.Join(vaultPath, "Goals", "Alpha.md")

			session := runEntityCommand("goal", "approve", "Alpha", "--by", "alice")
			Eventually(session).Should(gexec.Exit(0))

			Expect(valueOf(readFile(goalFile), "approved_by")).To(Equal("alice"))
		})

		It("AC2: an empty --by is refused and nothing is written", func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Alpha": todoFrontmatter,
			})
			goalFile := filepath.Join(vaultPath, "Goals", "Alpha.md")
			before := sha256OfFile(goalFile)

			session := runEntityCommand("goal", "approve", "Alpha", "--by", "")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("approved_by"))
			Expect(sha256OfFile(goalFile)).To(Equal(before))
		})

		DescribeTable("AC4: a refusal writes nothing and names what was found",
			func(name string, fixture string, wantStderr []string) {
				vaultPath, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
					"Alpha": fixture,
				})
				goalFile := filepath.Join(vaultPath, "Goals", "Alpha.md")
				before := sha256OfFile(goalFile)

				session := runEntityCommand("goal", "approve", name)
				Eventually(session).Should(gexec.Exit(1))

				stderr := string(session.Err.Contents())
				for _, want := range wantStderr {
					Expect(stderr).To(ContainSubstring(want))
				}
				Expect(sha256OfFile(goalFile)).To(Equal(before))
			},
			Entry("planning", "Alpha", planningFrontmatter, []string{"planning", "todo"}),
			Entry("execution", "Alpha", executionFrontmatter, []string{"execution", "todo"}),
			Entry("done", "Alpha", doneFrontmatter, []string{"done", "todo"}),
			Entry("nil phase", "Alpha", noPhaseFrontmatter, []string{"todo"}),
			Entry("approved_by only", "Alpha", approvedByOnlyFrontmatter, []string{"approved_by"}),
			Entry("approved_at only", "Alpha", approvedAtOnlyFrontmatter, []string{"approved_at"}),
			Entry("both approval keys", "Alpha", approvedBothFrontmatter, []string{"approved_by", "approved_at"}),
			Entry("unknown name", "Missing", todoFrontmatter, []string{"Missing"}),
		)

		It("AC4: goal approve preserves every unrelated key", func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Alpha": todoWithUnrelatedKeys,
			})
			goalFile := filepath.Join(vaultPath, "Goals", "Alpha.md")
			before := readFile(goalFile)

			session := runEntityCommand("goal", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(goalFile)
			Expect(valueOf(after, "custom_key")).To(Equal("keep"))
			// Whole-slice equality: a count would prove only that nothing was
			// removed, not that nothing stray was added.
			Expect(withoutApprovalKeys(after)).To(Equal(withoutApprovalKeys(before)))
		})

		It("JSON: --output json carries the goal name and the new phase", func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Alpha": todoFrontmatter,
			})

			session := runEntityCommand("goal", "approve", "Alpha", "--output", "json")
			Eventually(session).Should(gexec.Exit(0))

			var parsed map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
			Expect(parsed["name"]).To(Equal("Alpha"))
			Expect(parsed["phase"]).To(Equal("planning"))
		})

		It("JSON: a refusal with --output json exits non-zero", func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Alpha": planningFrontmatter,
			})

			session := runEntityCommand("goal", "approve", "Alpha", "--output", "json")
			Eventually(session).Should(gexec.Exit(1))
		})

		It("security: a newline in --by cannot introduce a sibling frontmatter key", func() {
			vaultPath, configPath, cleanup = createTempVaultWithGoals(nil, map[string]string{
				"Alpha": todoFrontmatter,
			})
			goalFile := filepath.Join(vaultPath, "Goals", "Alpha.md")

			session := runEntityCommand("goal", "approve", "Alpha", "--by", "line1\nline2")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(goalFile)
			Expect(strings.Count(after, "\napproved_by:")).To(Equal(1))
			Expect(after).NotTo(ContainSubstring("\nline2:"))
		})
	})

	Describe("topic approve", func() {
		var configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		sha256OfFile := func(path string) string {
			data, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			sum := sha256.Sum256(data)
			return fmt.Sprintf("%x", sum)
		}

		readFile := func(path string) string {
			content, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			return string(content)
		}

		valueOf := func(content, key string) string {
			for _, line := range strings.Split(content, "\n") {
				if strings.HasPrefix(line, key+": ") {
					return strings.TrimPrefix(line, key+": ")
				}
			}
			return ""
		}

		approvalKeyPattern := regexp.MustCompile(`^(phase|approved_by|approved_at):`)
		withoutApprovalKeys := func(content string) []string {
			var out []string
			for _, line := range strings.Split(content, "\n") {
				if !approvalKeyPattern.MatchString(line) {
					out = append(out, line)
				}
			}
			return out
		}

		// createTopicVault writes one topic page into a fresh vault and returns the
		// vault path, config path and page path.
		createTopicVault := func(content string) (string, string, string) {
			vp, cp, cl := createTempVaultWithTopics("Topics")
			configPath, cleanup = cp, cl
			Expect(os.MkdirAll(filepath.Join(vp, "Topics"), 0755)).To(Succeed())
			topicFile := filepath.Join(vp, "Topics", "Alpha.md")
			Expect(os.WriteFile(topicFile, []byte(content), 0600)).To(Succeed())
			return vp, cp, topicFile
		}

		todoFrontmatter := `---
page_type: topic
phase: todo
priority: 1
status: next
---
body line
`

		todoWithUnrelatedKeys := `---
custom_key: keep
page_type: topic
phase: todo
priority: 1
status: next
---
body line
`

		planningFrontmatter := `---
page_type: topic
phase: planning
priority: 1
status: next
---
body line
`

		executionFrontmatter := `---
page_type: topic
phase: execution
priority: 1
status: next
---
body line
`

		doneFrontmatter := `---
page_type: topic
phase: done
priority: 1
status: next
---
body line
`

		noPhaseFrontmatter := `---
page_type: topic
priority: 1
status: next
---
body line
`

		approvedByOnlyFrontmatter := `---
approved_by: someone
page_type: topic
phase: todo
priority: 1
status: next
---
body line
`

		approvedAtOnlyFrontmatter := `---
approved_at: 2026-01-01T00:00:00Z
page_type: topic
phase: todo
priority: 1
status: next
---
body line
`

		approvedBothFrontmatter := `---
approved_at: 2026-01-01T00:00:00Z
approved_by: someone
page_type: topic
phase: todo
priority: 1
status: next
---
body line
`

		It("AC1: topic approve records the todo -> planning transition and its record", func() {
			_, _, topicFile := createTopicVault(todoFrontmatter)

			before := time.Now().UTC()
			session := runEntityCommand("topic", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring("Alpha"))

			after := readFile(topicFile)
			Expect(valueOf(after, "phase")).To(Equal("planning"))
			Expect(valueOf(after, "approved_by")).To(Equal("operator"))

			approvedAt := strings.Trim(valueOf(after, "approved_at"), `"`)
			parsed, err := time.Parse(time.RFC3339, approvedAt)
			Expect(err).NotTo(HaveOccurred(), "approved_at %q is not RFC3339", approvedAt)
			Expect(parsed).To(BeTemporally(">=", before))
			Expect(parsed).To(BeTemporally("<=", before.Add(60*time.Second)))

			phaseSession := runEntityCommand("topic", "get", "Alpha", "phase")
			Eventually(phaseSession).Should(gexec.Exit(0))
			Expect(string(phaseSession.Out.Contents())).To(ContainSubstring("planning"))

			bySession := runEntityCommand("topic", "get", "Alpha", "approved_by")
			Eventually(bySession).Should(gexec.Exit(0))
			Expect(string(bySession.Out.Contents())).To(ContainSubstring("operator"))

			atSession := runEntityCommand("topic", "get", "Alpha", "approved_at")
			Eventually(atSession).Should(gexec.Exit(0))
			Expect(strings.TrimSpace(string(atSession.Out.Contents()))).NotTo(BeEmpty())
		})

		It("topic set flag --by operator sets the flag and running", func() {
			_, _, topicFile := createTopicVault(todoFrontmatter)

			session := runEntityCommand("topic", "set", "Alpha", "flag", "true", "--by", "operator")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(topicFile)
			Expect(valueOf(after, "flag")).To(Equal("true"))
			Expect(valueOf(after, "flag_set_by")).To(Equal("operator"))
			Expect(valueOf(after, "running")).To(Equal("true"))
		})

		It("topic set flag without --by records unknown and leaves running unset", func() {
			_, _, topicFile := createTopicVault(todoFrontmatter)

			session := runEntityCommand("topic", "set", "Alpha", "flag", "true")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(topicFile)
			Expect(valueOf(after, "flag_set_by")).To(Equal("unknown"))
			Expect(string(after)).NotTo(ContainSubstring("running:"))
		})

		It("AC1: topic approve --by records the named approver", func() {
			_, _, topicFile := createTopicVault(todoFrontmatter)

			session := runEntityCommand("topic", "approve", "Alpha", "--by", "alice")
			Eventually(session).Should(gexec.Exit(0))

			Expect(valueOf(readFile(topicFile), "approved_by")).To(Equal("alice"))
		})

		It("AC2: an empty --by is refused and nothing is written", func() {
			_, _, topicFile := createTopicVault(todoFrontmatter)
			before := sha256OfFile(topicFile)

			session := runEntityCommand("topic", "approve", "Alpha", "--by", "")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("approved_by"))
			Expect(sha256OfFile(topicFile)).To(Equal(before))
		})

		DescribeTable("AC4: a refusal writes nothing and names what was found",
			func(name string, fixture string, wantStderr []string) {
				_, _, topicFile := createTopicVault(fixture)
				before := sha256OfFile(topicFile)

				session := runEntityCommand("topic", "approve", name)
				Eventually(session).Should(gexec.Exit(1))

				stderr := string(session.Err.Contents())
				for _, want := range wantStderr {
					Expect(stderr).To(ContainSubstring(want))
				}
				Expect(sha256OfFile(topicFile)).To(Equal(before))
			},
			Entry("planning", "Alpha", planningFrontmatter, []string{"planning", "todo"}),
			Entry("execution", "Alpha", executionFrontmatter, []string{"execution", "todo"}),
			Entry("done", "Alpha", doneFrontmatter, []string{"done", "todo"}),
			Entry("nil phase", "Alpha", noPhaseFrontmatter, []string{"todo"}),
			Entry("approved_by only", "Alpha", approvedByOnlyFrontmatter, []string{"approved_by"}),
			Entry("approved_at only", "Alpha", approvedAtOnlyFrontmatter, []string{"approved_at"}),
			Entry("both approval keys", "Alpha", approvedBothFrontmatter, []string{"approved_by", "approved_at"}),
			Entry("unknown name", "Missing", todoFrontmatter, []string{"Missing"}),
		)

		It("AC4: topic approve preserves every unrelated key", func() {
			_, _, topicFile := createTopicVault(todoWithUnrelatedKeys)
			before := readFile(topicFile)

			session := runEntityCommand("topic", "approve", "Alpha")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(topicFile)
			Expect(valueOf(after, "custom_key")).To(Equal("keep"))
			Expect(withoutApprovalKeys(after)).To(Equal(withoutApprovalKeys(before)))
		})

		It("JSON: --output json carries the topic name and the new phase", func() {
			createTopicVault(todoFrontmatter)

			session := runEntityCommand("topic", "approve", "Alpha", "--output", "json")
			Eventually(session).Should(gexec.Exit(0))

			var parsed map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
			Expect(parsed["name"]).To(Equal("Alpha"))
			Expect(parsed["phase"]).To(Equal("planning"))
		})

		It("JSON: a refusal with --output json exits non-zero", func() {
			createTopicVault(planningFrontmatter)

			session := runEntityCommand("topic", "approve", "Alpha", "--output", "json")
			Eventually(session).Should(gexec.Exit(1))
		})

		It("security: a newline in --by cannot introduce a sibling frontmatter key", func() {
			_, _, topicFile := createTopicVault(todoFrontmatter)

			session := runEntityCommand("topic", "approve", "Alpha", "--by", "line1\nline2")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(topicFile)
			Expect(strings.Count(after, "\napproved_by:")).To(Equal(1))
			Expect(after).NotTo(ContainSubstring("\nline2:"))
		})
	})

	Describe("task answer", func() {
		var vaultPath, configPath string
		var cleanup func()

		AfterEach(func() {
			cleanup()
		})

		runEntityCommand := func(args ...string) *gexec.Session {
			fullArgs := append(
				[]string{"--config", configPath, "--vault", "test"},
				args...,
			)
			session, err := gexec.Start(exec.Command(binPath, fullArgs...), GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			return session
		}

		readFile := func(path string) string {
			content, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			return string(content)
		}

		sha256OfFile := func(path string) string {
			data, err := os.ReadFile(path) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			sum := sha256.Sum256(data)
			return fmt.Sprintf("%x", sum)
		}

		// changedLineIndices returns the positions at which before and after
		// differ; it fails when the line counts differ, so an added or removed
		// line is caught rather than silently compared.
		changedLineIndices := func(before, after string) []int {
			beforeLines := strings.Split(before, "\n")
			afterLines := strings.Split(after, "\n")
			Expect(afterLines).To(HaveLen(len(beforeLines)))
			var changed []int
			for i := range beforeLines {
				if beforeLines[i] != afterLines[i] {
					changed = append(changed, i)
				}
			}
			return changed
		}

		const taskWithQuestions = `---
page_type: task
status: next
task_identifier: 11111111-1111-4111-8111-111111111111
---
# Summary

Body.

# Open Questions

- Which database?
- How long is the window?
- Who owns the rollout?

# Progress

- 2026-01-01 started
`

		const taskWithoutQuestions = `---
page_type: task
status: next
task_identifier: 22222222-2222-4222-8222-222222222222
---
# Summary

Body.
`

		It("records an answer on the named line and leaves every other line untouched", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": taskWithQuestions,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := readFile(taskFile)

			session := runEntityCommand("task", "answer", "Alpha", "--answer", "2=One minute")
			Eventually(session).Should(gexec.Exit(0))

			after := readFile(taskFile)
			Expect(after).To(ContainSubstring("- How long is the window? → **One minute**"))
			Expect(changedLineIndices(before, after)).To(HaveLen(1))
		})

		It("preserves a numbered list marker", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": "---\npage_type: task\nstatus: next\n---\n# Open Questions\n\n1. Alpha?\n2. Beta?\n",
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			session := runEntityCommand("task", "answer", "Alpha", "--answer", "2=Yes")
			Eventually(session).Should(gexec.Exit(0))

			Expect(readFile(taskFile)).To(ContainSubstring("2. Beta? → **Yes**"))
		})

		It("replaces an existing answer when re-run", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": taskWithQuestions,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")

			first := runEntityCommand("task", "answer", "Alpha", "--answer", "2=First")
			Eventually(first).Should(gexec.Exit(0))

			second := runEntityCommand("task", "answer", "Alpha", "--answer", "2=Second")
			Eventually(second).Should(gexec.Exit(0))

			after := readFile(taskFile)
			Expect(strings.Count(after, " → **")).To(Equal(1))
			Expect(after).To(ContainSubstring("- How long is the window? → **Second**"))
		})

		It("refuses an index that names no item and writes nothing", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": taskWithQuestions,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "answer", "Alpha", "--answer", "9=nowhere")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("9"))
			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("refuses answers for a task with no Open Questions section", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": taskWithoutQuestions,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			session := runEntityCommand("task", "answer", "Alpha", "--answer", "1=x")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("Alpha"))
			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("requires at least one --answer", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": taskWithQuestions,
			})

			session := runEntityCommand("task", "answer", "Alpha")
			Eventually(session).Should(gexec.Exit(1))
			Expect(string(session.Err.Contents())).To(ContainSubstring("--answer"))
		})

		It("rejects a malformed --answer naming the offending value", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": taskWithQuestions,
			})
			taskFile := filepath.Join(vaultPath, "Tasks", "Alpha.md")
			before := sha256OfFile(taskFile)

			for _, bad := range []string{"noequals", "x=text", "1="} {
				session := runEntityCommand("task", "answer", "Alpha", "--answer", bad)
				Eventually(session).Should(gexec.Exit(1))
				Expect(string(session.Err.Contents())).To(ContainSubstring(bad))
			}
			Expect(sha256OfFile(taskFile)).To(Equal(before))
		})

		It("prints a JSON result under --output json", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": taskWithQuestions,
			})

			session := runEntityCommand(
				"--output", "json",
				"task", "answer", "Alpha", "--answer", "1=Postgres",
			)
			Eventually(session).Should(gexec.Exit(0))

			var result map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &result)).To(Succeed())
			Expect(result["success"]).To(Equal(true))
		})

		It("emits open_questions as [] for a task without the section", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": taskWithoutQuestions,
			})

			session := runEntityCommand("--output", "json", "task", "show", "Alpha")
			Eventually(session).Should(gexec.Exit(0))

			var raw map[string]json.RawMessage
			Expect(json.Unmarshal(session.Out.Contents(), &raw)).To(Succeed())
			Expect(raw).To(HaveKey("open_questions"))
			Expect(strings.TrimSpace(string(raw["open_questions"]))).To(Equal("[]"))
		})

		It("emits the questions in section order", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": taskWithQuestions,
			})

			session := runEntityCommand("--output", "json", "task", "show", "Alpha")
			Eventually(session).Should(gexec.Exit(0))

			var detail struct {
				OpenQuestions []struct {
					Index int    `json:"index"`
					Text  string `json:"text"`
				} `json:"open_questions"`
			}
			Expect(json.Unmarshal(session.Out.Contents(), &detail)).To(Succeed())
			Expect(detail.OpenQuestions).To(HaveLen(3))
			Expect(detail.OpenQuestions[0].Index).To(Equal(1))
			Expect(detail.OpenQuestions[0].Text).To(Equal("Which database?"))
			Expect(detail.OpenQuestions[1].Text).To(Equal("How long is the window?"))
			Expect(detail.OpenQuestions[2].Text).To(Equal("Who owns the rollout?"))
		})

		It("registers the verb and prints its own help", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"Alpha": taskWithQuestions,
			})
			Expect(vaultPath).NotTo(BeEmpty())

			session := runEntityCommand("task", "answer", "--help")
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(ContainSubstring("--answer"))
		})
	})

	Describe("vault-cli defer", func() {
		var vaultPath, configPath string
		var cleanup func()

		Context("when task exists", func() {
			BeforeEach(func() {
				vaultPath, configPath, cleanup = createTempVault(map[string]string{
					"my-task": `---
status: todo
priority: 2
---
# My Task
This is my task.
`,
				})
			})

			AfterEach(func() {
				cleanup()
			})

			It("exits 0 and adds defer_date", func() {
				cmd := exec.Command(
					binPath,
					"--config",
					configPath,
					"--vault",
					"test",
					"task",
					"defer",
					"my-task",
					"+7d",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				// Verify file was updated with defer_date
				taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
				content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				Expect(string(content)).To(ContainSubstring("defer_date:"))
			})
		})

		It("defaults to +1d when no date argument provided", func() {
			vaultPath, configPath, cleanup = createTempVault(map[string]string{
				"my-task": `---
status: todo
priority: 2
---
# My Task
This is my task.
`,
			})
			defer cleanup()
			cmd := exec.Command(
				binPath,
				"--config",
				configPath,
				"--vault",
				"test",
				"task",
				"defer",
				"my-task",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			// Verify file was updated with defer_date
			taskPath := filepath.Join(vaultPath, "Tasks", "my-task.md")
			content, err := os.ReadFile(taskPath) //#nosec G304 -- test file
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("defer_date:"))
		})

		Context("with invalid date format", func() {
			BeforeEach(func() {
				vaultPath, configPath, cleanup = createTempVault(map[string]string{
					"my-task": `---
status: todo
priority: 2
---
# My Task
`,
				})
			})

			AfterEach(func() {
				cleanup()
			})

			It("exits 1", func() {
				cmd := exec.Command(
					binPath,
					"--config",
					configPath,
					"--vault",
					"test",
					"task",
					"defer",
					"my-task",
					"invalid-date",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(1))
			})
		})

	})

	Describe("vault-cli resolve", func() {
		var configPath string
		var cleanup func()

		Context("with task and goal present", func() {
			BeforeEach(func() {
				_, configPath, cleanup = createTempVaultWithGoals(
					map[string]string{
						"my-task": `---
status: todo
priority: 2
---
# My Task
`,
					},
					map[string]string{
						"my-goal": `---
status: todo
page_type: goal
---
# My Goal
`,
					},
				)
			})

			AfterEach(func() {
				cleanup()
			})

			It("returns task match as JSON", func() {
				cmd := exec.Command(
					binPath,
					"--config", configPath,
					"--vault", "test",
					"resolve", "my-task",
					"--output", "json",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				var result map[string]any
				Expect(json.Unmarshal(session.Out.Contents(), &result)).To(Succeed())
				Expect(result).To(HaveKeyWithValue("type", "task"))
				Expect(result).To(HaveKeyWithValue("name", "my-task"))
				Expect(result).To(HaveKeyWithValue("found", true))
			})

			It("returns goal match as JSON", func() {
				cmd := exec.Command(
					binPath,
					"--config", configPath,
					"--vault", "test",
					"resolve", "my-goal",
					"--output", "json",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				var result map[string]any
				Expect(json.Unmarshal(session.Out.Contents(), &result)).To(Succeed())
				Expect(result).To(HaveKeyWithValue("type", "goal"))
				Expect(result).To(HaveKeyWithValue("name", "my-goal"))
				Expect(result).To(HaveKeyWithValue("found", true))
			})

			It("returns not found for unknown name", func() {
				cmd := exec.Command(
					binPath,
					"--config", configPath,
					"--vault", "test",
					"resolve", "nonexistent",
					"--output", "json",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				var result map[string]any
				Expect(json.Unmarshal(session.Out.Contents(), &result)).To(Succeed())
				Expect(result).To(HaveKeyWithValue("type", ""))
				Expect(result).To(HaveKeyWithValue("name", "nonexistent"))
				Expect(result).To(HaveKeyWithValue("found", false))
				// Verify empty-string type and false are serialized (not omitempty)
				raw := string(session.Out.Contents())
				Expect(raw).To(ContainSubstring(`"type": ""`))
				Expect(raw).To(ContainSubstring(`"found": false`))
			})

			It("task-first priority when name matches both", func() {
				_, configPath2, cleanup2 := createTempVaultWithGoals(
					map[string]string{
						"collision": `---
status: todo
priority: 1
---
# Collision Task
`,
					},
					map[string]string{
						"collision": `---
status: todo
page_type: goal
---
# Collision Goal
`,
					},
				)
				defer cleanup2()

				cmd := exec.Command(
					binPath,
					"--config", configPath2,
					"--vault", "test",
					"resolve", "collision",
					"--output", "json",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				var result map[string]any
				Expect(json.Unmarshal(session.Out.Contents(), &result)).To(Succeed())
				Expect(result).To(HaveKeyWithValue("type", "task"))
				Expect(result).To(HaveKeyWithValue("found", true))
			})
		})

		Context("multi-vault fall-through", func() {
			It("resolves a task found in one vault even when the other misses", func() {
				_, _, configPath, cleanup := createTwoTempVaults(
					map[string]string{
						"my-task": `---
status: todo
priority: 2
---
# My Task
`,
					},
					nil,
					nil,
					nil,
				)
				defer cleanup()

				cmd := exec.Command(
					binPath,
					"--config", configPath,
					"resolve", "my-task",
					"--output", "json",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				var result map[string]any
				Expect(json.Unmarshal(session.Out.Contents(), &result)).To(Succeed())
				Expect(result).To(HaveKeyWithValue("type", "task"))
				Expect(result).To(HaveKeyWithValue("name", "my-task"))
				Expect(result).To(HaveKeyWithValue("found", true))
				Expect(strings.Count(string(session.Out.Contents()), `"found"`)).To(Equal(1))
			})

			It("resolves a goal found in one vault even when the other misses", func() {
				_, _, configPath, cleanup := createTwoTempVaults(
					nil,
					nil,
					nil,
					map[string]string{
						"my-goal": `---
status: todo
page_type: goal
---
# My Goal
`,
					},
				)
				defer cleanup()

				cmd := exec.Command(
					binPath,
					"--config", configPath,
					"resolve", "my-goal",
					"--output", "json",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				var result map[string]any
				Expect(json.Unmarshal(session.Out.Contents(), &result)).To(Succeed())
				Expect(result).To(HaveKeyWithValue("type", "goal"))
				Expect(result).To(HaveKeyWithValue("name", "my-goal"))
				Expect(result).To(HaveKeyWithValue("found", true))
				Expect(strings.Count(string(session.Out.Contents()), `"found"`)).To(Equal(1))
			})

			It("returns a single found:false JSON after both vaults miss", func() {
				_, _, configPath, cleanup := createTwoTempVaults(nil, nil, nil, nil)
				defer cleanup()

				cmd := exec.Command(
					binPath,
					"--config", configPath,
					"resolve", "nonexistent",
					"--output", "json",
				)
				session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
				Expect(err).NotTo(HaveOccurred())
				Eventually(session).Should(gexec.Exit(0))

				var result map[string]any
				Expect(json.Unmarshal(session.Out.Contents(), &result)).To(Succeed())
				Expect(result).To(HaveKeyWithValue("type", ""))
				Expect(result).To(HaveKeyWithValue("name", "nonexistent"))
				Expect(result).To(HaveKeyWithValue("found", false))
				raw := string(session.Out.Contents())
				Expect(raw).To(ContainSubstring(`"type": ""`))
				Expect(raw).To(ContainSubstring(`"found": false`))
				Expect(strings.Count(raw, `"found"`)).To(Equal(1))
				Expect(raw).NotTo(ContainSubstring("not found in any vault"))
				Expect(string(session.Err.Contents())).NotTo(ContainSubstring("not found in any vault"))
			})
		})
	})

	Describe("vault-cli task assignee clear escalation", func() {
		It("task set assignee empty exits 0 and reports the failure when the broker is unreachable", func() {
			vaultPath, configPath, cleanup := createTempVaultWithBrokers("127.0.0.1:1", "master")
			defer cleanup()

			taskPath := filepath.Join(vaultPath, "Tasks", "Park Me.md")
			Expect(os.WriteFile(taskPath, []byte(
				"---\nstatus: in_progress\nassignee: alice\ntask_identifier: 0f6a3a0e-0000-4000-8000-000000000001\n---\n",
			), 0600)).To(Succeed())

			cmd := exec.Command(binPath, "--config", configPath, "task", "set", "Park Me", "assignee", "")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session, 30*time.Second).Should(gexec.Exit(0))

			Expect(string(session.Out.Contents())).To(Equal("✅ Set assignee= on: Park Me\n"))
			Expect(string(session.Err.Contents())).
				To(ContainSubstring("publish agent-escalation notification for task"))
			Expect(string(session.Err.Contents())).
				To(ContainSubstring("escalated by alice failed:"))

			content, err := os.ReadFile(taskPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).NotTo(ContainSubstring("alice"))
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
		})

		It("task clear assignee exits 0 with unchanged output when no broker is configured", func() {
			vaultPath, configPath, cleanup := createTempVault(map[string]string{
				"Park Me": "---\nstatus: in_progress\nassignee: alice\n---\n",
			})
			defer cleanup()

			taskPath := filepath.Join(vaultPath, "Tasks", "Park Me.md")

			cmd := exec.Command(binPath, "--config", configPath, "task", "clear", "Park Me", "assignee")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session, 10*time.Second).Should(gexec.Exit(0))

			Expect(string(session.Out.Contents())).To(Equal("✅ Cleared assignee on: Park Me\n"))
			Expect(session.Err.Contents()).To(BeEmpty())

			content, err := os.ReadFile(taskPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).NotTo(ContainSubstring("assignee"))
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
		})
	})

	Describe("vault-cli topic command family", func() {
		It("topic --help lists exactly the fourteen leaves", func() {
			cmd := exec.Command(binPath, "topic", "--help")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			leaves := helpLeafNames(string(session.Out.Contents()))
			Expect(leaves).NotTo(BeEmpty())
			Expect(leaves).To(HaveLen(14))
			Expect(leaves).To(ConsistOf(
				"add", "approve", "clear", "complete", "counts", "defer", "get", "lint",
				"list", "remove", "search", "set", "show", "work-on",
			))
		})

		It("topic --help leaf set equals the goal --help leaf set", func() {
			topicCmd := exec.Command(binPath, "topic", "--help")
			topicSession, err := gexec.Start(topicCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(topicSession).Should(gexec.Exit(0))

			goalCmd := exec.Command(binPath, "goal", "--help")
			goalSession, err := gexec.Start(goalCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(goalSession).Should(gexec.Exit(0))

			topicLeaves := helpLeafNames(string(topicSession.Out.Contents()))
			goalLeaves := helpLeafNames(string(goalSession.Out.Contents()))

			// Non-empty on both sides first: two empty sets would otherwise satisfy
			// an equality check if the help format ever changed.
			Expect(topicLeaves).NotTo(BeEmpty())
			Expect(goalLeaves).NotTo(BeEmpty())

			topicSorted := append([]string(nil), topicLeaves...)
			goalSorted := append([]string(nil), goalLeaves...)
			sort.Strings(topicSorted)
			sort.Strings(goalSorted)
			Expect(topicSorted).To(Equal(goalSorted))
		})

		It("topic --help contains none of the eleven goal slash-command names", func() {
			cmd := exec.Command(binPath, "topic", "--help")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			out := string(session.Out.Contents())
			for _, name := range []string{
				"plan-goal", "execute-goal", "verify-goal", "audit-goal",
				"create-goal", "update-goal", "goal-status", "launch-goal",
				"work-on-goal", "complete-goal", "defer-goal",
			} {
				Expect(out).NotTo(ContainSubstring(name), "topic help must not mention %s", name)
			}
		})

		It("topic show emits phase at .fields.phase, equal to what goal show emits", func() {
			_, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"With Phase": "---\nstatus: in_progress\nphase: planning\n---\n# With Phase\n",
				},
				map[string]string{
					"With Phase": "---\nstatus: in_progress\nphase: planning\n---\n# With Phase\n",
				},
			)
			defer cleanup()

			topicPhase := showPhaseField(configPath, "topic", "With Phase")
			goalPhase := showPhaseField(configPath, "goal", "With Phase")

			Expect(topicPhase).To(Equal("planning"))
			Expect(topicPhase).To(Equal(goalPhase))
		})

		It("topic show omits the phase key entirely when the page carries none", func() {
			_, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Without Phase": "---\nstatus: in_progress\n---\n# Without Phase\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "show", "Without Phase", "--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			var parsed map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
			fields, ok := parsed["fields"].(map[string]any)
			Expect(ok).To(BeTrue())
			// Anchor on a key that IS present so the negative check cannot pass on
			// empty output.
			Expect(fields).To(HaveKey("status"))
			_, present := fields["phase"]
			Expect(present).To(BeFalse())
		})

		It("topic get prints an empty line and exits 0 for an absent phase", func() {
			_, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Without Phase": "---\nstatus: in_progress\n---\n",
					"With Phase":    "---\nstatus: in_progress\nphase: planning\n---\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "get", "Without Phase", "phase",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(Equal("\n"))
		})

		It("topic get prints the on-disk phase value and exits 0 when the page carries one", func() {
			_, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"With Phase": "---\nstatus: in_progress\nphase: planning\n---\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "get", "With Phase", "phase",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(Equal("planning\n"))
		})

		It("topic set writes a canonical phase to the page on disk and topic show surfaces it", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Phase Target": "---\nstatus: in_progress\n---\n# Phase Target\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "set", "Phase Target", "phase", "execution",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Topics", "Phase Target.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("phase: execution"))

			Expect(showPhaseField(configPath, "topic", "Phase Target")).To(Equal("execution"))
		})

		It("topic set accepts ai_review and writes it to the page on disk", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Phase Target": "---\nstatus: in_progress\n---\n# Phase Target\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "set", "Phase Target", "phase", "ai_review",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Topics", "Phase Target.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("phase: ai_review"))

			Expect(showPhaseField(configPath, "topic", "Phase Target")).To(Equal("ai_review"))
		})

		It("topic set accepts human_review and writes it to the page on disk", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Phase Target": "---\nstatus: in_progress\n---\n# Phase Target\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "set", "Phase Target", "phase", "human_review",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Topics", "Phase Target.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("phase: human_review"))

			Expect(showPhaseField(configPath, "topic", "Phase Target")).To(Equal("human_review"))
		})

		It("topic set refuses a non-canonical phase with the validator's wording and leaves the page byte-identical", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Phase Target": "---\nstatus: in_progress\n---\n# Phase Target\n",
				},
				nil,
			)
			defer cleanup()

			sha256OfFile := func(path string) string {
				data, err := os.ReadFile(path)
				Expect(err).NotTo(HaveOccurred())
				sum := sha256.Sum256(data)
				return fmt.Sprintf("%x", sum)
			}

			topicPath := filepath.Join(vaultPath, "Topics", "Phase Target.md")
			before := sha256OfFile(topicPath)

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "set", "Phase Target", "phase", "bogus",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))

			stderr := string(session.Err.Contents())
			Expect(stderr).To(ContainSubstring("unknown topic phase 'bogus'"))
			for _, valid := range []string{
				"todo", "planning", "execution", "ai_review", "human_review", "done",
			} {
				Expect(stderr).To(ContainSubstring(valid))
			}
			Expect(sha256OfFile(topicPath)).To(Equal(before))
		})

		It("topic set refuses in_progress as a phase and names the six accepted values", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Phase Target": "---\nstatus: in_progress\n---\n# Phase Target\n",
				},
				nil,
			)
			defer cleanup()

			sha256OfFile := func(path string) string {
				data, err := os.ReadFile(path)
				Expect(err).NotTo(HaveOccurred())
				sum := sha256.Sum256(data)
				return fmt.Sprintf("%x", sum)
			}

			topicPath := filepath.Join(vaultPath, "Topics", "Phase Target.md")
			before := sha256OfFile(topicPath)

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "set", "Phase Target", "phase", "in_progress",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))

			stderr := string(session.Err.Contents())
			Expect(stderr).To(ContainSubstring("unknown topic phase 'in_progress'"))
			for _, valid := range []string{
				"todo", "planning", "execution", "ai_review", "human_review", "done",
			} {
				Expect(stderr).To(ContainSubstring(valid))
			}
			Expect(sha256OfFile(topicPath)).To(Equal(before))
		})

		It("topic set with an empty phase value removes the phase line from the page", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Phase Target": "---\nstatus: in_progress\nphase: execution\n---\n# Phase Target\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "set", "Phase Target", "phase", "",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Topics", "Phase Target.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).NotTo(ContainSubstring("phase:"))

			showCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "show", "Phase Target", "--output", "json",
			)
			showSession, err := gexec.Start(showCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(showSession).Should(gexec.Exit(0))

			var parsed map[string]any
			Expect(json.Unmarshal(showSession.Out.Contents(), &parsed)).To(Succeed())
			fields, ok := parsed["fields"].(map[string]any)
			Expect(ok).To(BeTrue())
			// Anchor on a key that IS present so the negative check cannot pass on
			// empty output.
			Expect(fields).To(HaveKey("status"))
			_, present := fields["phase"]
			Expect(present).To(BeFalse())
		})

		It("topic set on an unrelated key leaves a page with no phase line without inventing a phase", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"No Phase": "---\nstatus: backlog\n---\n# No Phase\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "set", "No Phase", "assignee", "alice",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Topics", "No Phase.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).NotTo(ContainSubstring("phase:"))
			Expect(string(content)).To(ContainSubstring("assignee: alice"))
		})

		It("topic lint reports no phase mismatch for a consistent pair and one for an inconsistent pair", func() {
			_, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Phase Target": "---\nstatus: in_progress\nphase: execution\n---\n# Phase Target\n",
				},
				nil,
			)
			defer cleanup()

			cleanCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test", "topic", "lint",
			)
			cleanSession, err := gexec.Start(cleanCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(cleanSession).Should(gexec.Exit(0))
			Expect(string(cleanSession.Out.Contents())).NotTo(ContainSubstring("STATUS_PHASE_MISMATCH"))

			setCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "set", "Phase Target", "phase", "done",
			)
			setSession, err := gexec.Start(setCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(setSession).Should(gexec.Exit(0))

			badCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test", "topic", "lint",
			)
			badSession, err := gexec.Start(badCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(badSession).Should(gexec.Exit(1))

			out := string(badSession.Out.Contents())
			Expect(out).To(ContainSubstring("STATUS_PHASE_MISMATCH"))
			Expect(out).To(ContainSubstring("Phase Target.md"))
		})

		It("topic set, get and clear round-trip a frontmatter key on disk", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Round Trip": "---\nstatus: in_progress\n---\n# Round Trip\n",
				},
				nil,
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "Round Trip.md")

			setCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "set", "Round Trip", "owner", "alice",
			)
			setSession, err := gexec.Start(setCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(setSession).Should(gexec.Exit(0))

			content, err := os.ReadFile(topicPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("owner: alice"))

			getCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "get", "Round Trip", "owner",
			)
			getSession, err := gexec.Start(getCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(getSession).Should(gexec.Exit(0))
			Expect(string(getSession.Out.Contents())).To(Equal("alice\n"))

			clearCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "clear", "Round Trip", "owner",
			)
			clearSession, err := gexec.Start(clearCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(clearSession).Should(gexec.Exit(0))

			cleared, err := os.ReadFile(topicPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(cleared)).NotTo(ContainSubstring("owner"))
			Expect(string(cleared)).To(ContainSubstring("status: in_progress"))
		})

		It("topic add and topic remove round-trip a list field on disk", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Round Trip": "---\nstatus: in_progress\n---\n# Round Trip\n",
				},
				nil,
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "Round Trip.md")

			addAlpha := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "add", "Round Trip", "tags", "alpha",
			)
			addAlphaSession, err := gexec.Start(addAlpha, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(addAlphaSession).Should(gexec.Exit(0))

			afterFirst := countTagEntries(topicPath)

			addBeta := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "add", "Round Trip", "tags", "beta",
			)
			addBetaSession, err := gexec.Start(addBeta, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(addBetaSession).Should(gexec.Exit(0))

			afterSecond := countTagEntries(topicPath)
			Expect(afterSecond).To(Equal(afterFirst + 1))

			removeCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "remove", "Round Trip", "tags", "alpha",
			)
			removeSession, err := gexec.Start(removeCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(removeSession).Should(gexec.Exit(0))

			afterRemove := countTagEntries(topicPath)
			Expect(afterRemove).To(Equal(afterSecond - 1))
		})

		It("topic complete moves the status to completed and is a no-op on a second complete", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Round Trip": "---\nstatus: in_progress\n---\n# Round Trip\n" +
						"# Success Criteria\n- [x] done\n# Completion Gate\n- [x] gated\n",
				},
				nil,
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "Round Trip.md")

			sha256OfFile := func(path string) string {
				data, err := os.ReadFile(path) //#nosec G304 -- test file
				Expect(err).NotTo(HaveOccurred())
				return fmt.Sprintf("%x", sha256.Sum256(data))
			}

			completeCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "complete", "Round Trip",
			)
			completeSession, err := gexec.Start(completeCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(completeSession).Should(gexec.Exit(0))

			completed, err := os.ReadFile(topicPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(completed)).To(ContainSubstring("status: completed"))

			beforeSecond := sha256OfFile(topicPath)

			secondCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "complete", "Round Trip",
			)
			secondSession, err := gexec.Start(secondCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(secondSession).Should(gexec.Exit(0))

			Expect(sha256OfFile(topicPath)).To(Equal(beforeSecond))
		})

		It("topic defer writes defer_date for a relative and an absolute date", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Round Trip": "---\nstatus: in_progress\n---\n# Round Trip\n",
				},
				nil,
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "Round Trip.md")

			relativeCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "defer", "Round Trip", "+7d",
			)
			relativeSession, err := gexec.Start(relativeCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(relativeSession).Should(gexec.Exit(0))

			// The run date is not pinnable in a subprocess, so the expected date is
			// computed here rather than asserted as a literal. The basis is the
			// process's LOCAL calendar date, which is what the CLI resolves: it reads
			// the clock through the injected libtime.CurrentDateTime and takes the
			// calendar date in that time's own location (libtime.ToDate). The parent
			// and the spawned binary share a zone because the child inherits TZ and
			// the suite no longer assigns time.Local. The value is stored as a quoted
			// YAML string, hence the quotes in the substring.
			expectedRelative := time.Now().AddDate(0, 0, 7).Format("2006-01-02")
			// The UTC-basis date is the WRONG answer, not an alternative one. When the
			// two calendar dates differ, this is the assertion that tells a local-basis
			// resolution apart from a UTC-basis one — so it must fail if the CLI is
			// ever moved onto the UTC basis.
			wrongBasisDate := time.Now().UTC().AddDate(0, 0, 7).Format("2006-01-02")
			relative, err := os.ReadFile(topicPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(relative)).To(ContainSubstring(`defer_date: "` + expectedRelative + `"`))
			if wrongBasisDate != expectedRelative {
				Expect(string(relative)).NotTo(ContainSubstring(`defer_date: "` + wrongBasisDate + `"`))
			}

			absoluteCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "defer", "Round Trip", "2027-03-19",
			)
			absoluteSession, err := gexec.Start(absoluteCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(absoluteSession).Should(gexec.Exit(0))

			absolute, err := os.ReadFile(topicPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(absolute)).To(ContainSubstring("2027-03-19"))
		})

		It("topic defer refuses a past date and leaves the page byte-identical", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Round Trip": "---\nstatus: in_progress\n---\n# Round Trip\n",
				},
				nil,
			)
			defer cleanup()

			topicPath := filepath.Join(vaultPath, "Topics", "Round Trip.md")

			before, err := os.ReadFile(topicPath)
			Expect(err).NotTo(HaveOccurred())

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "defer", "Round Trip", "2000-01-01",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))

			after, err := os.ReadFile(topicPath)
			Expect(err).NotTo(HaveOccurred())
			Expect(after).To(Equal(before))
		})

		It("topic lint reports a seeded duplicate key and passes a clean page", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Dupe":  "---\nstatus: in_progress\nstatus: in_progress\n---\n# Dupe\n",
					"Clean": "---\nstatus: in_progress\n---\n# Clean\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(binPath, "--config", configPath, "--vault", "test", "topic", "lint")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))

			out := string(session.Out.Contents())
			Expect(out).To(ContainSubstring("Dupe.md"))
			Expect(out).To(ContainSubstring("DUPLICATE_KEY"))
			Expect(out).NotTo(ContainSubstring("Clean.md"))

			Expect(os.Remove(filepath.Join(vaultPath, "Topics", "Dupe.md"))).To(Succeed())

			cleanCmd := exec.Command(binPath, "--config", configPath, "--vault", "test", "topic", "lint")
			cleanSession, err := gexec.Start(cleanCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(cleanSession).Should(gexec.Exit(0))
			Expect(string(cleanSession.Out.Contents())).To(ContainSubstring("No lint issues found"))
		})

		It("topic search reaches the semantic search operation under a PATH that cannot resolve semantic-search-mcp", func() {
			_, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Attention Routing": "---\nstatus: in_progress\n---\nattention routing marker\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "search", "attention routing",
			)
			// Run the command with an environment whose PATH cannot resolve
			// semantic-search-mcp. The inherited PATH is removed rather than
			// shadowed, so exactly one PATH reaches the child and the lookup fails
			// deterministically on every host — the container and a developer
			// machine alike.
			env := make([]string, 0, len(os.Environ())+1)
			for _, entry := range os.Environ() {
				if strings.HasPrefix(entry, "PATH=") {
					continue
				}
				env = append(env, entry)
			}
			cmd.Env = append(env, "PATH=/usr/bin:/bin")
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())

			// The child runs with a PATH that cannot resolve semantic-search-mcp, so
			// exec.LookPath fails on every host — the container and a developer
			// machine alike — and this spec no longer depends on where the binary
			// happens to be installed. The failure names the missing binary, which
			// is what proves the invocation reached the search operation rather than
			// stopping at the CLI layer.
			Eventually(session).Should(gexec.Exit(1))

			combined := string(session.Out.Contents()) + string(session.Err.Contents())
			Expect(combined).To(ContainSubstring("semantic-search-mcp not found on PATH"))

			Expect(string(session.Out.Contents())).NotTo(ContainSubstring("unknown command"))
			Expect(string(session.Err.Contents())).NotTo(ContainSubstring("unknown command"))
		})

		It("topic list returns exactly the pages on disk in the configured directory", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Attention Routing": "---\nstatus: in_progress\n---\n",
					"Second Topic":      "---\nstatus: backlog\n---\n",
				},
				nil,
			)
			defer cleanup()

			topicsDirPath := filepath.Join(vaultPath, "Topics")
			Expect(os.WriteFile(
				filepath.Join(topicsDirPath, "notes.txt"), []byte("not a page"), 0600,
			)).To(Succeed())
			Expect(os.MkdirAll(filepath.Join(topicsDirPath, "Nested"), 0755)).To(Succeed())
			Expect(os.WriteFile(
				filepath.Join(topicsDirPath, "Nested", "Hidden.md"), []byte("---\n---\n"), 0600,
			)).To(Succeed())

			// --all so the backlog page is not dropped by the default
			// next/todo/in_progress status filter the generic list shares with goals.
			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "list", "--all", "--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			Expect(items).To(HaveLen(2))
		})

		It("topic list uses a configured-but-absent directory verbatim without falling back", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopics("Absent Topics")
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "list", "--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			var items []map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &items)).To(Succeed())
			Expect(items).To(BeEmpty())

			// The default topics directory must not have been created as a fallback.
			_, statErr := os.Stat(filepath.Join(vaultPath, "23 Topics"))
			Expect(os.IsNotExist(statErr)).To(BeTrue())
		})

		It("topic show refuses a nonexistent topic with a non-zero exit", func() {
			_, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Real Topic": "---\nstatus: in_progress\n---\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "show", "Nonexistent",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))
		})

		It("topic show surfaces a non-canonical phase value without rejecting the page", func() {
			_, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Odd Phase": "---\nstatus: in_progress\nphase: whatever-the-vault-holds\n---\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "show", "Odd Phase", "--output", "json",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			var parsed map[string]any
			Expect(json.Unmarshal(session.Out.Contents(), &parsed)).To(Succeed())
			fields, ok := parsed["fields"].(map[string]any)
			Expect(ok).To(BeTrue())
			Expect(fields["phase"]).To(Equal("whatever-the-vault-holds"))
		})

		It("topic show and topic set refuse a traversal name and touch nothing outside the topics directory", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Real Topic": "---\nstatus: in_progress\n---\n",
				},
				nil,
			)
			defer cleanup()

			outsidePath := filepath.Join(vaultPath, "outside-file.md")
			outsideContent := []byte("---\nstatus: in_progress\nowner: untouched\n---\n# Outside\n")
			Expect(os.WriteFile(outsidePath, outsideContent, 0600)).To(Succeed())

			showCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "show", "../outside-file",
			)
			showSession, err := gexec.Start(showCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(showSession).Should(gexec.Exit(1))

			setCmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "set", "../outside-file", "owner", "alice",
			)
			setSession, err := gexec.Start(setCmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(setSession).Should(gexec.Exit(1))

			after, err := os.ReadFile(outsidePath)
			Expect(err).NotTo(HaveOccurred())
			Expect(after).To(Equal(outsideContent))
		})

		It("topic work-on moves the page into its in-progress state and reports a session outcome", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				map[string]string{
					"Round Trip": "---\nstatus: backlog\n---\n# Round Trip\n",
				},
				nil,
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"topic", "work-on", "Round Trip", "--mode", "headless",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session, 30*time.Second).Should(gexec.Exit(0))

			out := string(session.Out.Contents())
			Expect(out).NotTo(ContainSubstring("Usage:"))
			Expect(out).To(ContainSubstring("Now working on:"))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Topics", "Round Trip.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("status: in_progress"))
			Expect(string(content)).To(ContainSubstring("assignee: tester@example.com"))
		})
	})

	Describe("vault-cli goal command family", func() {
		It("goal set accepts ai_review and writes it to the page on disk", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				nil,
				map[string]string{
					"Phase Target": "---\nstatus: in_progress\n---\n# Phase Target\n",
				},
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"goal", "set", "Phase Target", "phase", "ai_review",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Goals", "Phase Target.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("phase: ai_review"))

			Expect(showPhaseField(configPath, "goal", "Phase Target")).To(Equal("ai_review"))
		})

		It("goal set writes the flag as a boolean and records --by in the same write", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				nil,
				map[string]string{
					"Flag Target": "---\nstatus: in_progress\n---\n# Flag Target\n",
				},
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"goal", "set", "Flag Target", "flag", "true", "--by", "operator",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Goals", "Flag Target.md"))
			Expect(err).NotTo(HaveOccurred())
			out := string(content)
			Expect(out).To(ContainSubstring("flag: true"))
			Expect(out).NotTo(ContainSubstring(`flag: "true"`))
			Expect(out).To(ContainSubstring("flag_set_by: operator"))
			Expect(out).To(ContainSubstring("flag_set_at:"))
		})

		It("goal set accepts human_review and writes it to the page on disk", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				nil,
				map[string]string{
					"Phase Target": "---\nstatus: in_progress\n---\n# Phase Target\n",
				},
			)
			defer cleanup()

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"goal", "set", "Phase Target", "phase", "human_review",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Goals", "Phase Target.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("phase: human_review"))

			Expect(showPhaseField(configPath, "goal", "Phase Target")).To(Equal("human_review"))
		})

		It("goal set refuses a non-canonical phase with the six accepted values and leaves the page byte-identical", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				nil,
				map[string]string{
					"Phase Target": "---\nstatus: in_progress\n---\n# Phase Target\n",
				},
			)
			defer cleanup()

			sha256OfFile := func(path string) string {
				data, err := os.ReadFile(path)
				Expect(err).NotTo(HaveOccurred())
				sum := sha256.Sum256(data)
				return fmt.Sprintf("%x", sum)
			}

			goalPath := filepath.Join(vaultPath, "Goals", "Phase Target.md")
			before := sha256OfFile(goalPath)

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"goal", "set", "Phase Target", "phase", "bogus",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))

			stderr := string(session.Err.Contents())
			Expect(stderr).To(ContainSubstring("unknown goal phase 'bogus'"))
			for _, valid := range []string{
				"todo", "planning", "execution", "ai_review", "human_review", "done",
			} {
				Expect(stderr).To(ContainSubstring(valid))
			}
			Expect(sha256OfFile(goalPath)).To(Equal(before))
		})

		It("goal set refuses in_progress as a phase and names the six accepted values", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				nil,
				map[string]string{
					"Phase Target": "---\nstatus: in_progress\n---\n# Phase Target\n",
				},
			)
			defer cleanup()

			sha256OfFile := func(path string) string {
				data, err := os.ReadFile(path)
				Expect(err).NotTo(HaveOccurred())
				sum := sha256.Sum256(data)
				return fmt.Sprintf("%x", sum)
			}

			goalPath := filepath.Join(vaultPath, "Goals", "Phase Target.md")
			before := sha256OfFile(goalPath)

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"goal", "set", "Phase Target", "phase", "in_progress",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(1))

			stderr := string(session.Err.Contents())
			Expect(stderr).To(ContainSubstring("unknown goal phase 'in_progress'"))
			for _, valid := range []string{
				"todo", "planning", "execution", "ai_review", "human_review", "done",
			} {
				Expect(stderr).To(ContainSubstring(valid))
			}
			Expect(sha256OfFile(goalPath)).To(Equal(before))
		})

		It("goal get reads a hand-typed in_progress phase back unchanged", func() {
			vaultPath, configPath, cleanup := createTempVaultWithTopicPages(
				"Topics",
				nil,
				map[string]string{
					"Legacy Phase": "---\nstatus: in_progress\nphase: in_progress\n---\n# Legacy Phase\n",
				},
			)
			defer cleanup()

			Expect(showPhaseField(configPath, "goal", "Legacy Phase")).To(Equal("in_progress"))

			cmd := exec.Command(
				binPath, "--config", configPath, "--vault", "test",
				"goal", "get", "Legacy Phase", "phase",
			)
			session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
			Expect(err).NotTo(HaveOccurred())
			Eventually(session).Should(gexec.Exit(0))
			Expect(string(session.Out.Contents())).To(Equal("in_progress\n"))

			content, err := os.ReadFile(filepath.Join(vaultPath, "Goals", "Legacy Phase.md"))
			Expect(err).NotTo(HaveOccurred())
			Expect(string(content)).To(ContainSubstring("phase: in_progress"))
		})
	})

})
