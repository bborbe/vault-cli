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
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/cli"
)

// captureOperatorPromptsStdout runs fn with os.Stdout redirected and returns
// what was printed.
func captureOperatorPromptsStdout(run func() error) (string, error) {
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

var _ = Describe("operator-prompts", func() {
	var (
		ctx         context.Context
		tempDir     string
		vaultDir    string
		projectsDir string
		configPath  string
	)

	// encodeProjectDir encodes a session cwd the way Claude Code encodes it for
	// the projects directory: every "/" and every character outside [A-Za-z0-9-]
	// becomes "-".
	encodeProjectDir := func(path string) string {
		var builder strings.Builder
		for _, r := range path {
			switch {
			case r == '/':
				builder.WriteByte('-')
			case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-':
				builder.WriteRune(r)
			default:
				builder.WriteByte('-')
			}
		}
		return builder.String()
	}

	writeTranscript := func(sessionID string, lines ...string) {
		dir := filepath.Join(projectsDir, encodeProjectDir(vaultDir))
		Expect(os.MkdirAll(dir, 0o750)).To(Succeed())
		content := strings.Join(lines, "\n") + "\n"
		Expect(os.WriteFile(
			filepath.Join(dir, sessionID+".jsonl"),
			[]byte(content),
			0o600,
		)).To(Succeed())
	}

	BeforeEach(func() {
		ctx = context.Background()
		var err error
		tempDir, err = os.MkdirTemp("", "vault-cli-operator-prompts-test-*")
		Expect(err).To(BeNil())

		vaultDir = filepath.Join(tempDir, "vault")
		Expect(os.MkdirAll(filepath.Join(vaultDir, "Tasks"), 0o750)).To(Succeed())
		projectsDir = filepath.Join(tempDir, "projects")

		configPath = filepath.Join(tempDir, "config.yaml")
		configData := fmt.Sprintf(`current_user: user@example.com
vaults:
  test:
    name: test
    path: %s
    tasks_dir: Tasks
`, vaultDir)
		Expect(os.WriteFile(configPath, []byte(configData), 0o600)).To(Succeed())
	})

	AfterEach(func() {
		_ = os.RemoveAll(tempDir)
	})

	It("prints the per-session operator prompts as JSON and names a missing transcript", func() {
		writeTranscript("s1",
			// counted — operator-typed prompt
			`{"type":"user","turnOrigin":"human","promptSource":"typed","message":{"role":"user","content":"fix the failing test"}}`,
			// counted — human queued_command typed while the session was working
			`{"type":"attachment","timestamp":"2026-12-30T10:38:54.075Z","attachment":{"type":"queued_command","prompt":"use subagents","origin":{"kind":"human"},"commandMode":"prompt","humanTurn":true}}`,
			// excluded — housekeeping command
			`{"type":"user","turnOrigin":"human","promptSource":"typed","message":{"role":"user","content":"<command-name>/reload-plugins</command-name>"}}`,
			// excluded — machine text with origin human
			`{"type":"attachment","timestamp":"2026-12-30T10:39:54.075Z","attachment":{"type":"queued_command","prompt":"attention gate: 0123456789abcdef (Some Task Title)","origin":{"kind":"human"},"commandMode":"prompt","humanTurn":true}}`,
		)

		out, err := captureOperatorPromptsStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "--output", "json",
				"--vault", "test",
				"operator-prompts", "--projects-dir", projectsDir, "s1", "missing",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(Equal(`{
  "sessions": [
    {
      "session_id": "s1",
      "operator_prompts": 2,
      "missing": false
    },
    {
      "session_id": "missing",
      "missing": true
    }
  ],
  "total": 2,
  "missing": [
    "missing"
  ]
}
`))
	})

	It("prints a missing transcript as missing in plain output, never as 0", func() {
		writeTranscript("s1",
			`{"type":"user","turnOrigin":"human","promptSource":"typed","message":{"role":"user","content":"fix the failing test"}}`,
		)

		out, err := captureOperatorPromptsStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath,
				"--vault", "test",
				"operator-prompts", "--projects-dir", projectsDir, "s1", "missing",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(Equal("s1  1\nmissing  missing\ntotal  1\n"))
	})

	It("finds a session transcript in another project folder", func() {
		otherDir := filepath.Join(projectsDir, "-Users-bborbe-other-vault")
		Expect(os.MkdirAll(otherDir, 0o750)).To(Succeed())
		Expect(os.WriteFile(
			filepath.Join(otherDir, "other.jsonl"),
			[]byte(
				`{"type":"user","turnOrigin":"human","promptSource":"typed","message":{"role":"user","content":"fix the failing test"}}`+"\n",
			),
			0o600,
		)).To(Succeed())

		out, err := captureOperatorPromptsStdout(func() error {
			return cli.Run(ctx, []string{
				"--config", configPath, "--output", "json", "--vault", "test",
				"operator-prompts", "--projects-dir", projectsDir, "other",
			})
		})
		Expect(err).To(BeNil())
		Expect(out).To(ContainSubstring(`"operator_prompts": 1`))
		Expect(out).NotTo(ContainSubstring(`"missing": true`))
	})
})
