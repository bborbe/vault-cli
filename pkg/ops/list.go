// Copyright (c) 2025 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops

import (
	"context"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bborbe/errors"

	"github.com/bborbe/vault-cli/pkg/domain"
	"github.com/bborbe/vault-cli/pkg/storage"
)

//counterfeiter:generate -o ../../mocks/list-operation.go --fake-name ListOperation . ListOperation
type ListOperation interface {
	Execute(
		ctx context.Context,
		vaultPath string,
		vaultName string,
		pagesDir string,
		statusFilters []string,
		showAll bool,
		assigneeFilter string,
		goalFilter string,
		archived bool,
	) ([]TaskListItem, error)
}

// NewListOperation creates a new list operation.
func NewListOperation(
	pageStorage storage.PageStorage,
) ListOperation {
	return &listOperation{
		pageStorage: pageStorage,
	}
}

type listOperation struct {
	pageStorage storage.PageStorage
}

// TaskListItem represents a task in list output.
type TaskListItem struct {
	Name            string   `json:"name"`
	Status          string   `json:"status"`
	Assignee        string   `json:"assignee,omitempty"`
	Priority        int      `json:"priority,omitempty"`
	Vault           string   `json:"vault"`
	Category        string   `json:"category,omitempty"`
	Recurring       string   `json:"recurring,omitempty"`
	DeferDate       string   `json:"defer_date,omitempty"`
	PlannedDate     string   `json:"planned_date,omitempty"`
	DueDate         string   `json:"due_date,omitempty"`
	ClaudeSessionID string   `json:"claude_session_id,omitempty"`
	Phase           string   `json:"phase,omitempty"`
	ModifiedDate    string   `json:"modified_date,omitempty"`
	CompletedDate   string   `json:"completed_date,omitempty"`
	Goals           []string `json:"goals,omitempty"`
	Flag            bool     `json:"flag,omitempty"`
	FlagSetBy       string   `json:"flag_set_by,omitempty"`
	FlagSetAt       string   `json:"flag_set_at,omitempty"`
	// Stopped reports whether the page says its session is not running
	// (`running: false`). A listed item is false by construction — a stood-down
	// row is omitted — and the field is kept for the read models that carry it.
	Stopped   bool     `json:"stopped,omitempty"`
	BlockedBy []string `json:"blocked_by,omitempty"`
	Blocked   *bool    `json:"blocked,omitempty"`
	// ArchivePath is the vault-relative slash path of an archived page, set only
	// when the list was requested with archived=true.
	ArchivePath string `json:"archive_path,omitempty"`
}

// Execute lists tasks from the vault, optionally filtered by status, assignee, and goal.
// When archived is true it lists the pages under <pagesDir>/archive instead of the live
// pages, bypassing the default status filter unless explicit status filters are given.
func (l *listOperation) Execute(
	ctx context.Context,
	vaultPath string,
	vaultName string,
	pagesDir string,
	statusFilters []string,
	showAll bool,
	assigneeFilter string,
	goalFilter string,
	archived bool,
) ([]TaskListItem, error) {
	tasks, effectiveShowAll, err := l.listTasks(
		ctx, vaultPath, pagesDir, statusFilters, showAll, archived,
	)
	if err != nil {
		return nil, err
	}

	// Filter tasks by status, assignee, and goal
	filteredTasks := filterTasks(tasks, statusFilters, effectiveShowAll, assigneeFilter, goalFilter)

	sortTasks(filteredTasks)

	return buildTaskItems(ctx, vaultPath, vaultName, tasks, filteredTasks, archived)
}

// listTasks reads the live or archived pages and returns the effective showAll
// flag. Archived listings bypass the default status filter when no explicit
// status filters were supplied.
func (l *listOperation) listTasks(
	ctx context.Context,
	vaultPath string,
	pagesDir string,
	statusFilters []string,
	showAll bool,
	archived bool,
) ([]*domain.Page, bool, error) {
	if archived {
		tasks, err := l.pageStorage.ListArchivedPages(ctx, vaultPath, pagesDir)
		if err != nil {
			return nil, false, errors.Wrap(ctx, err, "list pages")
		}
		return tasks, showAll || len(statusFilters) == 0, nil
	}
	tasks, err := l.pageStorage.ListPages(ctx, vaultPath, pagesDir)
	if err != nil {
		return nil, false, errors.Wrap(ctx, err, "list pages")
	}
	return tasks, showAll, nil
}

