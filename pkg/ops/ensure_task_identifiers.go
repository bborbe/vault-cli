// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops

import (
	"context"
	"log/slog"

	"github.com/bborbe/errors"

	"github.com/bborbe/vault-cli/pkg/storage"
)

// BackfillResult holds the outcome of an EnsureAllTaskIdentifiers run.
type BackfillResult struct {
	// ModifiedFiles is the list of absolute file paths that were written during backfill.
	ModifiedFiles []string
	// SkippedFiles is the count of files skipped due to errors.
	SkippedFiles int
}

//counterfeiter:generate -o ../../mocks/ensure-all-task-identifiers-operation.go --fake-name EnsureAllTaskIdentifiersOperation . EnsureAllTaskIdentifiersOperation
type EnsureAllTaskIdentifiersOperation interface {
	Execute(ctx context.Context, vaultPath string) (BackfillResult, error)
}

// NewEnsureAllTaskIdentifiersOperation creates a new backfill operation.
func NewEnsureAllTaskIdentifiersOperation(
	taskStorage storage.TaskStorage,
) EnsureAllTaskIdentifiersOperation {
	return &ensureAllTaskIdentifiersOperation{
		taskStorage: taskStorage,
	}
}

type ensureAllTaskIdentifiersOperation struct {
	taskStorage storage.TaskStorage
}

// Execute walks all tasks in vaultPath and writes back any task missing task_identifier.
// Tasks that already have task_identifier are skipped. Unparseable files are skipped
// with a warning. Returns the list of file paths that were modified.
func (e *ensureAllTaskIdentifiersOperation) Execute(
	ctx context.Context,
	vaultPath string,
) (BackfillResult, error) {
	tasks, err := e.taskStorage.ListTasks(ctx, vaultPath)
	if err != nil {
		return BackfillResult{}, errors.Wrap(ctx, err, "list tasks")
	}

	var result BackfillResult
	for _, task := range tasks {
		select {
		case <-ctx.Done():
			// Return the partial result: WriteTask has already modified the files in
			// result.ModifiedFiles on disk, so discarding it would leave the caller
			// unable to tell "nothing processed" from "some processed then cancelled".
			return result, errors.Wrap(ctx, ctx.Err(), "context cancelled")
		default:
		}

		if task.TaskIdentifier() != "" {
			continue // Already has an identifier, skip
		}

		// Hold the task file's lock from the re-read through the write so a
		// concurrent writer landing between ListTasks and this write is not
		// reverted by the backfill's whole-file snapshot.
		var modified bool
		if lockErr := withFileLock(ctx, task.FilePath, func() error {
			fresh, err := e.taskStorage.FindTaskByName(ctx, vaultPath, task.Name)
			if err != nil {
				return errors.Wrap(ctx, err, "re-read task inside lock")
			}
			if fresh.TaskIdentifier() != "" {
				return nil // A concurrent backfill got here first.
			}
			// WriteTask auto-generates the UUID when TaskIdentifier is empty.
			if err := e.taskStorage.WriteTask(ctx, fresh); err != nil {
				return err
			}
			modified = true
			return nil
		}); lockErr != nil {
			slog.Warn("backfill: skipping task write error",
				"file", task.FilePath,
				"error", lockErr,
			)
			result.SkippedFiles++
			continue
		}
		if !modified {
			continue
		}

		result.ModifiedFiles = append(result.ModifiedFiles, task.FilePath)
	}

	return result, nil
}
