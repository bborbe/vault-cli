// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/bborbe/errors"
	libtime "github.com/bborbe/time"
	"github.com/spf13/cobra"

	"github.com/bborbe/vault-cli/pkg/config"
	"github.com/bborbe/vault-cli/pkg/ops"
)

// archiveCleanupLong is the `archive cleanup --help` text.
const archiveCleanupLong = `Move eligible finished task pages into dated archive folders.

Archive layout: <tasks_dir>/archive/YYYY/MM/DD/<name>.md

The command fetches the remote into its own bare cache clone and never writes,
commits or pushes in the vault checkout. A vault with archiving disabled does
nothing.

Flags:
  --dry-run                 print the plan without writing, committing or pushing
  --max-pages-per-commit    maximum pages moved per commit (default 200)
  --max-pages-per-run       maximum pages moved per run (default 1000)
  --max-attempts            maximum push attempts (default 5)

Layout reference: docs/archive.md`

// createArchiveCommands returns the parent "archive" command.
func createArchiveCommands(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Manage archived task pages",
	}
	cmd.AddCommand(createArchiveCleanupCommand(ctx, configLoader, vaultName, outputFormat))
	return cmd
}

// createArchiveCleanupCommand returns the "archive cleanup" leaf command.
func createArchiveCleanupCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var dryRun bool
	var maxPagesPerCommit, maxPagesPerRun, maxAttempts int

	cmd := &cobra.Command{
		Use:   "cleanup",
		Short: "Move eligible finished task pages into dated archive folders",
		Long:  archiveCleanupLong,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateArchiveCleanupFlags(
				ctx, maxPagesPerCommit, maxPagesPerRun, maxAttempts,
			); err != nil {
				return err
			}
			vault, err := (*configLoader).GetVault(ctx, *vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vault")
			}
			options := ops.ArchiveCleanupOptions{
				VaultPath:         vault.Path,
				VaultName:         vault.Name,
				TasksDir:          vault.GetTasksDir(),
				GoalsDir:          vault.GetGoalsDir(),
				Enabled:           vault.Archive != nil && vault.Archive.Enabled,
				DryRun:            dryRun,
				MaxPagesPerCommit: maxPagesPerCommit,
				MaxPagesPerRun:    maxPagesPerRun,
				MaxAttempts:       maxAttempts,
			}
			if vault.Archive != nil {
				options.AfterDays = vault.Archive.AfterDays
			}
			operation := ops.NewArchiveCleanupOperation(
				libtime.NewCurrentDateTime(),
				ops.NewExecArchiveGitRunner(),
			)
			result, err := operation.Execute(ctx, options)
			if err != nil {
				return err
			}
			if OutputFormat(*outputFormat).IsJSON() {
				if err := PrintJSON(result); err != nil {
					return err
				}
			} else {
				fmt.Print(formatArchiveCleanupPlain(result))
			}
			if result.Enabled && !result.DryRun && len(result.Skipped) > 0 {
				return exitCodeError{
					code: 1,
					err: errors.Errorf(
						ctx,
						"archive cleanup skipped %d page(s)",
						len(result.Skipped),
					),
				}
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false,
		"Print the plan without writing, committing or pushing")
	cmd.Flags().IntVar(&maxPagesPerCommit, "max-pages-per-commit", 200,
		"Maximum pages moved per commit")
	cmd.Flags().IntVar(&maxPagesPerRun, "max-pages-per-run", 1000,
		"Maximum pages moved per run")
	cmd.Flags().IntVar(&maxAttempts, "max-attempts", 5,
		"Maximum push attempts")
	return cmd
}

// validateArchiveCleanupFlags rejects non-positive limits, naming the flag.
func validateArchiveCleanupFlags(
	ctx context.Context,
	maxPagesPerCommit, maxPagesPerRun, maxAttempts int,
) error {
	if maxPagesPerCommit < 1 {
		return errors.Errorf(ctx, "--max-pages-per-commit must be at least 1")
	}
	if maxPagesPerRun < 1 {
		return errors.Errorf(ctx, "--max-pages-per-run must be at least 1")
	}
	if maxAttempts < 1 {
		return errors.Errorf(ctx, "--max-attempts must be at least 1")
	}
	return nil
}

// formatArchiveCleanupPlain renders one result as the plain-text report.
func formatArchiveCleanupPlain(result ops.ArchiveCleanupResult) string {
	if !result.Enabled {
		return "archive: disabled\n"
	}
	var builder strings.Builder
	if result.DryRun {
		for _, move := range result.Moves {
			fmt.Fprintf(&builder, "would move %s -> %s\n", move.Name, move.To)
		}
		fmt.Fprintf(&builder, "would move count=%d\n", len(result.Moves))
		return builder.String()
	}
	for _, skipped := range result.Skipped {
		fmt.Fprintf(&builder, "skipped %s: %s\n", skipped.Name, skipped.Reason)
	}
	fmt.Fprintf(
		&builder,
		"moved=%d pushes=%d attempts=%d elapsed=%.1fs\n",
		result.Moved,
		result.Pushes,
		result.Attempts,
		result.ElapsedSeconds,
	)
	return builder.String()
}