// sortTasks orders tasks: in_progress first, then todo, then alphabetically
// within each group.
func sortTasks(tasks []*domain.Page) {
	sort.Slice(tasks, func(i, j int) bool {
		taskI := tasks[i]
		taskJ := tasks[j]

		// Sort by status priority
		if taskI.Status() != taskJ.Status() {
			return statusPriority(taskI.Status()) < statusPriority(taskJ.Status())
		}

		// Within same status, sort alphabetically by name
		return strings.ToLower(taskI.Name) < strings.ToLower(taskJ.Name)
	})
}

// buildTaskItems renders the filtered tasks into list items.
func buildTaskItems(
	ctx context.Context,
	vaultPath string,
	vaultName string,
	tasks []*domain.Page,
	filteredTasks []*domain.Page,
	archived bool,
) ([]TaskListItem, error) {
	items := make([]TaskListItem, len(filteredTasks))
	for i, task := range filteredTasks {
		item, err := newTaskListItem(ctx, vaultPath, vaultName, tasks, task, archived)
		if err != nil {
			return nil, err
		}
		items[i] = item
	}
	return items, nil
}

// newTaskListItem renders one page as a list item.
func newTaskListItem(
	ctx context.Context,
	vaultPath string,
	vaultName string,
	tasks []*domain.Page,
	task *domain.Page,
	archived bool,
) (TaskListItem, error) {
	item := TaskListItem{
		Name:            task.Name,
		Status:          string(task.Status()),
		Assignee:        task.Assignee(),
		Priority:        int(task.Priority()),
		Vault:           vaultName,
		Category:        task.PageType(),
		Recurring:       task.Recurring(),
		ClaudeSessionID: task.ClaudeSessionID(),
		Phase: func() string {
			if task.Phase() != nil {
				return task.Phase().String()
			}
			return ""
		}(),
		Flag:      task.Flag(),
		FlagSetBy: task.GetString("flag_set_by"),
		FlagSetAt: formatFlagSetAt(task.FrontmatterMap),
		Stopped:   isStopped(task.FrontmatterMap),
	}
	if d := task.DeferDate(); d != nil {
		item.DeferDate = d.String()
	}
	if d := task.PlannedDate(); d != nil {
		item.PlannedDate = d.String()
	}
	if d := task.DueDate(); d != nil {
		item.DueDate = d.String()
	}
	if task.ModifiedDate != nil {
		item.ModifiedDate = task.ModifiedDate.UTC().Format("2006-01-02T15:04:05Z")
	}
	if d := task.CompletedDate(); d != nil {
		item.CompletedDate = d.String()
	}
	item.Goals = task.Goals()
	blockedBy := task.BlockedBy()
	item.BlockedBy = blockedBy
	if len(blockedBy) > 0 {
		blocked := IsBlocked(blockedBy, tasks)
		item.Blocked = &blocked
	}
	if archived {
		relPath, err := filepath.Rel(vaultPath, task.FilePath)
		if err != nil {
			return TaskListItem{}, errors.Wrapf(ctx, err, "relative path %s", task.FilePath)
		}
		item.ArchivePath = filepath.ToSlash(relPath)
	}
	return item, nil
}

// formatFlagSetAt renders the flag's write instant in the same UTC form the
// list read model renders ModifiedDate. flag_set_at is stored as a bare
// time.Time so yaml.v3 renders it unquoted; a missing or unparseable key
// renders as the empty string, which the read models omit from JSON. It takes
// the shared frontmatter map so both Task and Page callers can use it.
func formatFlagSetAt(fm domain.FrontmatterMap) string {
	return formatUTCInstant(fm, "flag_set_at")
}

