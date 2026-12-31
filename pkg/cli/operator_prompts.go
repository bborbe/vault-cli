// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/bborbe/errors"
	"github.com/spf13/cobra"

	"github.com/bborbe/vault/pkg/config"
	"github.com/bborbe/vault/pkg/ops"
)

// operatorPromptsLong is the `operator-prompts --help` text.
const operatorPromptsLong = `Count operator prompts per session from the Claude Code transcripts.

Reads the session transcripts of the given session ids with the built-in
operator-prompt filter and prints the count per session. A session whose
transcript is missing on disk is reported as missing, never as 0.

The count uses the same rules as the count vault-cli writes to a task page
when the task completes (metrics_operator_prompt_count), so one run over the
session ids of a week always uses one rule.`

// OperatorPromptsSession is one session's operator-prompt count in the report.
// OperatorPrompts is nil when the session's transcript is missing.
type OperatorPromptsSession struct {
	SessionID       string `json:"session_id"`
	OperatorPrompts *int   `json:"operator_prompts,omitempty"`
	Missing         bool   `json:"missing"`
}

// OperatorPromptsReport is the output of the operator-prompts command.
type OperatorPromptsReport struct {
	Sessions []OperatorPromptsSession `json:"sessions"`
	Total    int                      `json:"total"`
	Missing  []string                 `json:"missing"`
}

// createOperatorPromptsCommand returns the "operator-prompts" leaf command.
func createOperatorPromptsCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var projectsDir string
	cmd := &cobra.Command{
		Use:   "operator-prompts <session-id> [<session-id> ...]",
		Short: "Count operator prompts per session from the transcripts",
		Long:  operatorPromptsLong,
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			vault, err := (*configLoader).GetVault(ctx, *vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vault")
			}
			counter, err := operatorPromptsCounter(ctx, vault, projectsDir)
			if err != nil {
				return err
			}
			results := counter.CountOperatorPromptsBySession(ctx, args)
			report := buildOperatorPromptsReport(results)
			if OutputFormat(*outputFormat).IsJSON() {
				if err := PrintJSON(report); err != nil {
					return errors.Wrap(ctx, err, "print json")
				}
				return nil
			}
			fmt.Print(formatOperatorPromptsPlain(report))
			return nil
		},
	}
	cmd.Flags().
		StringVar(&projectsDir, "projects-dir", "", "Claude Code projects dir (default: <home>/.claude/projects)")
	return cmd
}

// operatorPromptsCounter builds the interaction counter for the command. A
// non-empty projectsDir overrides the default <home>/.claude/projects.
func operatorPromptsCounter(
	ctx context.Context,
	vault *config.Vault,
	projectsDir string,
) (ops.InteractionCounter, error) {
	if projectsDir == "" {
		return completeInteractionCounter(ctx, vault)
	}
	sessionDir := vault.Path
	if dir := vault.GetSessionProjectDir(); dir != "" {
		sessionDir = dir
	}
	return ops.NewInteractionCounter(projectsDir, sessionDir), nil
}

// buildOperatorPromptsReport turns the per-session results into the report: a
// missing transcript carries no count (operator_prompts is omitted) and is
// named in the missing list.
func buildOperatorPromptsReport(results []ops.SessionOperatorPrompts) OperatorPromptsReport {
	report := OperatorPromptsReport{
		Sessions: make([]OperatorPromptsSession, 0, len(results)),
		Missing:  []string{},
	}
	for _, result := range results {
		session := OperatorPromptsSession{
			SessionID: result.SessionID,
			Missing:   result.Missing,
		}
		if result.Missing {
			report.Missing = append(report.Missing, result.SessionID)
		} else {
			count := result.OperatorPrompts
			session.OperatorPrompts = &count
			report.Total += count
		}
		report.Sessions = append(report.Sessions, session)
	}
	return report
}

// formatOperatorPromptsPlain renders the report as plain text: one line per
// session and a total line. A missing transcript prints "missing", never 0.
func formatOperatorPromptsPlain(report OperatorPromptsReport) string {
	var builder strings.Builder
	for _, session := range report.Sessions {
		if session.Missing || session.OperatorPrompts == nil {
			fmt.Fprintf(&builder, "%s  missing\n", session.SessionID)
			continue
		}
		fmt.Fprintf(&builder, "%s  %d\n", session.SessionID, *session.OperatorPrompts)
	}
	fmt.Fprintf(&builder, "total  %d\n", report.Total)
	return builder.String()
}
