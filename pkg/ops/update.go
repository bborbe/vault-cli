// Copyright (c) 2025 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/bborbe/errors"

	"github.com/bborbe/vault-cli/pkg/domain"
	"github.com/bborbe/vault-cli/pkg/storage"
)

//counterfeiter:generate -o ../../mocks/update-operation.go --fake-name UpdateOperation . UpdateOperation
type UpdateOperation interface {
	Execute(
		ctx context.Context,
		vaultPath string,
		taskName string,
		vaultName string,
	) (MutationResult, error)
}

// NewUpdateOperation creates a new update operation.
func NewUpdateOperation(
	taskStorage storage.TaskStorage,
	goalStorage storage.GoalStorage,
) UpdateOperation {
	return &updateOperation{
		taskStorage: taskStorage,
		goalStorage: goalStorage,
	}
}

type updateOperation struct {
	taskStorage storage.TaskStorage
	goalStorage storage.GoalStorage
}

// Execute syncs checkbox progress from the task content.
func (u *updateOperation) Execute(
	ctx context.Context,
	vaultPath string,
	taskName string,
	vaultName string,
) (MutationResult, error) {
	var warnings []string

	task, err := u.taskStorage.FindTaskByName(ctx, vaultPath, taskName)
	if err != nil {
		return MutationResult{
			Success: false,
			Error:   err.Error(),
		}, errors.Wrap(
			ctx,
			err,
			"find task",
		)
	}

	checkboxes := u.parseCheckboxes(string(task.Content))
	if len(checkboxes) == 0 {
		warning := "No checkboxes found in task"
		return MutationResult{
			Success:  true,
			Name:     taskName,
			Vault:    vaultName,
			Warnings: []string{warning},
		}, nil
	}

	completed, total := u.countCompleted(checkboxes)
	target, keepStatus := flagAdjustedTarget(task, u.statusFromProgress(completed, total))

	task, err = u.mergeStatusAndWrite(ctx, vaultPath, taskName, target, keepStatus)
	if err != nil {
		return MutationResult{
			Success: false,
			Error:   err.Error(),
		}, err
	}

	warnings = u.syncGoals(ctx, vaultPath, task.Goals(), checkboxes, warnings)

	message := fmt.Sprintf(
		"%s/%s: %d/%d checkboxes complete",
		taskName,
		vaultName,
		completed,
		total,
	)
	return MutationResult{
		Success:  true,
		Name:     taskName,
		Vault:    vaultName,
		Warnings: warnings,
		Message:  message,
	}, nil
}

// mergeStatusAndWrite re-reads the task immediately before the write, applies
// only the computed status to that fresh copy, and writes it.
//
// Writing the caller's snapshot instead would republish every key it read before
// parseCheckboxes ran, silently reverting a concurrent writer's change — observed
// 2026-12-12, when a `vault-cli task approve` landing in that window lost its
// approved_at to a concurrent `task update`.
func (u *updateOperation) mergeStatusAndWrite(
	ctx context.Context,
	vaultPath, taskName string,
	target domain.TaskStatus,
	keepStatus bool,
) (*domain.Task, error) {
	probe, err := u.taskStorage.FindTaskByName(ctx, vaultPath, taskName)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "find task path")
	}
	var fresh *domain.Task
	if err := withFileLock(ctx, probe.FilePath, func() error {
		f, err := u.taskStorage.FindTaskByName(ctx, vaultPath, taskName)
		if err != nil {
			return errors.Wrap(ctx, err, "re-read task inside lock")
		}
		if !keepStatus {
			if err := f.SetStatus(target); err != nil {
				return errors.Wrap(ctx, err, "set status")
			}
		}
		if err := u.taskStorage.WriteTask(ctx, f); err != nil {
			return errors.Wrap(ctx, err, "write task")
		}
		fresh = f
		return nil
	}); err != nil {
		return nil, err
	}
	return fresh, nil
}

func (u *updateOperation) countCompleted(checkboxes []domain.CheckboxItem) (int, int) {
	completed := 0
	for _, cb := range checkboxes {
		if cb.Checked {
			completed++
		}
	}
	return completed, len(checkboxes)
}

func (u *updateOperation) statusFromProgress(completed, total int) domain.TaskStatus {
	if completed == total {
		return domain.TaskStatusCompleted
	}
	if completed > 0 {
		return domain.TaskStatusInProgress
	}
	return domain.TaskStatusNext
}

