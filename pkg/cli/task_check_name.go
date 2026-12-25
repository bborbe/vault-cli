// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"fmt"

	"github.com/bborbe/errors"
	"github.com/spf13/cobra"

	"github.com/bborbe/vault-cli/pkg/config"
	"github.com/bborbe/vault-cli/pkg/ops"
)

// taskCheckNameLong is the `task check-name --help` text.
const taskCheckNameLong = `Check whether a task name is already taken.

Checks the live tasks folder and the archive for a page whose filename stem
matches the given name, or whose task_identifier matches it exactly. A trailing
.md on the name is ignored.

When a page exists, its path is printed and the command exits non-zero.
When the name is free, nothing is printed and the command exits 0.`

// createTaskCheckNameCommand returns the "task check-name" leaf command.
func createTaskCheckNameCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "check-name <name>",
		Short: "Check whether a task name is already taken",
		Long:  taskCheckNameLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			vault, err := (*configLoader).GetVault(ctx, *vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vault")
			}

			result, err := ops.NewTaskCheckNameOperation().Execute(
				ctx,
				vault.Path,
				vault.GetTasksDir(),
				args[0],
			)
			if err != nil {
				return errors.Wrap(ctx, err, "check task name")
			}

			if OutputFormat(*outputFormat).IsJSON() {
				if err := PrintJSON(result); err != nil {
					return errors.Wrap(ctx, err, "print json")
				}
			} else if result.Found {
				fmt.Println(result.ExistingPath)
			}

			if result.Found {
				return exitCodeError{
					code: 1,
					err: errors.Errorf(
						ctx,
						"task name already exists: %s",
						result.ExistingPath,
					),
				}
			}
			return nil
		},
	}
}
