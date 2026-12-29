// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bborbe/errors"
	libtime "github.com/bborbe/time"
	"github.com/spf13/cobra"

	"github.com/bborbe/vault/pkg/config"
	"github.com/bborbe/vault/pkg/ops"
	"github.com/bborbe/vault/pkg/storage"
)

// createLogCommands returns the parent "log" command.
func createLogCommands(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "log",
		Short: "Read and write page log files",
	}
	cmd.AddCommand(createLogAppendCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createLogTailCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createLogMoveCommand(ctx, configLoader, vaultName, outputFormat))
	return cmd
}

// createLogAppendCommand returns the "log append" leaf command.
func createLogAppendCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var text string

	cmd := &cobra.Command{
		Use:   "append <page>",
		Short: "Append one dated entry to a page's log file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pageName := args[0]
			if text == "" {
				return errors.Errorf(ctx, "--text is required")
			}

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				return appendLogInVault(ctx, vault, pageName, text, *outputFormat)
			})
			return handleLogError(*outputFormat, err)
		},
	}

	cmd.Flags().StringVar(&text, "text", "", "text of the log entry")
	_ = cmd.MarkFlagRequired("text")
	return cmd
}

// appendLogInVault appends one entry to a page's log in one vault and prints
// the log path.
func appendLogInVault(
	ctx context.Context,
	vault *config.Vault,
	pageName, text, outputFormat string,
) error {
	pageType, err := resolveLogPage(ctx, vault, pageName)
	if err != nil {
		return err
	}
	if err := ops.NewLogAppender(libtime.NewCurrentDateTime()).
		Append(ctx, vault, pageType, pageName, text); err != nil {
		return err
	}
	logPath, err := ops.LogPath(ctx, vault.Path, pageType, pageName)
	if err != nil {
		return err
	}
	if OutputFormat(outputFormat).IsJSON() {
		return PrintJSON(map[string]any{"path": logPath})
	}
	fmt.Println(logPath)
	return nil
}

// handleLogError prints the JSON error object once in JSON mode and returns err
// unchanged so the command still exits non-zero.
func handleLogError(outputFormat string, err error) error {
	if err == nil {
		return nil
	}
	if OutputFormat(outputFormat).IsJSON() {
		_ = PrintJSON(map[string]any{"success": false, "error": err.Error()})
	}
	return err
}

// createLogTailCommand returns the "log tail" leaf command.
func createLogTailCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var lines int

	cmd := &cobra.Command{
		Use:   "tail <page>",
		Short: "Print the newest entries of a page's log file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			pageName := args[0]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				return tailLogInVault(ctx, vault, pageName, lines, *outputFormat)
			})
			return handleLogError(*outputFormat, err)
		},
	}

	cmd.Flags().
		IntVarP(&lines, "lines", "n", 20, "number of newest entries to print")
	return cmd
}

// tailLogInVault prints the newest entries of a page's log in one vault.
func tailLogInVault(
	ctx context.Context,
	vault *config.Vault,
	pageName string,
	lines int,
	outputFormat string,
) error {
	pageType, err := resolveLogPage(ctx, vault, pageName)
	if err != nil {
		return err
	}
	entries, err := ops.NewLogTailOperation().Tail(ctx, vault, pageType, pageName, lines)
	if err != nil {
		return err
	}
	if OutputFormat(outputFormat).IsJSON() {
		if entries == nil {
			entries = []string{}
		}
		return PrintJSON(entries)
	}
	for _, entry := range entries {
		fmt.Println(entry)
	}
	return nil
}

// createLogMoveCommand returns the "log move" leaf command.
func createLogMoveCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var dryRun bool
	var pages []string

	cmd := &cobra.Command{
		Use:   "move",
		Short: "Move dated progress entries from pages into their log files",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}
			results, err := runLogMove(ctx, vaults, dryRun, pages)
			if err != nil {
				return handleLogError(*outputFormat, err)
			}
			return printLogMoveResults(vaults, results, *outputFormat)
		},
	}

	cmd.Flags().
		BoolVar(&dryRun, "dry-run", false, "print the entries that would move without writing")
	cmd.Flags().
		StringArrayVar(&pages, "page", nil, "move only this page name (repeatable)")
	return cmd
}

