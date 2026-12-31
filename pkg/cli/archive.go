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

	"github.com/bborbe/vault/pkg/config"
	"github.com/bborbe/vault/pkg/ops"
)

// archiveCleanupLong is the `archive cleanup --help` text.
const archiveCleanupLong = `Move eligible finished task pages into dated archive folders.

Archive layout: <tasks_dir>/archive/YYYY/MM/DD/<name>.md
Folder dates are UTC; the filename never changes and the page content is
byte-identical to the live page.

A page is eligible when its status is completed or aborted, its finish instant
is strictly more than after_days before now (completed_date when present and
parseable, otherwise the page's last commit date in UTC), it has no live lock,
every declared goal is completed or aborted, it is not recurring, and no open
task, goal or topic names it in blocked_by or goals (operator rule 2026-12-24).
Pages already under archive/ are never candidates. A page kept because an open
page names it is reported as "kept <name>: <reason>".

The command works in its own cache clone
($XDG_CACHE_HOME/vault-cli/archive/<vault-name>, default
~/.cache/vault-cli/archive/<vault-name>) and never modifies the vault checkout.
Moves are committed in batches with archive: move messages and pushed
fast-forward only; a rejected push is re-checked before retrying and skipped
pages make the run exit 1.

Flags:
  --dry-run                  print the plan without writing, committing or pushing
  --max-pages-per-commit N   cap the pages moved per commit (default 200)
  --max-pages-per-run N      cap the pages moved per run (default 1000)
  --max-fallback-pages-per-run N
                             cap the pages without completed_date resolved from
                             the git history per run (default 60); the rest wait
                             for a later run and are counted in the log
  --max-attempts N           cap push attempts per batch (default 5)

A vault with archiving disabled prints "archive: disabled" and exits 0.
A dry run prints "would move <name> -> archive/YYYY/MM/DD/<name>.md" per move.
A real run prints "moved=<n> pushes=<n> attempts=<n> elapsed=<s>s".

Rollout precondition: archiving must not be switched on for a vault until the
vault-api archive-aware index and every tool fix the compatibility check names
are released and deployed before switching the vault on. The agent vault is
switched on only after a measurement on a copy.

See docs/archive.md for the full reference.`

// createArchiveCommands returns the parent "archive" command.
func createArchiveCommands(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "archive",
		Short: "Archive finished task pages",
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
	var maxPagesPerCommit, maxPagesPerRun, maxFallbackPagesPerRun, maxAttempts int

	cmd := &cobra.Command{
		Use:   "cleanup",
		Short: "Move eligible finished task pages into dated archive folders",
		Long:  archiveCleanupLong,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateArchiveCleanupFlags(
				ctx, maxPagesPerCommit, maxPagesPerRun, maxFallbackPagesPerRun, maxAttempts,
			); err != nil {
				return err
			}

			vault, err := (*configLoader).GetVault(ctx, *vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vault")
			}

			options := ops.ArchiveCleanupOptions{
				VaultPath:              vault.Path,
				VaultName:              vault.Name,
				TasksDir:               vault.GetTasksDir(),
				GoalsDir:               vault.GetGoalsDir(),
				TopicsDir:              vault.GetTopicsDir(),
				Enabled:                vault.Archive != nil && vault.Archive.Enabled,
				DryRun:                 dryRun,
				MaxPagesPerCommit:      maxPagesPerCommit,
				MaxPagesPerRun:         maxPagesPerRun,
				FallbackMaxPagesPerRun: maxFallbackPagesPerRun,
				MaxAttempts:            maxAttempts,
			}
			if vault.Archive != nil {
				options.AfterDays = vault.Archive.AfterDays
			}

			operation := ops.NewArchiveCleanupOperation(
				libtime.NewCurrentDateTime(),
				ops.NewExecArchiveGitRunner(libtime.NewCurrentDateTime()),
			)
			result, err := operation.Execute(ctx, options)
			if err != nil {
				return err
			}

			if OutputFormat(*outputFormat).IsJSON() {
				if err := PrintJSON(result); err != nil {
					return errors.Wrap(ctx, err, "print json")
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

	addArchiveCleanupFlags(
		cmd, &dryRun, &maxPagesPerCommit, &maxPagesPerRun, &maxFallbackPagesPerRun, &maxAttempts,
	)
	return cmd
}

// addArchiveCleanupFlags registers the flags of "archive cleanup".
func addArchiveCleanupFlags(
	cmd *cobra.Command,
	dryRun *bool,
	maxPagesPerCommit, maxPagesPerRun, maxFallbackPagesPerRun, maxAttempts *int,
) {
	cmd.Flags().BoolVar(dryRun, "dry-run", false, "print the plan without writing, committing or pushing")
	cmd.Flags().
		IntVar(maxPagesPerCommit, "max-pages-per-commit", 200, "maximum pages moved per commit")
	cmd.Flags().
		IntVar(maxPagesPerRun, "max-pages-per-run", 1000, "maximum pages moved per run")
	cmd.Flags().
		IntVar(maxFallbackPagesPerRun, "max-fallback-pages-per-run", 60, "maximum pages without completed_date resolved from git history per run")
	cmd.Flags().IntVar(maxAttempts, "max-attempts", 5, "maximum push attempts")
}

// validateArchiveCleanupFlags rejects non-positive integer flags, naming the
// offending flag.
func validateArchiveCleanupFlags(
	ctx context.Context,
	maxPagesPerCommit, maxPagesPerRun, maxFallbackPagesPerRun, maxAttempts int,
) error {
	if maxPagesPerCommit < 1 {
		return errors.Errorf(ctx, "--max-pages-per-commit must be at least 1")
	}
	if maxPagesPerRun < 1 {
		return errors.Errorf(ctx, "--max-pages-per-run must be at least 1")
	}
	if maxFallbackPagesPerRun < 1 {
		return errors.Errorf(ctx, "--max-fallback-pages-per-run must be at least 1")
	}
	if maxAttempts < 1 {
		return errors.Errorf(ctx, "--max-attempts must be at least 1")
	}
	return nil
}

// formatArchiveCleanupPlain renders one archive cleanup result as plain text.
func formatArchiveCleanupPlain(result ops.ArchiveCleanupResult) string {
	var builder strings.Builder
	if !result.Enabled {
		builder.WriteString("archive: disabled\n")
		return builder.String()
	}
	if result.DryRun {
		for _, move := range result.Moves {
			fmt.Fprintf(&builder, "would move %s -> %s\n", move.Name, move.To)
		}
		for _, kept := range result.Kept {
			fmt.Fprintf(&builder, "kept %s: %s\n", kept.Name, kept.Reason)
		}
		fmt.Fprintf(&builder, "would move count=%d\n", len(result.Moves))
		return builder.String()
	}
	for _, skipped := range result.Skipped {
		fmt.Fprintf(&builder, "skipped %s: %s\n", skipped.Name, skipped.Reason)
	}
	for _, kept := range result.Kept {
		fmt.Fprintf(&builder, "kept %s: %s\n", kept.Name, kept.Reason)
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
