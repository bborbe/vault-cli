// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	stderrors "errors"
	"fmt"
	"strings"

	"github.com/bborbe/errors"
	libtime "github.com/bborbe/time"
	"github.com/spf13/cobra"

	"github.com/bborbe/vault-cli/pkg/config"
	"github.com/bborbe/vault-cli/pkg/ops"
	"github.com/bborbe/vault-cli/pkg/storage"
)

// exitCodeError carries the process exit code the CLI should use for err.
type exitCodeError struct {
	code int
	err  error
}

// Error returns the wrapped error's message.
func (e exitCodeError) Error() string { return e.err.Error() }

// Unwrap exposes the wrapped error to errors.As and errors.Is.
func (e exitCodeError) Unwrap() error { return e.err }

// ExitCode returns the process exit code for this error.
func (e exitCodeError) ExitCode() int { return e.code }

// syncTaskLinksLong is the `sync-task-links --help` text.
const syncTaskLinksLong = `Write the goal side of the goal<->task relation.

A task declares its parent in ` + "`goals:`" + ` frontmatter; the goal declares its
children in a ` + "`# Tasks`" + ` checkbox list. This command gives a non-terminal task
that declares a goal a matching row in that goal's list, and ticks the row of a
completed task (rule w8).

Modes:
  --task FILE (repeatable)  sync one task file: tick its row and add it where missing
  --goal TITLE              reconcile one goal's forward gaps (default: Fleet Communication)
  --sync-boxes              tick every completed task's row across all goal pages; adds no rows

Exit codes: 0 ran (no change is data, not an error); 2 usage or input error.`

// createSyncTaskLinksCommand returns the root "sync-task-links" command.
func createSyncTaskLinksCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var taskFiles []string
	var goal string
	var syncBoxes, dryRun, quiet bool
	var tasksDir, goalsDir string

	cmd := &cobra.Command{
		Use:   "sync-task-links",
		Short: "Write the goal side of the goal<->task relation",
		Long:  syncTaskLinksLong,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return exitCodeError{
					code: 2,
					err:  errors.Errorf(ctx, "error: unexpected arguments: %s", strings.Join(args, " ")),
				}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			vault, err := (*configLoader).GetVault(ctx, *vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vault")
			}
			storageConfig := storage.NewConfigFromVault(vault)
			if tasksDir == "" {
				tasksDir = storageConfig.TasksDir
			}
			if goalsDir == "" {
				goalsDir = storageConfig.GoalsDir
			}
			operation := ops.NewGoalTaskLinkSyncOperation(libtime.NewCurrentDateTime())
			result, err := operation.Execute(ctx, vault.Path, ops.GoalTaskLinkSyncOptions{
				TasksDir:  tasksDir,
				GoalsDir:  goalsDir,
				TaskFiles: taskFiles,
				Goal:      goal,
				SyncBoxes: syncBoxes,
				DryRun:    dryRun,
				Quiet:     quiet,
			})
			if err != nil {
				var inputErr ops.GoalTaskLinkInputError
				if stderrors.As(err, &inputErr) {
					return exitCodeError{code: 2, err: err}
				}
				return err
			}
			if quiet && len(result.Changes) == 0 {
				return nil
			}
			if OutputFormat(*outputFormat).IsJSON() {
				return PrintJSON(result)
			}
			fmt.Print(formatGoalTaskLinkSyncPlain(result))
			return nil
		},
	}

	cmd.Flags().
		StringArrayVar(&taskFiles, "task", nil, "a task file to sync; repeatable. The hook path.")
	cmd.Flags().
		StringVar(&goal, "goal", "Fleet Communication", "reconcile one goal's forward gaps")
	cmd.Flags().
		BoolVar(&syncBoxes, "sync-boxes", false, "tick every completed task's row across all goal pages; adds no rows")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print what would change; write nothing")
	cmd.Flags().
		BoolVar(&quiet, "quiet", false, "print nothing unless something changed or an error occurred")
	cmd.Flags().
		StringVar(&tasksDir, "tasks-dir", "", "tasks directory (default: the vault's tasks dir)")
	cmd.Flags().
		StringVar(&goalsDir, "goals-dir", "", "goals directory (default: the vault's goals dir)")
	cmd.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		return exitCodeError{code: 2, err: err}
	})
	return cmd
}

// formatGoalTaskLinkSyncPlain renders one result as the plain-text report.
func formatGoalTaskLinkSyncPlain(result ops.GoalTaskLinkSyncResult) string {
	var builder strings.Builder
	builder.WriteString(ops.GoalTaskLinkWriterRules)
	builder.WriteString("\n\n")
	fmt.Fprintf(&builder, "vault:           %s\n", result.Vault)
	fmt.Fprintf(&builder, "scope:           %s\n", result.Scope)
	fmt.Fprintf(&builder, "mode:            %s\n", result.Mode)
	fmt.Fprintf(&builder, "synced at:       %s (%s)\n", result.SyncedAtUTC, result.SyncedAtLocal)
	fmt.Fprintf(&builder, "tasks examined:  %d\n", result.TasksExamined)
	fmt.Fprintf(&builder, "rows written:    %d\n", len(result.Changes))
	if len(result.Changes) > 0 {
		builder.WriteString("\n")
		if result.DryRun {
			builder.WriteString("WOULD WRITE (goal  <-  task):\n")
		} else {
			builder.WriteString("WRITTEN (goal  <-  task):\n")
		}
		for _, change := range result.Changes {
			builder.WriteString(change)
			builder.WriteString("\n")
		}
	}
	return builder.String()
}