// runLogMove runs the move on every vault. When pages are given, every vault
// is dry-run validated first, so an unknown page name in a later vault cannot
// abort after an earlier vault was already changed.
func runLogMove(
	ctx context.Context,
	vaults []*config.Vault,
	dryRun bool,
	pages []string,
) ([]ops.LogMoveResult, error) {
	if len(pages) > 0 {
		for _, vault := range vaults {
			if _, err := ops.NewLogMoveOperation().Execute(ctx, vault, true, pages...); err != nil {
				return nil, err
			}
		}
	}
	results := make([]ops.LogMoveResult, 0, len(vaults))
	for _, vault := range vaults {
		result, err := ops.NewLogMoveOperation().Execute(ctx, vault, dryRun, pages...)
		if err != nil {
			return nil, err
		}
		results = append(results, result)
	}
	return results, nil
}

// printLogMoveResults prints the results as one JSON document or as plain text.
func printLogMoveResults(
	vaults []*config.Vault,
	results []ops.LogMoveResult,
	outputFormat string,
) error {
	if OutputFormat(outputFormat).IsJSON() {
		if len(results) == 1 {
			return PrintJSON(results[0])
		}
		type vaultLogMoveResult struct {
			Vault string `json:"vault"`
			ops.LogMoveResult
		}
		combined := make([]vaultLogMoveResult, 0, len(results))
		for i, result := range results {
			combined = append(combined, vaultLogMoveResult{
				Vault:         vaults[i].Name,
				LogMoveResult: result,
			})
		}
		return PrintJSON(combined)
	}
	for i, result := range results {
		if len(results) > 1 {
			fmt.Printf("=== %s ===\n", vaults[i].Name)
		}
		fmt.Print(formatLogMovePlain(result))
	}
	return nil
}

// formatLogMovePlain renders one log move result as plain text.
func formatLogMovePlain(result ops.LogMoveResult) string {
	var builder strings.Builder
	for _, item := range result.Moved {
		if result.DryRun {
			fmt.Fprintf(&builder, "would move %s: %s\n", item.Page, item.Entry)
		} else {
			fmt.Fprintf(&builder, "moved %s: %s\n", item.Page, item.Entry)
		}
	}
	for _, skip := range result.Skipped {
		fmt.Fprintf(&builder, "skipped %s: %s\n", skip.Name, skip.Reason)
	}
	return builder.String()
}

// resolveLogPage resolves a page name to the page type whose folder holds the
// page. The name is validated through the library's log path rule first, then
// checked for existence in the topics, goals and tasks folders.
func resolveLogPage(ctx context.Context, vault *config.Vault, name string) (ops.PageType, error) {
	if _, err := ops.LogPath(ctx, vault.Path, ops.PageTypeTopic, name); err != nil {
		return "", err
	}

	candidates := []struct {
		pageType ops.PageType
		path     string
	}{
		{
			pageType: ops.PageTypeTopic,
			path:     filepath.Join(vault.Path, vault.GetTopicsDir(), name+".md"),
		},
		{
			pageType: ops.PageTypeGoal,
			path:     filepath.Join(vault.Path, vault.GetGoalsDir(), name+".md"),
		},
		{
			pageType: ops.PageTypeTask,
			path:     filepath.Join(vault.Path, vault.GetTasksDir(), name+".md"),
		},
	}

	type match struct {
		pageType ops.PageType
		path     string
	}
	var matches []match
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate.path); err == nil {
			matches = append(matches, match{
				pageType: candidate.pageType,
				path:     candidate.path,
			})
		}
	}

	switch len(matches) {
	case 0:
		return "", errors.Wrapf(
			ctx,
			storage.ErrNotFound,
			"page %q not found in vault %s",
			name,
			vault.Name,
		)
	case 1:
		return matches[0].pageType, nil
	default:
		paths := make([]string, 0, len(matches))
		for _, m := range matches {
			paths = append(paths, m.path)
		}
		return "", errors.Errorf(
			ctx,
			"page %q is ambiguous: found in %s",
			name,
			strings.Join(paths, " and "),
		)
	}
}