// flagAdjustedTarget applies the flagged-row guard to a checkbox-derived target.
// A flagged row that checkbox progress would re-park at next is instead promoted
// to in_progress, so the flagged-open selector does not skip a row the operator
// flagged. A flagged row already closed (completed/aborted) or held keeps its
// status — the guard never resurrects it — and the second return value tells the
// caller to skip SetStatus entirely, because SetStatus re-validates close-out
// fields and would error on a pre-existing reason-less aborted row.
func flagAdjustedTarget(
	task *domain.Task,
	target domain.TaskStatus,
) (domain.TaskStatus, bool) {
	if target != domain.TaskStatusNext || !task.Flag() {
		return target, false
	}
	switch task.Status() {
	case domain.TaskStatusCompleted, domain.TaskStatusAborted, domain.TaskStatusHold:
		return task.Status(), true
	default:
		return domain.TaskStatusInProgress, false
	}
}

func (u *updateOperation) syncGoals(
	ctx context.Context,
	vaultPath string,
	goals []string,
	checkboxes []domain.CheckboxItem,
	warnings []string,
) []string {
	for _, goalName := range goals {
		if err := u.syncGoalCheckboxes(ctx, vaultPath, goalName, checkboxes); err != nil {
			warning := fmt.Sprintf("failed to sync goal %s: %v", goalName, err)
			warnings = append(warnings, warning)
			slog.Warn("update warning", "warning", warning)
		}
	}
	return warnings
}

// parseCheckboxes extracts checkbox items from markdown content.
func (u *updateOperation) parseCheckboxes(content string) []domain.CheckboxItem {
	var items []domain.CheckboxItem
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if matches := storage.CheckboxRegex.FindStringSubmatch(line); len(matches) == 4 {
			state := matches[2]
			items = append(items, domain.CheckboxItem{
				Line:    i,
				Checked: state == "x",
				Text:    matches[3],
				RawLine: line,
			})
		}
	}

	return items
}

// syncGoalCheckboxes updates checkboxes in the goal based on task progress.
func (u *updateOperation) syncGoalCheckboxes(
	ctx context.Context,
	vaultPath string,
	goalName string,
	taskCheckboxes []domain.CheckboxItem,
) error {
	// Learn the goal's path for the lock; the authoritative read happens inside it.
	lookup, err := u.goalStorage.FindGoalByName(ctx, vaultPath, goalName)
	if err != nil {
		return errors.Wrap(ctx, err, "find goal")
	}
	if !applyCheckboxFlips(strings.Split(string(lookup.Content), "\n"), taskCheckboxes) {
		return nil
	}

	return withFileLock(ctx, lookup.FilePath, func() error {
		// Re-read inside the lock and re-apply the same flips to that fresh copy, so a
		// concurrent append to the goal's body — a session's `# Progress` bullet — is
		// not republished away. Writing `lookup` would carry the whole body from the
		// snapshot taken above.
		fresh, err := u.goalStorage.FindGoalByName(ctx, vaultPath, goalName)
		if err != nil {
			return errors.Wrap(ctx, err, "re-read goal before write")
		}
		freshLines := strings.Split(string(fresh.Content), "\n")
		if !applyCheckboxFlips(freshLines, taskCheckboxes) {
			return nil
		}
		fresh.Content = domain.Content(strings.Join(freshLines, "\n"))
		if err := u.goalStorage.WriteGoal(ctx, fresh); err != nil {
			return errors.Wrap(ctx, err, "write goal")
		}
		return nil
	})
}

// applyCheckboxFlips sets each goal checkbox to the matching task checkbox's state
// and reports whether any line changed.
func applyCheckboxFlips(lines []string, taskCheckboxes []domain.CheckboxItem) bool {
	modified := false
	for _, taskCb := range taskCheckboxes {
		for i, line := range lines {
			if strings.Contains(line, "- [") &&
				strings.Contains(strings.ToLower(line), strings.ToLower(taskCb.Text)) {
				if taskCb.Checked && strings.Contains(line, "- [ ]") {
					lines[i] = strings.Replace(line, "- [ ]", "- [x]", 1)
					modified = true
				} else if !taskCb.Checked && strings.Contains(line, "- [x]") {
					lines[i] = strings.Replace(line, "- [x]", "- [ ]", 1)
					modified = true
				}
				break
			}
		}
	}
	return modified
}
