// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"io"

	"github.com/spf13/cobra"

	"github.com/bborbe/vault-cli/pkg/config"
	"github.com/bborbe/vault-cli/pkg/domain"
	"github.com/bborbe/vault-cli/pkg/ops"
	"github.com/bborbe/vault-cli/pkg/storage"
)

// Test-only exports for package cli.
// These are only visible to _test.go files in package cli_test.

// CreateTaskBackfillIdentifiersCommandForTest exposes
// createTaskBackfillIdentifiersCommand for testing.
func CreateTaskBackfillIdentifiersCommandForTest(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
	newBackfillOp func(cfg *storage.Config) ops.EnsureAllTaskIdentifiersOperation,
) *cobra.Command {
	return createTaskBackfillIdentifiersCommand(
		ctx, configLoader, vaultName, outputFormat, newBackfillOp,
	)
}

// CreateResolveCommandForTest exposes createResolveCommand for testing.
func CreateResolveCommandForTest(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
	newResolveOp func(cfg *storage.Config) ops.ResolveOperation,
) *cobra.Command {
	return createResolveCommand(ctx, configLoader, vaultName, outputFormat, newResolveOp)
}

// FormatRollupWeeklyPlainForTest exposes formatRollupWeeklyPlain for testing.
func FormatRollupWeeklyPlainForTest(result ops.RollupWeeklyResult) string {
	return formatRollupWeeklyPlain(result)
}

// PrintTaskCompleteResultForTest exposes printTaskCompleteResult with an
// explicit writer, so both output branches are testable without swapping
// os.Stdout.
func PrintTaskCompleteResultForTest(w io.Writer, result ops.MutationResult) {
	printTaskCompleteResult(w, result)
}

// PrintParentsForTest exposes printParents with an explicit writer, so the
// cascade report lines are testable without swapping os.Stdout.
func PrintParentsForTest(w io.Writer, attempts []ops.ParentAttempt) {
	printParents(w, attempts)
}

// GetWatchVaultsForTest exposes getWatchVaults for testing.
func GetWatchVaultsForTest(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
) ([]*config.Vault, error) {
	return getWatchVaults(ctx, configLoader, vaultName)
}

// RequireTTYForForceForTest exposes requireTTYForForce with an explicit TTY
// result, so both branches are tested without a pty.
func RequireTTYForForceForTest(ctx context.Context, force bool, isTTY bool) error {
	return requireTTYForForce(ctx, force, isTTY)
}

// ParseOpenAnswersForTest exposes parseOpenAnswers for testing, so the flag
// grammar is pinned without spawning a binary.
func ParseOpenAnswersForTest(
	ctx context.Context,
	raw []string,
) ([]domain.OpenAnswer, error) {
	return parseOpenAnswers(ctx, raw)
}

// FormatGoalTaskLinkSyncPlainForTest exposes formatGoalTaskLinkSyncPlain for testing.
func FormatGoalTaskLinkSyncPlainForTest(result ops.GoalTaskLinkSyncResult) string {
	return formatGoalTaskLinkSyncPlain(result)
}