// formatUTCInstant renders the time stored under key as a UTC
// "2006-01-02T15:04:05Z" string; missing or unparseable renders as "".
func formatUTCInstant(fm domain.FrontmatterMap, key string) string {
	t := fm.GetTime(key)
	if t == nil {
		return ""
	}
	return t.UTC().Format("2006-01-02T15:04:05Z")
}

// isStopped reports whether the page says its session is not running.
//
// `running` is the only stand-down signal: an explicit false — a YAML bool, or
// the string "false"/"no"/"0", or the integer 0 — is a stand-down. An ABSENT
// `running` is NOT stopped, so a page that predates the cutover keeps listing
// exactly as today.
func isStopped(fm domain.FrontmatterMap) bool {
	return notRunning(fm)
}

// notRunning reports an explicit `running: false`.
func notRunning(fm domain.FrontmatterMap) bool {
	switch v := fm.Get("running").(type) {
	case bool:
		return !v
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "false", "no", "0":
			return true
		}
		return false
	case int:
		return v == 0
	case int64:
		return v == 0
	case uint64:
		return v == 0
	default:
		return false
	}
}

// stoppedAfterFlag reports whether the row is a deliberate retirement.
//
// `running` is a boolean and carries no instant, so it decides outright: an
// explicit `running: false` is the stand-down, and an absent or true value is
// not. A row flagged again after its stop still lists — the operator's newest
// mark is the flag, which sets `running` again.
func stoppedAfterFlag(fm domain.FrontmatterMap) bool {
	return notRunning(fm)
}

// filterTasks filters tasks by status, assignee, and goal.
func filterTasks(
	tasks []*domain.Page,
	statusFilters []string,
	showAll bool,
	assigneeFilter string,
	goalFilter string,
) []*domain.Page {
	filteredTasks := make([]*domain.Page, 0, len(tasks))
	for _, task := range tasks {
		// Before shouldIncludeTask: that helper returns true early when showAll
		// is set, so a check placed inside it would be bypassed by --all.
		if stoppedAfterFlag(task.FrontmatterMap) {
			continue
		}
		if !shouldIncludeTask(task, statusFilters, showAll, assigneeFilter, goalFilter) {
			continue
		}
		filteredTasks = append(filteredTasks, task)
	}
	return filteredTasks
}

// shouldIncludeTask determines if a task should be included based on filters.
func shouldIncludeTask(
	task *domain.Page,
	statusFilters []string,
	showAll bool,
	assigneeFilter string,
	goalFilter string,
) bool {
	// Filter by assignee if specified
	if assigneeFilter != "" && !strings.EqualFold(task.Assignee(), assigneeFilter) {
		return false
	}

	// Filter by goal if specified (exact, case-sensitive match)
	if goalFilter != "" && !taskHasGoal(task.Goals(), goalFilter) {
		return false
	}

	// Skip status filtering if showAll is true
	if showAll {
		return true
	}

	// Apply status filter
	return matchesStatusFilter(task.Status(), statusFilters)
}

// taskHasGoal returns true if the goals list contains the given goal name.
func taskHasGoal(goals []string, goal string) bool {
	for _, g := range goals {
		if g == goal {
			return true
		}
	}
	return false
}

// matchesStatusFilter checks if task status matches any of the filters.
func matchesStatusFilter(status domain.TaskStatus, filters []string) bool {
	if len(filters) > 0 {
		for _, f := range filters {
			if strings.EqualFold(string(status), f) {
				return true
			}
		}
		return false
	}
	// Default: show only next/todo (alias) and in_progress
	return status == domain.TaskStatusNext ||
		status == domain.TaskStatusTodo ||
		status == domain.TaskStatusInProgress
}

// statusPriority returns a numeric priority for sorting task statuses.
func statusPriority(status domain.TaskStatus) int {
	switch status {
	case domain.TaskStatusInProgress:
		return 1
	case domain.TaskStatusNext, domain.TaskStatusTodo:
		return 2
	case domain.TaskStatusHold:
		return 3
	case domain.TaskStatusBacklog:
		return 4
	case domain.TaskStatusCompleted:
		return 5
	case domain.TaskStatusAborted:
		return 6
	default:
		return 99
	}
}
