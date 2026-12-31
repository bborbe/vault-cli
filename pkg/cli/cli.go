// Copyright (c) 2025 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package cli

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bborbe/errors"
	libtime "github.com/bborbe/time"
	"github.com/bborbe/validation"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/bborbe/vault/pkg/attention"
	"github.com/bborbe/vault/pkg/config"
	"github.com/bborbe/vault/pkg/domain"
	"github.com/bborbe/vault/pkg/ops"
	"github.com/bborbe/vault/pkg/storage"
)

var version = "dev"

// getVaults returns the vaults to operate on.
// If vaultName is set, returns just that vault.
// If vaultName is empty, returns all configured vaults.
func getVaults(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
) ([]*config.Vault, error) {
	if *vaultName != "" {
		vault, err := (*configLoader).GetVault(ctx, *vaultName)
		if err != nil {
			return nil, err
		}
		return []*config.Vault{vault}, nil
	}
	return (*configLoader).GetAllVaults(ctx)
}

// escalationPublisher builds the optional escalation publisher from the
// operator's config. A config that names no brokers yields a publisher that
// publishes nothing and opens no connection, so a standalone vault-cli behaves
// exactly as it did before this feature existed.
func escalationPublisher(
	ctx context.Context,
	configLoader *config.Loader,
) (ops.EscalationPublisher, error) {
	cfg, err := (*configLoader).Load(ctx)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "load config")
	}
	return NewEscalationPublisher(
		cfg.Notification.Brokers,
		cfg.Notification.TopicPrefix,
		NewKafkaNotificationSenderFactory(),
	), nil
}

// getWatchVaults returns the vaults the watch command should watch.
//
// A comma-separated value selects exactly the named vaults: whitespace around
// each name is ignored and empty entries between commas are skipped. A value
// that yields no usable name (for example "," or " ") is an error, not a silent
// fallback to every vault. The empty string means the flag was not set and
// selects every configured vault, exactly as getVaults does.
func getWatchVaults(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
) ([]*config.Vault, error) {
	if *vaultName == "" {
		return (*configLoader).GetAllVaults(ctx)
	}

	names := make([]string, 0, strings.Count(*vaultName, ",")+1)
	for _, entry := range strings.Split(*vaultName, ",") {
		name := strings.TrimSpace(entry)
		if name == "" {
			continue
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return nil, errors.Errorf(ctx, "no vault name in --vault %q", *vaultName)
	}

	vaults := make([]*config.Vault, 0, len(names))
	for _, name := range names {
		vault, err := (*configLoader).GetVault(ctx, name)
		if err != nil {
			return nil, err
		}
		vaults = append(vaults, vault)
	}
	return vaults, nil
}

// mutationRunner is the function signature for running a mutation on a single vault.
type mutationRunner func(ctx context.Context, vault *config.Vault) (ops.MutationResult, error)

// runMutation executes a mutation operation across vaults using first-match semantics.
// The runner closure receives the vault and returns (result, error).
// runMutation handles error JSON printing and success JSON formatting; the closure
// handles all plain-text output formatting.
func runMutation(
	ctx context.Context,
	vaults []*config.Vault,
	outputFormat string,
	runner mutationRunner,
) error {
	dispatcher := ops.NewVaultDispatcher()
	return dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
		result, err := runner(ctx, vault)
		if err != nil {
			if OutputFormat(outputFormat).IsJSON() {
				_ = PrintJSON(result)
			}
			return err
		}
		if OutputFormat(outputFormat).IsJSON() {
			return PrintJSON(result)
		}
		return nil
	})
}

// printOpenItems writes one stdout line per closure-gate item. A refusal must
// name what is open on stdout; the error itself goes to stderr via Execute.
func printOpenItems(items []string) {
	for _, item := range items {
		fmt.Println(item)
	}
}

// printParents writes one stdout line per cascade attempt. A completed parent
// prints "parent <name>: completed"; a refusal prints the parent's open items.
// The child's own outcome line is printed by the command before this runs.
func printParents(w io.Writer, attempts []ops.ParentAttempt) {
	for _, attempt := range attempts {
		if attempt.Result == ops.ParentResultCompleted {
			fmt.Fprintf(w, "parent %s: completed\n", attempt.Name)
			continue
		}
		fmt.Fprintf(
			w,
			"parent %s: refused — open: %s\n",
			attempt.Name,
			strings.Join(attempt.OpenItems, "; "),
		)
	}
}

// NewRootCommand builds and returns the root cobra command for vault-cli.
// Callers can set args and I/O streams before calling ExecuteContext.
func NewRootCommand(ctx context.Context) *cobra.Command {
	var configLoader config.Loader
	var vaultName string
	var configPath string
	var outputFormat string
	var verbose bool

	rootCmd := &cobra.Command{
		Use:          "vault-cli",
		Short:        "Obsidian vault task management CLI",
		Long:         "Fast CRUD operations for Obsidian markdown files (tasks, goals, themes).\n\nConfiguration: reads ~/.config/vault-cli/config.yaml (XDG), falling back to ~/.vault-cli/config.yaml (legacy). Override with --config.",
		Version:      version,
		SilenceUsage: true,
		// Execute prints the returned error once; without this cobra prints the
		// same error a second time, so every refused command showed two lines.
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			level := slog.LevelWarn
			if verbose {
				level = slog.LevelDebug
			}
			slog.SetDefault(
				slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})),
			)
			configLoader = config.NewLoader(configPath)
			if err := OutputFormat(outputFormat).Validate(ctx); err != nil {
				return err
			}
			return nil
		},
	}

	rootCmd.PersistentFlags().
		StringVar(&vaultName, "vault", "", "Vault name (uses default if not specified)")
	rootCmd.PersistentFlags().StringVar(&configPath, "config", "", "Config file path")
	rootCmd.PersistentFlags().
		StringVar(&outputFormat, "output", string(OutputFormatPlain), "Output format: plain or json")
	rootCmd.PersistentFlags().BoolVar(&verbose, "verbose", false, "Enable verbose logging")

	// Add root-level search command
	rootCmd.AddCommand(createSearchCommand(ctx, &configLoader, &vaultName, &outputFormat))

	rootCmd.AddCommand(createResolveCommand(
		ctx, &configLoader, &vaultName, &outputFormat,
		func(cfg *storage.Config) ops.ResolveOperation {
			return ops.NewResolveOperation(
				storage.NewTaskStorage(cfg),
				storage.NewGoalStorage(cfg),
				storage.NewTopicStorage(cfg),
			)
		},
	))

	rootCmd.AddCommand(createTaskCommands(ctx, &configLoader, &vaultName, &outputFormat))

	rootCmd.AddCommand(createGoalCommands(ctx, &configLoader, &vaultName, &outputFormat))
	rootCmd.AddCommand(createTopicCommands(ctx, &configLoader, &vaultName, &outputFormat))
	rootCmd.AddCommand(createThemeCommands(ctx, &configLoader, &vaultName, &outputFormat))
	rootCmd.AddCommand(createObjectiveCommands(ctx, &configLoader, &vaultName, &outputFormat))
	rootCmd.AddCommand(createVisionCommands(ctx, &configLoader, &vaultName, &outputFormat))
	rootCmd.AddCommand(createDecisionCommands(ctx, &configLoader, &vaultName, &outputFormat))
	rootCmd.AddCommand(createWatchCommand(ctx, &configLoader, &vaultName))
	rootCmd.AddCommand(createRollupCommands(ctx, &configLoader, &vaultName, &outputFormat))
	rootCmd.AddCommand(createOperatorPromptsCommand(ctx, &configLoader, &vaultName, &outputFormat))
	rootCmd.AddCommand(createFilenameCommands(ctx, &outputFormat))
	rootCmd.AddCommand(createSyncTaskLinksCommand(ctx, &configLoader, &vaultName, &outputFormat))
	rootCmd.AddCommand(createArchiveCommands(ctx, &configLoader, &vaultName, &outputFormat))
	rootCmd.AddCommand(createLogCommands(ctx, &configLoader, &vaultName, &outputFormat))

	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Configuration management",
	}
	configCmd.AddCommand(createConfigListCommand(ctx, &configLoader, &vaultName, &outputFormat))
	configCmd.AddCommand(createConfigCurrentUserCommand(ctx, &configLoader))
	configCmd.AddCommand(createConfigSetBaselineCommand(ctx, &configPath))
	configCmd.AddCommand(createConfigSetA2ADefaultClusterCommand(ctx, &configPath))
	rootCmd.AddCommand(configCmd)

	return rootCmd
}

// Run executes the CLI application.
func Run(ctx context.Context, args []string) error {
	rootCmd := NewRootCommand(ctx)
	rootCmd.SetArgs(args)
	return rootCmd.ExecuteContext(ctx)
}

// completeInteractionCounter builds the InteractionCounter for a vault's complete
// command. It reads the Claude Code session logs of the very sessions work-on
// started: the same session dir (vault path or session_project_dir override) under
// <home>/.claude/projects.
func completeInteractionCounter(ctx context.Context, vault *config.Vault) (ops.InteractionCounter, error) {
	sessionDir := vault.Path
	if dir := vault.GetSessionProjectDir(); dir != "" {
		sessionDir = dir
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, errors.Wrap(ctx, err, "get home directory")
	}
	projectsDir := filepath.Join(homeDir, ".claude", "projects")
	return ops.NewInteractionCounter(projectsDir, sessionDir), nil
}

func createCompleteCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var force bool
	var reason, gateSuccessor string
	cmd := &cobra.Command{
		Use:   "complete <task-name>",
		Short: "Mark a task as complete",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]
			if err := requireForceFromTerminal(ctx, force); err != nil {
				return err
			}
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			return runMutation(
				ctx,
				vaults,
				*outputFormat,
				func(ctx context.Context, vault *config.Vault) (ops.MutationResult, error) {
					storageConfig := storage.NewConfigFromVault(vault)
					taskStore := storage.NewTaskStorage(storageConfig)
					dailyStore := storage.NewDailyNoteStorage(storageConfig)
					goalStore := storage.NewGoalStorage(storageConfig)
					interactionCounter, err := completeInteractionCounter(ctx, vault)
					if err != nil {
						return ops.MutationResult{}, err
					}
					topicStore := storage.NewTopicStorage(storageConfig)
					goalCompleteOp := ops.NewGoalCompleteOperation(
						goalStore,
						currentDateTime,
						ops.NewTopicCompleteOperation(topicStore, currentDateTime),
						topicStore,
					)
					completeOp := ops.NewCompleteOperation(
						taskStore,
						dailyStore,
						currentDateTime,
						interactionCounter,
						goalCompleteOp,
						ops.NewOpenPullRequestLister(),
					)
					result, err := completeOp.Execute(ctx, vault.Path, taskName, vault.Name, force, reason, gateSuccessor)
					if err != nil {
						return result, err
					}
					if !OutputFormat(*outputFormat).IsJSON() {
						printTaskCompleteResult(os.Stdout, result)
						printParents(os.Stdout, result.Parents)
					}
					return result, nil
				},
			)
		},
	}

	cmd.Flags().
		BoolVar(&force, "force", false, "Complete even if the task has incomplete checkboxes")
	cmd.Flags().StringVar(&reason, "reason", "", "Close-out reason (aborted_reason); required for aborted, optional for completed")
	cmd.Flags().StringVar(&gateSuccessor, "gate-successor", "", "Where any risk gate moves, or 'none' (gate_successor); required for aborted, optional for completed")
	return cmd
}

// printTaskCompleteResult writes the human-readable outcome of a task
// completion. runMutation handles the JSON case, so this is plain mode only.
// Warnings print in both the refusal and the success branch: the refusal
// branch used to return early and drop them.
func printTaskCompleteResult(w io.Writer, result ops.MutationResult) {
	if result.Reason != "" {
		fmt.Fprintf(w, "⚠️  Cannot complete: %s\n", result.Reason)
	} else {
		fmt.Fprintf(w, "✅ Task completed: %s\n", result.Name)
	}
	for _, warning := range result.Warnings {
		fmt.Fprintf(w, "⚠️  %s\n", warning)
	}
}

func createDeferCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "defer <task-name> [date]",
		Short: "Defer a task to a specific date",
		Long: `Defer a task to a specific date.

If no date is provided, defaults to +1d (tomorrow).

Date formats:
  +Nd                        - Relative days (e.g., +7d for 7 days from now)
  monday                     - Next occurrence of weekday
  2024-12-31                 - ISO date format (YYYY-MM-DD)
  2026-03-19T16:00:00+01:00  - Full datetime with timezone`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]
			dateStr := "+1d"
			if len(args) > 1 {
				dateStr = args[1]
			}

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			return runMutation(
				ctx,
				vaults,
				*outputFormat,
				func(ctx context.Context, vault *config.Vault) (ops.MutationResult, error) {
					storageConfig := storage.NewConfigFromVault(vault)
					taskStore := storage.NewTaskStorage(storageConfig)
					dailyStore := storage.NewDailyNoteStorage(storageConfig)
					deferOp := ops.NewDeferOperation(taskStore, dailyStore, currentDateTime)
					result, err := deferOp.Execute(
						ctx,
						vault.Path,
						taskName,
						dateStr,
						vault.Name,
					)
					if err != nil {
						return result, err
					}
					if !OutputFormat(*outputFormat).IsJSON() {
						fmt.Printf("📅 Task deferred to %s: %s\n", result.Message, result.Name)
						for _, w := range result.Warnings {
							fmt.Printf("⚠️  %s\n", w)
						}
					}
					return result, nil
				},
			)
		},
	}
}

func createUpdateCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "update <task-name>",
		Short: "Update task progress from checkboxes",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			return runMutation(
				ctx,
				vaults,
				*outputFormat,
				func(ctx context.Context, vault *config.Vault) (ops.MutationResult, error) {
					storageConfig := storage.NewConfigFromVault(vault)
					taskStore := storage.NewTaskStorage(storageConfig)
					goalStore := storage.NewGoalStorage(storageConfig)
					updateOp := ops.NewUpdateOperation(
						taskStore,
						goalStore,
						ops.NewOpenPullRequestLister(),
					)
					result, err := updateOp.Execute(ctx, vault.Path, taskName, vault.Name)
					if err != nil {
						return result, err
					}
					if !OutputFormat(*outputFormat).IsJSON() {
						if len(result.Warnings) > 0 {
							for _, w := range result.Warnings {
								fmt.Printf("⚠️  %s\n", w)
							}
						} else {
							fmt.Printf("✅ Updated %s\n", result.Message)
						}
					}
					return result, nil
				},
			)
		},
	}
}

// newAttentionStoredAnswerReader builds the reader that finds an undelivered
// answer for a resumed task's session. The store URL is ATTENTION_STORE_URL,
// defaulting to the local attention-controller; the client timeout is explicit so
// a blackholed store cannot block a resume.
func newAttentionStoredAnswerReader() attention.StoredAnswerReader {
	storeURL := os.Getenv("ATTENTION_STORE_URL")
	if storeURL == "" {
		storeURL = "http://127.0.0.1:18080"
	}
	return attention.NewHTTPStoredAnswerReader(
		storeURL,
		&http.Client{Timeout: 5 * time.Second},
	)
}

func createWorkOnCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var mode string

	cmd := &cobra.Command{
		Use:   "work-on <task-name>",
		Short: "Mark a task as in_progress and assign it to current user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]

			isInteractive, err := resolveSessionMode(ctx, mode)
			if err != nil {
				return err
			}

			currentUser, err := (*configLoader).GetCurrentUser(ctx)
			if err != nil {
				return errors.Wrap(ctx, err, "get current user")
			}

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			answerReader := newAttentionStoredAnswerReader()

			dispatcher := ops.NewVaultDispatcher()
			return dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				locker := ops.NewSessionLocker()
				starter := ops.NewClaudeSessionStarter(vault.GetClaudeScript(), locker)
				resumer := ops.NewClaudeResumer(vault.GetClaudeScript(), locker)
				launcherFactory := func(script string) (ops.ClaudeSessionStarter, ops.ClaudeResumer) {
					return ops.NewClaudeSessionStarter(script, locker),
						ops.NewClaudeResumer(script, locker)
				}
				storageConfig := storage.NewConfigFromVault(vault)
				taskStore := storage.NewTaskStorage(storageConfig)
				dailyStore := storage.NewDailyNoteStorage(storageConfig)
				goalStore := storage.NewGoalStorage(storageConfig)
				workOnOp := ops.NewWorkOnOperation(
					taskStore,
					dailyStore,
					goalStore,
					currentDateTime,
					uuid.NewString,
					starter,
					resumer,
					launcherFactory,
					answerReader,
				)
				sessionDir := vault.Path
				if dir := vault.GetSessionProjectDir(); dir != "" {
					sessionDir = dir
				}
				result, err := workOnOp.Execute(
					ctx,
					vault.Path,
					taskName,
					currentUser,
					vault.Name,
					isInteractive,
					sessionDir,
					vault,
				)
				return formatWorkOnResult(result, err, currentUser, *outputFormat)
			})
		},
	}

	cmd.Flags().StringVar(&mode, "mode", "auto", "Session mode: auto, interactive, or headless")
	return cmd
}

// formatWorkOnResult formats and outputs the result of a work-on operation.
func formatWorkOnResult(
	result ops.MutationResult,
	err error,
	currentUser string,
	outputFormat string,
) error {
	if err != nil {
		if OutputFormat(outputFormat).IsJSON() {
			_ = PrintJSON(result)
		}
		return err
	}
	if OutputFormat(outputFormat).IsJSON() {
		return PrintJSON(result)
	}
	fmt.Printf("✅ Now working on: %s (assigned to %s)\n", result.Name, currentUser)
	for _, w := range result.Warnings {
		fmt.Printf("⚠️  %s\n", w)
	}
	if result.SessionID != "" {
		fmt.Printf("session_id: %s\n", result.SessionID)
	}
	return nil
}

// resolveSessionMode converts a mode string to an isInteractive bool.
func resolveSessionMode(ctx context.Context, mode string) (bool, error) {
	switch mode {
	case "interactive":
		return true, nil
	case "headless":
		return false, nil
	case "auto":
		fd := int(os.Stdin.Fd()) //#nosec G115 -- fd value fits in int on all supported platforms
		return term.IsTerminal(fd), nil
	default:
		return false, errors.Errorf(
			ctx,
			"invalid --mode value: %s (must be auto, interactive, or headless)",
			mode,
		)
	}
}

// requireForceFromTerminal refuses --force when stdin is not a terminal.
// A forced complete overrides the closing check, so it must be confirmable
// by a human at a terminal; an agent piping input, or a process running with
// stdin redirected, must not be able to take the override.
func requireForceFromTerminal(ctx context.Context, force bool) error {
	if !force {
		return nil
	}
	interactive, err := resolveSessionMode(ctx, "auto")
	if err != nil {
		return errors.Wrap(ctx, err, "resolve session mode")
	}
	return requireTTYForForce(ctx, force, interactive)
}

// requireTTYForForce returns an error when force is set and isTTY is false.
// It is separate from requireForceFromTerminal so both branches are
// unit-testable without allocating a pty.
func requireTTYForForce(ctx context.Context, force bool, isTTY bool) error {
	if !force || isTTY {
		return nil
	}
	return errors.Errorf(
		ctx,
		"--force requires an interactive terminal: stdin is not a terminal, so the override cannot be confirmed by a human; drop --force or re-run from a terminal",
	)
}

func createTaskListCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var statusFilters []string
	var showAll bool
	var assigneeFlag string
	var goalFilter string
	var archived bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List tasks from the vault",
		Long: `List tasks from the vault, optionally filtered by status, assignee, and goal.

By default, shows only tasks with status "todo" or "in_progress".
Use --status to filter by specific status, or --all to show all tasks.
Use --assignee to filter by assignee.
Use --goal to filter by goal name.
Use --archived to list archived task pages under <tasks_dir>/archive instead of live tasks.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			var allItems []ops.TaskListItem
			for _, vault := range vaults {
				if len(vaults) > 1 && OutputFormat(*outputFormat).IsPlain() {
					fmt.Printf("=== %s ===\n", vault.Name)
				}

				storageConfig := storage.NewConfigFromVault(vault)
				pageStore := storage.NewPageStorage(storageConfig)
				listOp := ops.NewListOperation(pageStore)

				items, err := listOp.Execute(
					ctx,
					vault.Path,
					vault.Name,
					storageConfig.TasksDir,
					statusFilters,
					showAll,
					assigneeFlag,
					goalFilter,
					archived,
				)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					allItems = append(allItems, items...)
				} else {
					for _, item := range items {
						fmt.Printf("[%s] %s\n", item.Status, item.Name)
					}
				}
			}

			if OutputFormat(*outputFormat).IsJSON() {
				return PrintJSON(allItems)
			}
			return nil
		},
	}

	cmd.Flags().StringSliceVar(&statusFilters, "status", nil,
		"Filter by status (e.g. --status=in_progress --status=completed). Cobra StringSliceVar natively supports both repeated flags and comma-separated values.")
	cmd.Flags().BoolVar(&showAll, "all", false,
		"Show all tasks regardless of status")
	cmd.Flags().StringVar(&assigneeFlag, "assignee", "", "Filter by assignee")
	cmd.Flags().StringVar(&goalFilter, "goal", "", "Filter by goal name (exact match)")
	cmd.Flags().BoolVar(&archived, "archived", false,
		"List archived task pages under <tasks_dir>/archive instead of live tasks")

	return cmd
}

func createLintCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return createGenericLintCommand(
		ctx,
		configLoader,
		vaultName,
		"task",
		func(c *storage.Config) string { return c.TasksDir },
		func(c *storage.Config) string { return c.GoalsDir },
		outputFormat,
	)
}

func createValidateCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "validate <task-name>",
		Short: "Validate a single task by name",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			// Track if task was found in any vault
			var foundInVault *config.Vault
			var taskFilePath string

			// Search for the task across vaults
			for _, vault := range vaults {
				storageConfig := storage.NewConfigFromVault(vault)
				taskStore := storage.NewTaskStorage(storageConfig)

				task, err := taskStore.FindTaskByName(ctx, vault.Path, taskName)
				if err == nil {
					foundInVault = vault
					taskFilePath = task.FilePath
					break
				}
			}

			// Task not found in any vault
			if foundInVault == nil {
				if OutputFormat(*outputFormat).IsJSON() {
					result := map[string]any{
						"success": false,
						"error":   "task not found",
					}
					return PrintJSON(result)
				}
				return errors.Errorf(ctx, "task not found: %s", taskName)
			}

			// Validate the task file
			currentDateTime := libtime.NewCurrentDateTime()
			lintOp := ops.NewLintOperation(currentDateTime)
			issues, err := lintOp.ExecuteFile(
				ctx,
				ops.PageTypeTask,
				taskFilePath,
				taskName,
				foundInVault.Name,
			)
			if err != nil {
				return err
			}
			return printValidateResult(ctx, taskName, foundInVault.Name, issues, *outputFormat)
		},
	}
}

// createGenericLintCommand creates a lint command for any page type.
func createGenericLintCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	pageType ops.PageType,
	getDirFunc func(*storage.Config) string,
	getGoalsDirFunc func(*storage.Config) string,
	outputFormat *string,
) *cobra.Command {
	var fix bool

	cmd := &cobra.Command{
		Use:   "lint",
		Short: fmt.Sprintf("Detect and optionally fix frontmatter issues in %s files", pageType),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			for _, vault := range vaults {
				if len(vaults) > 1 && OutputFormat(*outputFormat).IsPlain() {
					fmt.Printf("=== %s ===\n", vault.Name)
				}

				storageConfig := storage.NewConfigFromVault(vault)
				currentDateTime := libtime.NewCurrentDateTime()
				lintOp := ops.NewLintOperation(currentDateTime)
				issues, err := lintOp.Execute(
					ctx,
					pageType,
					vault.Path,
					getDirFunc(storageConfig),
					getGoalsDirFunc(storageConfig),
					fix,
				)
				if err != nil {
					return err
				}

				if err := printLintIssues(ctx, vault.Path, issues, fix, *outputFormat); err != nil {
					return err
				}
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&fix, "fix", false, "Automatically fix fixable issues")

	return cmd
}

func lintIssueTypeName(issue ops.LintIssue, fix bool) string {
	if issue.Fixed {
		return "FIXED"
	}
	if issue.Fixable && !fix {
		return "WARN"
	}
	return "ERROR"
}

func printLintIssues(
	ctx context.Context,
	vaultPath string,
	issues []ops.LintIssue,
	fix bool,
	outputFormat string,
) error {
	if OutputFormat(outputFormat).IsJSON() {
		return printLintIssuesJSON(vaultPath, issues, fix)
	}
	return printLintIssuesPlain(ctx, vaultPath, issues, fix)
}

func printLintIssuesJSON(vaultPath string, issues []ops.LintIssue, fix bool) error {
	jsonIssues := make([]ops.LintIssueJSON, len(issues))
	for i, issue := range issues {
		relPath, _ := filepath.Rel(vaultPath, issue.FilePath)
		jsonIssues[i] = ops.LintIssueJSON{
			File:        relPath,
			Type:        lintIssueTypeName(issue, fix),
			Description: issue.Description,
			Fixed:       issue.Fixed,
		}
	}
	return PrintJSON(jsonIssues)
}

func printLintIssuesPlain(
	ctx context.Context,
	vaultPath string,
	issues []ops.LintIssue,
	fix bool,
) error {
	for _, issue := range issues {
		relPath, _ := filepath.Rel(vaultPath, issue.FilePath)
		fmt.Printf(
			"%-5s %s: %s %s\n",
			lintIssueTypeName(issue, fix),
			relPath,
			issue.IssueType,
			issue.Description,
		)
	}
	if len(issues) == 0 {
		fmt.Println("No lint issues found")
	}
	for _, issue := range issues {
		if !issue.Fixed {
			return errors.Errorf(ctx, "lint issues found")
		}
	}
	return nil
}

func printValidateResult(
	ctx context.Context,
	taskName string,
	vaultName string,
	issues []ops.LintIssue,
	outputFormat string,
) error {
	if OutputFormat(outputFormat).IsJSON() {
		return printValidateResultJSON(taskName, vaultName, issues)
	}
	return printValidateResultPlain(ctx, taskName, issues)
}

func printValidateResultJSON(taskName string, vaultName string, issues []ops.LintIssue) error {
	result := ops.ValidateResult{Name: taskName, Vault: vaultName}
	for _, issue := range issues {
		issueTypeStr := "WARN"
		if !issue.Fixable {
			issueTypeStr = "ERROR"
		}
		result.Issues = append(result.Issues, ops.ValidateIssueJSON{
			Type:        issueTypeStr,
			IssueType:   string(issue.IssueType),
			Description: issue.Description,
		})
	}
	return PrintJSON(result)
}

func printValidateResultPlain(ctx context.Context, taskName string, issues []ops.LintIssue) error {
	if len(issues) == 0 {
		fmt.Printf("✅ %s: no lint issues found\n", taskName)
		return nil
	}
	for _, issue := range issues {
		issueTypeStr := "WARN"
		if !issue.Fixable {
			issueTypeStr = "ERROR"
		}
		fmt.Printf(
			"%-5s %s: %s %s\n",
			issueTypeStr,
			taskName+".md",
			string(issue.IssueType),
			issue.Description,
		)
	}
	return errors.Errorf(ctx, "lint issues found in %s", taskName)
}

// createGenericListCommand creates a list command for any page type.
func createGenericListCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	pageType string,
	getDirFunc func(*storage.Config) string,
	outputFormat *string,
) *cobra.Command {
	var statusFilters []string
	var showAll bool
	var assigneeFlag string

	cmd := &cobra.Command{
		Use:   "list",
		Short: fmt.Sprintf("List %s from the vault", pageType),
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			var allItems []ops.TaskListItem
			for _, vault := range vaults {
				if len(vaults) > 1 && OutputFormat(*outputFormat).IsPlain() {
					fmt.Printf("=== %s ===\n", vault.Name)
				}

				storageConfig := storage.NewConfigFromVault(vault)
				pageStore := storage.NewPageStorage(storageConfig)
				listOp := ops.NewListOperation(pageStore)

				items, err := listOp.Execute(
					ctx, vault.Path, vault.Name, getDirFunc(storageConfig),
					statusFilters, showAll, assigneeFlag, "", false,
				)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					allItems = append(allItems, items...)
				} else {
					for _, item := range items {
						fmt.Printf("[%s] %s\n", item.Status, item.Name)
					}
				}
			}

			if OutputFormat(*outputFormat).IsJSON() {
				return PrintJSON(allItems)
			}
			return nil
		},
	}

	cmd.Flags().StringSliceVar(
		&statusFilters,
		"status",
		nil,
		"Filter by status (e.g. --status=in_progress --status=completed). Cobra StringSliceVar natively supports both repeated flags and comma-separated values.",
	)
	cmd.Flags().BoolVar(
		&showAll,
		"all",
		false,
		fmt.Sprintf("Show all %s regardless of status", pageType),
	)
	cmd.Flags().StringVar(
		&assigneeFlag,
		"assignee",
		"",
		"Filter by assignee",
	)

	return cmd
}

//nolint:dupl // Entity commands have similar structure but operate on different types
func createEntityGetCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
	entityType string,
	newGetOp func(cfg *storage.Config) ops.EntityGetOperation,
) *cobra.Command {
	return &cobra.Command{
		Use:   "get <name> <key>",
		Short: fmt.Sprintf("Get a frontmatter field value from a %s", entityType),
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			entityName := args[0]
			key := args[1]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				getOp := newGetOp(storageConfig)
				value, err := getOp.Execute(ctx, vault.Path, entityName, key)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"key":   key,
						"value": value,
						"name":  entityName,
					})
				}
				fmt.Println(value)
				return nil
			})
			if err != nil {
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": false,
						"error":   err.Error(),
					})
				}
				return err
			}
			return nil
		},
	}
}

//nolint:dupl // Entity commands have similar structure but operate on different types
func createEntitySetCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
	entityType string,
	newSetOp func(cfg *storage.Config) ops.EntitySetOperation,
) *cobra.Command {
	var reason, gateSuccessor, by string
	cmd := &cobra.Command{
		Use:   "set <name> <key> <value>",
		Short: fmt.Sprintf("Set a frontmatter field value on a %s", entityType),
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			entityName := args[0]
			key := args[1]
			value := args[2]

			// --by names the actor that set the flag, and is meaningful only for
			// the flag key; it is not a general-purpose actor field. The check
			// runs here, before the dispatcher, because the JSON branch below
			// swallows an error raised inside the callback. It is keyed on
			// Changed("by"), not on the value, so the "unknown" default does not
			// break every existing non-flag `goal set`.
			if cmd.Flags().Changed("by") && key != "flag" {
				return errors.Wrapf(ctx, validation.Error,
					"--by is accepted only for the flag key; got --by with key %q. Use `vault-cli %s set %q flag true --by <actor>`",
					key, entityType, entityName,
				)
			}

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				setOp := newSetOp(storageConfig)
				if err := setOp.Execute(ctx, vault.Path, entityName, key, value, reason, gateSuccessor, by); err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": true,
						"key":     key,
						"value":   value,
						"name":    entityName,
					})
				}
				fmt.Printf("✅ Set %s=%s on: %s\n", key, value, entityName)
				return nil
			})
			if err != nil {
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": false,
						"error":   err.Error(),
					})
				}
				return err
			}
			return nil
		},
	}
	if entityType == "goal" {
		cmd.Flags().StringVar(&reason, "reason", "", "Close-out reason (aborted_reason); required for aborted, optional for completed")
		cmd.Flags().StringVar(&gateSuccessor, "gate-successor", "", "Where any risk gate moves, or 'none' (gate_successor); required for aborted, optional for completed")
	}
	if entityType == "goal" || entityType == "topic" {
		cmd.Flags().StringVar(&by, "by", "unknown", "Who is setting the flag; recorded as flag_set_by. operator or legacy with flag true also sets running: true unless the page is completed or aborted. Accepted only for the flag key")
	}
	return cmd
}

//nolint:dupl // Entity commands have similar structure but operate on different types
func createEntityClearCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
	entityType string,
	newClearOp func(cfg *storage.Config) ops.EntityClearOperation,
) *cobra.Command {
	return &cobra.Command{
		Use:   "clear <name> <key>",
		Short: fmt.Sprintf("Clear a frontmatter field value on a %s", entityType),
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			entityName := args[0]
			key := args[1]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				clearOp := newClearOp(storageConfig)
				if err := clearOp.Execute(ctx, vault.Path, entityName, key); err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": true,
						"key":     key,
						"name":    entityName,
					})
				}
				fmt.Printf("✅ Cleared %s on: %s\n", key, entityName)
				return nil
			})
			if err != nil {
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": false,
						"error":   err.Error(),
					})
				}
				return err
			}
			return nil
		},
	}
}

func createEntityShowCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
	entityType string,
	newShowOp func(cfg *storage.Config) ops.EntityShowOperation,
) *cobra.Command {
	return &cobra.Command{
		Use:   "show <name>",
		Short: fmt.Sprintf("Show full detail for a single %s", entityType),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			entityName := args[0]
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			return dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				showOp := newShowOp(storageConfig)
				result, err := showOp.Execute(ctx, vault.Path, vault.Name, entityName)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(result)
				}
				fmt.Printf("%s: %s\n", entityType, result.Name)
				for _, name := range result.FieldOrder {
					if result.Fields[name] != "" {
						fmt.Printf("%s: %s\n", name, result.Fields[name])
					}
				}
				return nil
			})
		},
	}
}

// createCountsCommand builds a read-only `counts <name>` command. The body is
// name-addressed: the vault dispatcher resolves the name so exactly one vault's
// result is emitted, and the operation itself never writes.
//
// The --check flag is CLI-only: the operation always computes Mismatches, and
// the flag decides whether the mismatch lines are printed and whether a
// disagreement exits non-zero.
func createCountsCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
	entityType string,
	newCountsOp func(cfg *storage.Config) ops.CountsOperation,
) *cobra.Command {
	var check bool

	cmd := &cobra.Command{
		Use:   "counts <name>",
		Short: fmt.Sprintf("Report derived counts for a %s", entityType),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			stale := 0
			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				var runErr error
				stale, runErr = runCountsVault(
					ctx, vault, name, *outputFormat, check, newCountsOp,
				)
				return runErr
			})
			if err != nil {
				return err
			}
			if stale > 0 {
				return errors.Errorf(ctx, "%s %q has %d stale count(s)", entityType, name, stale)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&check, "check", false,
		"Compare the Status Summary figures against disk; exit non-zero on a mismatch")
	return cmd
}

// createGoalCountsCommand wires the counts command for goal pages.
func createGoalCountsCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return createCountsCommand(ctx, configLoader, vaultName, outputFormat, "goal",
		func(cfg *storage.Config) ops.CountsOperation {
			return ops.NewGoalCountsOperation(
				storage.NewGoalStorage(cfg),
				storage.NewTaskStorage(cfg),
			)
		},
	)
}

// createTopicCountsCommand wires the counts command for topic pages.
func createTopicCountsCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return createCountsCommand(ctx, configLoader, vaultName, outputFormat, "topic",
		func(cfg *storage.Config) ops.CountsOperation {
			return ops.NewTopicCountsOperation(
				storage.NewTopicStorage(cfg),
				storage.NewTaskStorage(cfg),
			)
		},
	)
}

// runCountsVault executes the counts operation against one vault, prints the
// result, and returns the number of mismatches when --check is set.
func runCountsVault(
	ctx context.Context,
	vault *config.Vault,
	name, outputFormat string,
	check bool,
	newCountsOp func(cfg *storage.Config) ops.CountsOperation,
) (int, error) {
	storageConfig := storage.NewConfigFromVault(vault)
	result, err := newCountsOp(storageConfig).Execute(ctx, vault.Path, name)
	if err != nil {
		return 0, err
	}
	if OutputFormat(outputFormat).IsJSON() {
		if err := PrintJSON(result); err != nil {
			return 0, errors.Wrap(ctx, err, "print json")
		}
	} else {
		printCounts(result)
		if check {
			printCountMismatches(result)
		}
	}
	if check {
		return len(result.Mismatches), nil
	}
	return 0, nil
}

// printCounts prints the derived figures in plain form.
func printCounts(result ops.CountsResult) {
	fmt.Printf("%s: %s\n", result.Name, result.FilePath)
	fmt.Printf(
		"children: %d total, %d completed, %d aborted, %d open\n",
		result.ChildTotal, result.ChildCompleted, result.ChildAborted, result.ChildOpen,
	)
	fmt.Printf("SC: %d/%d\n", result.SCTicked, result.SCTotal)
	fmt.Printf("DoD: %d/%d\n", result.DoDTicked, result.DoDTotal)
	// A skipped file names what the counts could not see. The line is omitted
	// when nothing was skipped, matching the weekly rollup's skip line.
	if len(result.Skipped) != 0 {
		fmt.Printf("skipped: %s\n", strings.Join(result.Skipped, ", "))
	}
}

// printCountMismatches prints one line per stale Status Summary figure.
func printCountMismatches(result ops.CountsResult) {
	for _, mismatch := range result.Mismatches {
		fmt.Printf(
			"%s: %s wrote %s, derived %s (line: %s)\n",
			result.Name, mismatch.Field, mismatch.Written, mismatch.Derived, mismatch.Line,
		)
	}
}

//nolint:dupl // Entity list commands have similar structure but operate on different types
func createEntityListAddCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
	entityType string,
	newAddOp func(cfg *storage.Config) ops.EntityListAddOperation,
) *cobra.Command {
	return &cobra.Command{
		Use:   "add <name> <field> <value>",
		Short: fmt.Sprintf("Add a value to a list field on a %s", entityType),
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			entityName := args[0]
			field := args[1]
			value := args[2]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				addOp := newAddOp(storageConfig)
				return addOp.Execute(ctx, vault.Path, entityName, field, value)
			})
			if err != nil {
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": false,
						"error":   err.Error(),
					})
				}
				return err
			}
			if OutputFormat(*outputFormat).IsJSON() {
				return PrintJSON(map[string]any{
					"success": true,
					"field":   field,
					"value":   value,
					"name":    entityName,
				})
			}
			fmt.Printf("✅ Added %s to %s on: %s\n", value, field, entityName)
			return nil
		},
	}
}

//nolint:dupl // Entity list commands have similar structure but operate on different types
func createEntityListRemoveCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
	entityType string,
	newRemoveOp func(cfg *storage.Config) ops.EntityListRemoveOperation,
) *cobra.Command {
	return &cobra.Command{
		Use:   "remove <name> <field> <value>",
		Short: fmt.Sprintf("Remove a value from a list field on a %s", entityType),
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			entityName := args[0]
			field := args[1]
			value := args[2]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				removeOp := newRemoveOp(storageConfig)
				return removeOp.Execute(ctx, vault.Path, entityName, field, value)
			})
			if err != nil {
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": false,
						"error":   err.Error(),
					})
				}
				return err
			}
			if OutputFormat(*outputFormat).IsJSON() {
				return PrintJSON(map[string]any{
					"success": true,
					"field":   field,
					"value":   value,
					"name":    entityName,
				})
			}
			fmt.Printf("✅ Removed %s from %s on: %s\n", value, field, entityName)
			return nil
		},
	}
}

func createResolveCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
	newResolveOp func(cfg *storage.Config) ops.ResolveOperation,
) *cobra.Command {
	return &cobra.Command{
		Use:   "resolve <name>",
		Short: "Resolve a name to its entity type (task, goal or topic)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				resolveOp := newResolveOp(storage.NewConfigFromVault(vault))
				result, err := resolveOp.Execute(ctx, vault.Path, name)
				// resolve always returns nil error under current contract; guard for future change
				if err != nil {
					return err
				}
				if !result.Found {
					// A miss in one vault must not end the search: signal
					// FirstSuccess to continue with the next vault.
					return errors.Wrapf(ctx, storage.ErrNotFound, "not found in vault %s", vault.Name)
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(result)
				}
				// plain mode: silent no-op — resolve is a machine contract
				return nil
			})
			if err != nil {
				// An ErrNotFound-class error means every vault missed the name:
				// the search is exhausted. Consume the wrapped error here and
				// emit the single not-found JSON instead; any other error (hard
				// vault error, context cancellation, no vaults configured)
				// propagates unchanged.
				if errors.Is(err, storage.ErrNotFound) {
					if OutputFormat(*outputFormat).IsJSON() {
						return PrintJSON(domain.ResolveResult{Type: "", Name: name, Found: false})
					}
					return nil
				}
				return err
			}
			return nil
		},
	}
}

func createTaskCommands(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "task",
		Short: "Manage tasks in the vault",
	}
	cmd.AddCommand(createTaskListCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createLintCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createValidateCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTaskBackfillIdentifiersCommand(
		ctx, configLoader, vaultName, outputFormat,
		func(cfg *storage.Config) ops.EnsureAllTaskIdentifiersOperation {
			return ops.NewEnsureAllTaskIdentifiersOperation(
				storage.NewTaskStorage(cfg),
			)
		},
	))
	cmd.AddCommand(createCompleteCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createDeferCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createUpdateCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createWorkOnCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTaskGetCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTaskSetCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTaskCheckNameCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTaskApproveCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTaskRequestReviewCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTaskAnswerCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTaskClearCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTaskShowCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createEntityListAddCommand(ctx, configLoader, vaultName, outputFormat, "task",
		func(cfg *storage.Config) ops.EntityListAddOperation {
			return ops.NewTaskListAddOperation(storage.NewTaskStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityListRemoveCommand(ctx, configLoader, vaultName, outputFormat, "task",
		func(cfg *storage.Config) ops.EntityListRemoveOperation {
			return ops.NewTaskListRemoveOperation(storage.NewTaskStorage(cfg))
		},
	))
	cmd.AddCommand(createTaskAppendMetricsSessionCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTaskRemoveMetricsSessionCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTaskWatchCommand(ctx, configLoader, vaultName))
	cmd.AddCommand(
		createGenericSearchCommand(
			ctx,
			configLoader,
			vaultName,
			"tasks",
			func(c *storage.Config) string { return c.TasksDir },
			outputFormat,
		),
	)
	return cmd
}

//nolint:dupl // Command groups are structurally similar but manage distinct entity types
func createGoalCommands(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "goal",
		Short: "Manage goals in the vault",
	}
	cmd.AddCommand(
		createGenericListCommand(
			ctx,
			configLoader,
			vaultName,
			"goals",
			func(c *storage.Config) string { return c.GoalsDir },
			outputFormat,
		),
	)
	cmd.AddCommand(
		createGenericLintCommand(
			ctx,
			configLoader,
			vaultName,
			ops.PageTypeGoal,
			func(c *storage.Config) string { return c.GoalsDir },
			func(c *storage.Config) string { return c.GoalsDir },
			outputFormat,
		),
	)
	cmd.AddCommand(
		createGenericSearchCommand(
			ctx,
			configLoader,
			vaultName,
			"goals",
			func(c *storage.Config) string { return c.GoalsDir },
			outputFormat,
		),
	)
	cmd.AddCommand(createEntityGetCommand(ctx, configLoader, vaultName, outputFormat, "goal",
		func(cfg *storage.Config) ops.EntityGetOperation {
			return ops.NewGoalGetOperation(storage.NewGoalStorage(cfg))
		},
	))
	cmd.AddCommand(createEntitySetCommand(ctx, configLoader, vaultName, outputFormat, "goal",
		func(cfg *storage.Config) ops.EntitySetOperation {
			return ops.NewGoalSetOperation(
				storage.NewGoalStorage(cfg),
				libtime.NewCurrentDateTime(),
			)
		},
	))
	cmd.AddCommand(createEntityClearCommand(ctx, configLoader, vaultName, outputFormat, "goal",
		func(cfg *storage.Config) ops.EntityClearOperation {
			return ops.NewGoalClearOperation(storage.NewGoalStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityShowCommand(ctx, configLoader, vaultName, outputFormat, "goal",
		func(cfg *storage.Config) ops.EntityShowOperation {
			return ops.NewGoalShowOperation(storage.NewGoalStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityListAddCommand(ctx, configLoader, vaultName, outputFormat, "goal",
		func(cfg *storage.Config) ops.EntityListAddOperation {
			return ops.NewGoalListAddOperation(storage.NewGoalStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityListRemoveCommand(ctx, configLoader, vaultName, outputFormat, "goal",
		func(cfg *storage.Config) ops.EntityListRemoveOperation {
			return ops.NewGoalListRemoveOperation(storage.NewGoalStorage(cfg))
		},
	))
	cmd.AddCommand(createGoalCompleteCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createGoalCountsCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createGoalApproveCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createGoalDeferCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createWorkOnGoalCommand(ctx, configLoader, vaultName, outputFormat))
	return cmd
}

// goalCompleteLong is the `goal complete --help` text. It is a package constant
// so the command builder stays within the function-length budget.
const goalCompleteLong = `Mark a goal as complete.

The closure gate reads only the goal's # Success Criteria and # Definition of Done
boxes: it refuses while either section carries an open box; children keep running —
closing a goal never changes its child task or member goal files, and no open child
blocks the close.`

func createGoalCompleteCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var force bool
	var reason, gateSuccessor string

	cmd := &cobra.Command{
		Use:   "complete <goal-name>",
		Short: "Mark a goal as complete",
		Long:  goalCompleteLong,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			goalName := args[0]
			if err := requireForceFromTerminal(ctx, force); err != nil {
				return err
			}
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			return runMutation(
				ctx,
				vaults,
				*outputFormat,
				func(ctx context.Context, vault *config.Vault) (ops.MutationResult, error) {
					storageConfig := storage.NewConfigFromVault(vault)
					goalStore := storage.NewGoalStorage(storageConfig)
					topicStore := storage.NewTopicStorage(storageConfig)
					completeOp := ops.NewGoalCompleteOperation(
						goalStore,
						currentDateTime,
						ops.NewTopicCompleteOperation(topicStore, currentDateTime),
						topicStore,
					)
					result, err := completeOp.Execute(
						ctx,
						vault.Path,
						goalName,
						vault.Name,
						force,
						reason,
						gateSuccessor,
					)
					if err != nil {
						if !OutputFormat(*outputFormat).IsJSON() {
							printOpenItems(result.OpenItems)
						}
						return result, err
					}
					if !OutputFormat(*outputFormat).IsJSON() {
						fmt.Printf("✅ Goal completed: %s\n", result.Name)
						printParents(os.Stdout, result.Parents)
					}
					return result, nil
				},
			)
		},
	}

	cmd.Flags().
		BoolVar(&force, "force", false, "Accepted for compatibility; the closure gate reads only # Success Criteria and # Definition of Done")
	cmd.Flags().StringVar(&reason, "reason", "", "Close-out reason (aborted_reason); required for aborted, optional for completed")
	cmd.Flags().StringVar(&gateSuccessor, "gate-successor", "", "Where any risk gate moves, or 'none' (gate_successor); required for aborted, optional for completed")
	return cmd
}

// createGoalApproveCommand builds `vault-cli goal approve`, the CLI surface over
// the pkg/ops goal approval operation. It performs the recorded todo -> planning
// transition and, like `task approve`, exits non-zero when a refusal is printed
// as JSON.
//
//nolint:dupl // Mutation commands have similar structure but different operations
func createGoalApproveCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var approvedBy string

	cmd := &cobra.Command{
		Use:   "approve <goal-name>",
		Short: "Approve a goal in the operator's inbox (todo -> planning)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			goalName := args[0]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				goalStore := storage.NewGoalStorage(storageConfig)
				approveOp := ops.NewGoalApproveOperation(goalStore, currentDateTime)
				result, err := approveOp.Execute(ctx, vault.Path, goalName, vault.Name, approvedBy)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": true,
						"name":    result.Name,
						"phase":   string(domain.GoalPhasePlanning),
					})
				}
				fmt.Printf("✅ Goal approved: %s (phase %s)\n", result.Name, domain.GoalPhasePlanning)
				return nil
			})
			if err != nil {
				// The JSON error object is printed and the error is then returned, so a
				// refusal exits non-zero in both output modes.
				if OutputFormat(*outputFormat).IsJSON() {
					_ = PrintJSON(map[string]any{"success": false, "error": err.Error()})
				}
				return err
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&approvedBy, "by", "operator", "Who is approving; recorded as approved_by")
	return cmd
}

//nolint:dupl // Structurally parallel to the topic variant; frozen entity-specific strings prevent dedup
func createGoalDeferCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "defer <goal-name> [date]",
		Short: "Defer a goal to a specific date",
		Long: `Defer a goal to a specific date.

If no date is provided, defaults to +1d (tomorrow).

Date formats:
  +Nd                        - Relative days (e.g., +7d for 7 days from now)
  monday                     - Next occurrence of weekday
  2024-12-31                 - ISO date format (YYYY-MM-DD)
  2026-03-19T16:00:00+01:00  - Full datetime with timezone`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			goalName := args[0]
			dateStr := "+1d"
			if len(args) > 1 {
				dateStr = args[1]
			}

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			return runMutation(
				ctx,
				vaults,
				*outputFormat,
				func(ctx context.Context, vault *config.Vault) (ops.MutationResult, error) {
					storageConfig := storage.NewConfigFromVault(vault)
					goalStore := storage.NewGoalStorage(storageConfig)
					deferOp := ops.NewGoalDeferOperation(goalStore, currentDateTime)
					result, err := deferOp.Execute(
						ctx,
						vault.Path,
						goalName,
						dateStr,
						vault.Name,
					)
					if err != nil {
						return result, err
					}
					if !OutputFormat(*outputFormat).IsJSON() {
						fmt.Printf("📅 Goal deferred to %s: %s\n", result.Message, result.Name)
					}
					return result, nil
				},
			)
		},
	}
}

func createWorkOnGoalCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var mode string

	cmd := &cobra.Command{
		Use:   "work-on <goal-name>",
		Short: "Mark a goal as in_progress and start a Claude session",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			goalName := args[0]

			isInteractive, err := resolveSessionMode(ctx, mode)
			if err != nil {
				return err
			}

			currentUser, err := (*configLoader).GetCurrentUser(ctx)
			if err != nil {
				return errors.Wrap(ctx, err, "get current user")
			}

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			return dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				locker := ops.NewSessionLocker()
				starter := ops.NewClaudeSessionStarter(vault.GetClaudeScript(), locker)
				resumer := ops.NewClaudeResumer(vault.GetClaudeScript(), locker)
				storageConfig := storage.NewConfigFromVault(vault)
				goalStore := storage.NewGoalStorage(storageConfig)
				workOnOp := ops.NewGoalWorkOnOperation(goalStore, libtime.NewCurrentDateTime(), uuid.NewString, starter, resumer)
				sessionDir := vault.Path
				if dir := vault.GetSessionProjectDir(); dir != "" {
					sessionDir = dir
				}
				result, err := workOnOp.Execute(
					ctx,
					vault.Path,
					goalName,
					currentUser,
					vault.Name,
					isInteractive,
					sessionDir,
					vault,
				)
				return formatWorkOnResult(result, err, currentUser, *outputFormat)
			})
		},
	}

	cmd.Flags().StringVar(&mode, "mode", "auto", "Session mode: auto, interactive, or headless")
	return cmd
}

//nolint:dupl // Command groups are structurally similar but manage distinct entity types
func createTopicCommands(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "topic",
		Short: "Manage topics in the vault",
	}
	cmd.AddCommand(
		createGenericListCommand(
			ctx, configLoader, vaultName, "topics",
			func(c *storage.Config) string { return c.TopicsDir },
			outputFormat,
		),
	)
	cmd.AddCommand(
		createGenericLintCommand(
			ctx, configLoader, vaultName, "topic",
			func(c *storage.Config) string { return c.TopicsDir },
			func(c *storage.Config) string { return c.TopicsDir },
			outputFormat,
		),
	)
	cmd.AddCommand(
		createGenericSearchCommand(
			ctx, configLoader, vaultName, "topics",
			func(c *storage.Config) string { return c.TopicsDir },
			outputFormat,
		),
	)
	cmd.AddCommand(createEntityGetCommand(ctx, configLoader, vaultName, outputFormat, "topic",
		func(cfg *storage.Config) ops.EntityGetOperation {
			return ops.NewTopicGetOperation(storage.NewTopicStorage(cfg))
		},
	))
	cmd.AddCommand(createEntitySetCommand(ctx, configLoader, vaultName, outputFormat, "topic",
		func(cfg *storage.Config) ops.EntitySetOperation {
			return ops.NewTopicSetOperation(
				storage.NewTopicStorage(cfg),
				libtime.NewCurrentDateTime(),
			)
		},
	))
	cmd.AddCommand(createEntityClearCommand(ctx, configLoader, vaultName, outputFormat, "topic",
		func(cfg *storage.Config) ops.EntityClearOperation {
			return ops.NewTopicClearOperation(storage.NewTopicStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityShowCommand(ctx, configLoader, vaultName, outputFormat, "topic",
		func(cfg *storage.Config) ops.EntityShowOperation {
			return ops.NewTopicShowOperation(storage.NewTopicStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityListAddCommand(ctx, configLoader, vaultName, outputFormat, "topic",
		func(cfg *storage.Config) ops.EntityListAddOperation {
			return ops.NewTopicListAddOperation(storage.NewTopicStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityListRemoveCommand(ctx, configLoader, vaultName, outputFormat, "topic",
		func(cfg *storage.Config) ops.EntityListRemoveOperation {
			return ops.NewTopicListRemoveOperation(storage.NewTopicStorage(cfg))
		},
	))
	cmd.AddCommand(createTopicCompleteCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTopicCountsCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTopicApproveCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createTopicDeferCommand(ctx, configLoader, vaultName, outputFormat))
	cmd.AddCommand(createWorkOnTopicCommand(ctx, configLoader, vaultName, outputFormat))
	return cmd
}

// createTopicCompleteCommand marks a topic complete.
//
// No --force, --reason or --gate-successor: all three are goal close-out machinery
// for an open-task gate and a status guard topics do not have. An inert flag would
// be a placeholder rather than the real operation the leaf promises.
func createTopicCompleteCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "complete <topic-name>",
		Short: "Mark a topic as complete",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			topicName := args[0]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			return runMutation(
				ctx,
				vaults,
				*outputFormat,
				func(ctx context.Context, vault *config.Vault) (ops.MutationResult, error) {
					storageConfig := storage.NewConfigFromVault(vault)
					topicStore := storage.NewTopicStorage(storageConfig)
					completeOp := ops.NewTopicCompleteOperation(topicStore, currentDateTime)
					result, err := completeOp.Execute(ctx, vault.Path, topicName, vault.Name)
					if err != nil {
						if !OutputFormat(*outputFormat).IsJSON() {
							printOpenItems(result.OpenItems)
						}
						return result, err
					}
					if !OutputFormat(*outputFormat).IsJSON() {
						fmt.Printf("✅ Topic completed: %s\n", result.Name)
					}
					return result, nil
				},
			)
		},
	}
}

// createTopicApproveCommand builds `vault-cli topic approve`, the CLI surface
// over the pkg/ops topic approval operation. It performs the recorded
// todo -> planning transition and, like `task approve`, exits non-zero when a
// refusal is printed as JSON.
//
//nolint:dupl // Mutation commands have similar structure but different operations
func createTopicApproveCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var approvedBy string

	cmd := &cobra.Command{
		Use:   "approve <topic-name>",
		Short: "Approve a topic in the operator's inbox (todo -> planning)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			topicName := args[0]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				topicStore := storage.NewTopicStorage(storageConfig)
				approveOp := ops.NewTopicApproveOperation(topicStore, currentDateTime)
				result, err := approveOp.Execute(ctx, vault.Path, topicName, vault.Name, approvedBy)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": true,
						"name":    result.Name,
						"phase":   string(domain.TopicPhasePlanning),
					})
				}
				fmt.Printf("✅ Topic approved: %s (phase %s)\n", result.Name, domain.TopicPhasePlanning)
				return nil
			})
			if err != nil {
				// The JSON error object is printed and the error is then returned, so a
				// refusal exits non-zero in both output modes.
				if OutputFormat(*outputFormat).IsJSON() {
					_ = PrintJSON(map[string]any{"success": false, "error": err.Error()})
				}
				return err
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&approvedBy, "by", "operator", "Who is approving; recorded as approved_by")
	return cmd
}

// createTopicDeferCommand defers a topic to a date.
//
//nolint:dupl // Structurally parallel to the goal variant; frozen entity-specific strings prevent dedup
func createTopicDeferCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "defer <topic-name> [date]",
		Short: "Defer a topic to a specific date",
		Long: `Defer a topic to a specific date.

If no date is provided, defaults to +1d (tomorrow).

Date formats:
  +Nd                        - Relative days (e.g., +7d for 7 days from now)
  monday                     - Next occurrence of weekday
  2024-12-31                 - ISO date format (YYYY-MM-DD)
  2026-03-19T16:00:00+01:00  - Full datetime with timezone`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			topicName := args[0]
			dateStr := "+1d"
			if len(args) > 1 {
				dateStr = args[1]
			}

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			return runMutation(
				ctx,
				vaults,
				*outputFormat,
				func(ctx context.Context, vault *config.Vault) (ops.MutationResult, error) {
					storageConfig := storage.NewConfigFromVault(vault)
					topicStore := storage.NewTopicStorage(storageConfig)
					deferOp := ops.NewTopicDeferOperation(topicStore, currentDateTime)
					result, err := deferOp.Execute(
						ctx,
						vault.Path,
						topicName,
						dateStr,
						vault.Name,
					)
					if err != nil {
						return result, err
					}
					if !OutputFormat(*outputFormat).IsJSON() {
						fmt.Printf("📅 Topic deferred to %s: %s\n", result.Message, result.Name)
					}
					return result, nil
				},
			)
		},
	}
}

// createWorkOnTopicCommand marks a topic in_progress and starts a Claude session.
//
//nolint:dupl // Structurally parallel to the goal variant; frozen entity-specific strings prevent dedup
func createWorkOnTopicCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var mode string

	cmd := &cobra.Command{
		Use:   "work-on <topic-name>",
		Short: "Mark a topic as in_progress and start a Claude session",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			topicName := args[0]

			isInteractive, err := resolveSessionMode(ctx, mode)
			if err != nil {
				return err
			}

			currentUser, err := (*configLoader).GetCurrentUser(ctx)
			if err != nil {
				return errors.Wrap(ctx, err, "get current user")
			}

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			return dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				locker := ops.NewSessionLocker()
				starter := ops.NewClaudeSessionStarter(vault.GetClaudeScript(), locker)
				resumer := ops.NewClaudeResumer(vault.GetClaudeScript(), locker)
				storageConfig := storage.NewConfigFromVault(vault)
				topicStore := storage.NewTopicStorage(storageConfig)
				workOnOp := ops.NewTopicWorkOnOperation(topicStore, libtime.NewCurrentDateTime(), uuid.NewString, starter, resumer)
				sessionDir := vault.Path
				if dir := vault.GetSessionProjectDir(); dir != "" {
					sessionDir = dir
				}
				result, err := workOnOp.Execute(
					ctx,
					vault.Path,
					topicName,
					currentUser,
					vault.Name,
					isInteractive,
					sessionDir,
					vault,
				)
				return formatWorkOnResult(result, err, currentUser, *outputFormat)
			})
		},
	}

	cmd.Flags().StringVar(&mode, "mode", "auto", "Session mode: auto, interactive, or headless")
	return cmd
}

//nolint:dupl // Command groups are structurally similar but manage distinct entity types
func createThemeCommands(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "theme",
		Short: "Manage themes in the vault",
	}
	cmd.AddCommand(
		createGenericListCommand(
			ctx,
			configLoader,
			vaultName,
			"themes",
			func(c *storage.Config) string { return c.ThemesDir },
			outputFormat,
		),
	)
	cmd.AddCommand(
		createGenericLintCommand(
			ctx,
			configLoader,
			vaultName,
			"theme",
			func(c *storage.Config) string { return c.ThemesDir },
			func(c *storage.Config) string { return c.GoalsDir },
			outputFormat,
		),
	)
	cmd.AddCommand(
		createGenericSearchCommand(
			ctx,
			configLoader,
			vaultName,
			"themes",
			func(c *storage.Config) string { return c.ThemesDir },
			outputFormat,
		),
	)
	cmd.AddCommand(createEntityGetCommand(ctx, configLoader, vaultName, outputFormat, "theme",
		func(cfg *storage.Config) ops.EntityGetOperation {
			return ops.NewThemeGetOperation(storage.NewThemeStorage(cfg))
		},
	))
	cmd.AddCommand(createEntitySetCommand(ctx, configLoader, vaultName, outputFormat, "theme",
		func(cfg *storage.Config) ops.EntitySetOperation {
			return ops.NewThemeSetOperation(storage.NewThemeStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityClearCommand(ctx, configLoader, vaultName, outputFormat, "theme",
		func(cfg *storage.Config) ops.EntityClearOperation {
			return ops.NewThemeClearOperation(storage.NewThemeStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityShowCommand(ctx, configLoader, vaultName, outputFormat, "theme",
		func(cfg *storage.Config) ops.EntityShowOperation {
			return ops.NewThemeShowOperation(storage.NewThemeStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityListAddCommand(ctx, configLoader, vaultName, outputFormat, "theme",
		func(cfg *storage.Config) ops.EntityListAddOperation {
			return ops.NewThemeListAddOperation(storage.NewThemeStorage(cfg))
		},
	))
	cmd.AddCommand(
		createEntityListRemoveCommand(ctx, configLoader, vaultName, outputFormat, "theme",
			func(cfg *storage.Config) ops.EntityListRemoveOperation {
				return ops.NewThemeListRemoveOperation(storage.NewThemeStorage(cfg))
			},
		),
	)
	return cmd
}

//nolint:dupl // Command groups are structurally similar but manage distinct entity types
func createObjectiveCommands(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "objective",
		Short: "Manage objectives in the vault",
	}
	cmd.AddCommand(
		createGenericListCommand(
			ctx,
			configLoader,
			vaultName,
			"objectives",
			func(c *storage.Config) string { return c.ObjectivesDir },
			outputFormat,
		),
	)
	cmd.AddCommand(
		createGenericLintCommand(
			ctx,
			configLoader,
			vaultName,
			"objective",
			func(c *storage.Config) string { return c.ObjectivesDir },
			func(c *storage.Config) string { return c.GoalsDir },
			outputFormat,
		),
	)
	cmd.AddCommand(
		createGenericSearchCommand(
			ctx,
			configLoader,
			vaultName,
			"objectives",
			func(c *storage.Config) string { return c.ObjectivesDir },
			outputFormat,
		),
	)
	cmd.AddCommand(createEntityGetCommand(ctx, configLoader, vaultName, outputFormat, "objective",
		func(cfg *storage.Config) ops.EntityGetOperation {
			return ops.NewObjectiveGetOperation(storage.NewObjectiveStorage(cfg))
		},
	))
	cmd.AddCommand(createEntitySetCommand(ctx, configLoader, vaultName, outputFormat, "objective",
		func(cfg *storage.Config) ops.EntitySetOperation {
			return ops.NewObjectiveSetOperation(storage.NewObjectiveStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityClearCommand(ctx, configLoader, vaultName, outputFormat, "objective",
		func(cfg *storage.Config) ops.EntityClearOperation {
			return ops.NewObjectiveClearOperation(storage.NewObjectiveStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityShowCommand(ctx, configLoader, vaultName, outputFormat, "objective",
		func(cfg *storage.Config) ops.EntityShowOperation {
			return ops.NewObjectiveShowOperation(storage.NewObjectiveStorage(cfg))
		},
	))
	cmd.AddCommand(
		createEntityListAddCommand(ctx, configLoader, vaultName, outputFormat, "objective",
			func(cfg *storage.Config) ops.EntityListAddOperation {
				return ops.NewObjectiveListAddOperation(storage.NewObjectiveStorage(cfg))
			},
		),
	)
	cmd.AddCommand(
		createEntityListRemoveCommand(ctx, configLoader, vaultName, outputFormat, "objective",
			func(cfg *storage.Config) ops.EntityListRemoveOperation {
				return ops.NewObjectiveListRemoveOperation(storage.NewObjectiveStorage(cfg))
			},
		),
	)
	cmd.AddCommand(createObjectiveCompleteCommand(ctx, configLoader, vaultName, outputFormat))
	return cmd
}

func createObjectiveCompleteCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "complete <objective-name>",
		Short: "Mark an objective as complete",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			objectiveName := args[0]
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			return runMutation(
				ctx,
				vaults,
				*outputFormat,
				func(ctx context.Context, vault *config.Vault) (ops.MutationResult, error) {
					storageConfig := storage.NewConfigFromVault(vault)
					objectiveStore := storage.NewObjectiveStorage(storageConfig)
					completeOp := ops.NewObjectiveCompleteOperation(objectiveStore, currentDateTime)
					result, err := completeOp.Execute(ctx, vault.Path, objectiveName, vault.Name)
					if err != nil {
						return result, err
					}
					if !OutputFormat(*outputFormat).IsJSON() {
						fmt.Printf("✅ Objective completed: %s\n", result.Name)
					}
					return result, nil
				},
			)
		},
	}
}

//nolint:dupl // Command groups are structurally similar but manage distinct entity types
func createVisionCommands(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vision",
		Short: "Manage vision in the vault",
	}
	cmd.AddCommand(
		createGenericListCommand(
			ctx,
			configLoader,
			vaultName,
			"vision items",
			func(c *storage.Config) string { return c.VisionDir },
			outputFormat,
		),
	)
	cmd.AddCommand(
		createGenericLintCommand(
			ctx,
			configLoader,
			vaultName,
			"vision",
			func(c *storage.Config) string { return c.VisionDir },
			func(c *storage.Config) string { return c.GoalsDir },
			outputFormat,
		),
	)
	cmd.AddCommand(
		createGenericSearchCommand(
			ctx,
			configLoader,
			vaultName,
			"vision items",
			func(c *storage.Config) string { return c.VisionDir },
			outputFormat,
		),
	)
	cmd.AddCommand(createEntityGetCommand(ctx, configLoader, vaultName, outputFormat, "vision",
		func(cfg *storage.Config) ops.EntityGetOperation {
			return ops.NewVisionGetOperation(storage.NewVisionStorage(cfg))
		},
	))
	cmd.AddCommand(createEntitySetCommand(ctx, configLoader, vaultName, outputFormat, "vision",
		func(cfg *storage.Config) ops.EntitySetOperation {
			return ops.NewVisionSetOperation(storage.NewVisionStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityClearCommand(ctx, configLoader, vaultName, outputFormat, "vision",
		func(cfg *storage.Config) ops.EntityClearOperation {
			return ops.NewVisionClearOperation(storage.NewVisionStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityShowCommand(ctx, configLoader, vaultName, outputFormat, "vision",
		func(cfg *storage.Config) ops.EntityShowOperation {
			return ops.NewVisionShowOperation(storage.NewVisionStorage(cfg))
		},
	))
	cmd.AddCommand(createEntityListAddCommand(ctx, configLoader, vaultName, outputFormat, "vision",
		func(cfg *storage.Config) ops.EntityListAddOperation {
			return ops.NewVisionListAddOperation(storage.NewVisionStorage(cfg))
		},
	))
	cmd.AddCommand(
		createEntityListRemoveCommand(ctx, configLoader, vaultName, outputFormat, "vision",
			func(cfg *storage.Config) ops.EntityListRemoveOperation {
				return ops.NewVisionListRemoveOperation(storage.NewVisionStorage(cfg))
			},
		),
	)
	return cmd
}

func createDecisionCommands(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	decisionCmd := &cobra.Command{
		Use:   "decision",
		Short: "Manage decisions in the vault",
	}
	decisionCmd.AddCommand(createDecisionListCommand(ctx, configLoader, vaultName, outputFormat))
	decisionCmd.AddCommand(createDecisionAckCommand(ctx, configLoader, vaultName, outputFormat))
	return decisionCmd
}

func createDecisionListCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var showReviewed bool
	var showAll bool

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List decisions pending review",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}
			var allItems []ops.DecisionListItem
			for _, vault := range vaults {
				storageConfig := storage.NewConfigFromVault(vault)
				decisionStore := storage.NewDecisionStorage(storageConfig)
				listOp := ops.NewDecisionListOperation(decisionStore)
				items, err := listOp.Execute(ctx, vault.Path, vault.Name, showReviewed, showAll)
				if err != nil {
					slog.Warn("vault error", "vault", vault.Name, "error", err)
					continue
				}
				if OutputFormat(*outputFormat).IsJSON() {
					allItems = append(allItems, items...)
				} else {
					for _, item := range items {
						reviewStatus := "unreviewed"
						if item.Reviewed {
							reviewStatus = "reviewed"
						}
						fmt.Printf("[%s] %s\n", reviewStatus, item.Name)
					}
				}
			}
			if OutputFormat(*outputFormat).IsJSON() {
				return PrintJSON(allItems)
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&showReviewed, "reviewed", false, "Show only reviewed decisions")
	cmd.Flags().BoolVar(&showAll, "all", false, "Show all decisions (reviewed and unreviewed)")
	return cmd
}

func createDecisionAckCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var statusOverride string

	cmd := &cobra.Command{
		Use:   "ack <decision-name>",
		Short: "Acknowledge a decision (mark as reviewed)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			decisionName := args[0]
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			return runMutation(
				ctx,
				vaults,
				*outputFormat,
				func(ctx context.Context, vault *config.Vault) (ops.MutationResult, error) {
					storageConfig := storage.NewConfigFromVault(vault)
					decisionStore := storage.NewDecisionStorage(storageConfig)
					ackOp := ops.NewDecisionAckOperation(decisionStore, currentDateTime)
					result, err := ackOp.Execute(
						ctx,
						vault.Path,
						vault.Name,
						decisionName,
						statusOverride,
					)
					if err != nil {
						return result, err
					}
					if !OutputFormat(*outputFormat).IsJSON() {
						fmt.Printf("Acknowledged: %s\n", result.Name)
					}
					return result, nil
				},
			)
		},
	}

	cmd.Flags().StringVar(&statusOverride, "status", "", "Override the decision's status field")
	return cmd
}

func createSearchCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var topK int

	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search the entire vault using semantic search",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			for _, vault := range vaults {
				if len(vaults) > 1 && OutputFormat(*outputFormat).IsPlain() {
					fmt.Printf("=== %s ===\n", vault.Name)
				}

				searchOp := ops.NewSearchOperation()
				results, err := searchOp.Execute(ctx, vault.Path, "", query, topK)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(results)
				}
				fmt.Println(strings.Join(results, "\n"))
			}

			return nil
		},
	}

	cmd.Flags().IntVar(&topK, "top-k", 5, "Maximum number of results to return")

	return cmd
}

// createGenericSearchCommand creates a search command for any page type.
func createGenericSearchCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	pageType string,
	getDirFunc func(*storage.Config) string,
	outputFormat *string,
) *cobra.Command {
	var topK int

	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: fmt.Sprintf("Search %s using semantic search", pageType),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := args[0]
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			for _, vault := range vaults {
				if len(vaults) > 1 && OutputFormat(*outputFormat).IsPlain() {
					fmt.Printf("=== %s ===\n", vault.Name)
				}

				storageConfig := storage.NewConfigFromVault(vault)
				scopeDir := getDirFunc(storageConfig)

				searchOp := ops.NewSearchOperation()
				results, err := searchOp.Execute(ctx, vault.Path, scopeDir, query, topK)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(results)
				}
				fmt.Println(strings.Join(results, "\n"))
			}

			return nil
		},
	}

	cmd.Flags().IntVar(&topK, "top-k", 5, "Maximum number of results to return")

	return cmd
}

//nolint:dupl,gocognit,nestif // Mutation commands have similar structure but different operations
func createTaskGetCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "get <task-name> <key>",
		Short: "Get a frontmatter field value",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]
			key := args[1]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				taskStore := storage.NewTaskStorage(storageConfig)
				getOp := ops.NewFrontmatterGetOperation(taskStore)
				value, err := getOp.Execute(ctx, vault.Path, taskName, key)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					result := map[string]any{
						"key":   key,
						"value": value,
						"name":  taskName,
					}
					return PrintJSON(result)
				}
				fmt.Println(value)
				return nil
			})
			if err != nil {
				if OutputFormat(*outputFormat).IsJSON() {
					result := map[string]any{
						"success": false,
						"error":   err.Error(),
					}
					return PrintJSON(result)
				}
				return err
			}
			return nil
		},
	}
}

//nolint:dupl,gocognit,nestif // Mutation commands have similar structure but different operations
//nolint:dupl,gocognit,nestif // Mutation commands have similar structure but different operations
func createTaskAppendMetricsSessionCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "append-metrics-session <task-name> <session-id>",
		Short: "Append one metrics_sessions entry to a task",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]
			sessionID := args[1]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				appendOp := ops.NewAppendMetricsSessionOperation(
					storage.NewTaskStorage(storageConfig),
					libtime.NewCurrentDateTime(),
				)
				return appendOp.Execute(ctx, vault.Path, taskName, sessionID)
			})
			if err != nil {
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": false,
						"error":   err.Error(),
					})
				}
				return err
			}
			if OutputFormat(*outputFormat).IsJSON() {
				return PrintJSON(map[string]any{
					"success":    true,
					"name":       taskName,
					"session_id": sessionID,
				})
			}
			fmt.Printf("✅ Appended metrics session %s to: %s\n", sessionID, taskName)
			return nil
		},
	}
}

//nolint:dupl,gocognit,nestif // Mutation commands have similar structure but different operations
func createTaskRemoveMetricsSessionCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "remove-metrics-session <task-name> <session-id>",
		Short: "Remove every metrics_sessions entry carrying one session id from a task",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]
			sessionID := args[1]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				removeOp := ops.NewRemoveMetricsSessionOperation(
					storage.NewTaskStorage(storageConfig),
				)
				return removeOp.Execute(ctx, vault.Path, taskName, sessionID)
			})
			if err != nil {
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": false,
						"error":   err.Error(),
					})
				}
				return err
			}
			if OutputFormat(*outputFormat).IsJSON() {
				return PrintJSON(map[string]any{
					"success":    true,
					"name":       taskName,
					"session_id": sessionID,
				})
			}
			fmt.Printf("✅ Removed metrics session %s from: %s\n", sessionID, taskName)
			return nil
		},
	}
}

func createTaskSetCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var reason, gateSuccessor, by string
	var force bool
	cmd := &cobra.Command{
		Use:   "set <task-name> <key> <value>",
		Short: "Set a frontmatter field value",
		Args:  cobra.ExactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]
			key := args[1]
			value := args[2]

			// --by names the actor that set the flag, and is meaningful only for
			// the flag key; it is not a general-purpose actor field. The check
			// runs here, before the dispatcher, because the frozen JSON branch
			// below swallows an error raised inside the callback and
			// `task set --output json` would exit 0. It is keyed on
			// Changed("by"), not on the value, so the "unknown" default does not
			// break every existing non-flag `task set`.
			if cmd.Flags().Changed("by") && key != "flag" {
				return errors.Wrapf(ctx, validation.Error,
					"--by is accepted only for the flag key; got --by with key %q. Use `vault-cli task set %q flag true --by <actor>`",
					key, taskName,
				)
			}

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			publisher, err := escalationPublisher(ctx, configLoader)
			if err != nil {
				return err
			}

			currentDateTime := libtime.NewCurrentDateTime()

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				taskStore := storage.NewTaskStorage(storageConfig)
				setOp := ops.NewFrontmatterSetOperation(
					taskStore,
					currentDateTime,
					publisher,
					vault.Name,
					vault.GetTasksDir(),
					ops.NewOpenPullRequestLister(),
				)
				if err := setOp.Execute(ctx, vault.Path, taskName, key, value, reason, gateSuccessor, by, force); err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					result := map[string]any{
						"success": true,
						"key":     key,
						"value":   value,
						"name":    taskName,
					}
					return PrintJSON(result)
				}
				fmt.Printf("✅ Set %s=%s on: %s\n", key, value, taskName)
				return nil
			})
			if err != nil {
				if OutputFormat(*outputFormat).IsJSON() {
					result := map[string]any{
						"success": false,
						"error":   err.Error(),
					}
					return PrintJSON(result)
				}
				return err
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&reason, "reason", "", "Close-out reason (aborted_reason); required for aborted, optional for completed")
	cmd.Flags().StringVar(&gateSuccessor, "gate-successor", "", "Where any risk gate moves, or 'none' (gate_successor); required for aborted, optional for completed")
	cmd.Flags().StringVar(&by, "by", "unknown", "Who is setting the flag; recorded as flag_set_by. operator or legacy with flag true also sets running: true unless the page is completed or aborted. Accepted only for the flag key")
	cmd.Flags().BoolVar(&force, "force", false, "Allow a phase regression (e.g. execution -> todo) on an in-progress task for a deliberate reset")
	return cmd
}

// taskApprovePreservationHelp is the re-approval paragraph of `task approve`'s
// long help. It is kept out of the constructor so the function stays within the
// length limit.
const taskApprovePreservationHelp = "An existing approved_at is preserved on re-approval: " +
	"a row that already carries approved_by or approved_at is already approved, so the " +
	"command does not re-approve it. It completes the transition by moving the phase to " +
	"planning and leaves the record exactly as it is — it never overwrites either key, " +
	"never fabricates a missing one, and never refreshes approved_at. The act of " +
	"re-approval is recorded in its own key: reapproved_at is written only on a " +
	"re-approval and refreshed by each one, so a reader can tell a row re-approved a " +
	"minute ago from one that was never re-approved."

// createTaskApproveCommand builds `vault-cli task approve`, the CLI surface over
// the pkg/ops approval operation. It performs the recorded todo -> planning
// transition and, unlike the other mutation verbs, exits non-zero when a
// refusal is printed as JSON.
//
//nolint:dupl // Mutation commands have similar structure but different operations
func createTaskApproveCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var approvedBy string
	var assigneeFlag string

	cmd := &cobra.Command{
		Use:   "approve <task-name>",
		Short: "Approve a task in the operator's inbox (todo -> planning)",
		Long: "Approve a task in the operator's inbox: it moves a todo task to planning and " +
			"records approved_by and approved_at in one write.\n\n" +
			taskApprovePreservationHelp + "\n\n" +
			"Approval is unbounded: it never refuses on a count of approved rows. What opens " +
			"a task is governed by flag provenance, not by a count — /supervisor:open --flagged " +
			"opens only rows whose flag_set_by is operator or legacy, and an agent cannot cause " +
			"an open by approving a row.\n\n" +
			"An operator-set flag (flag: true, flag_set_by operator or legacy) is also an " +
			"approval: `task work-on` moves such a todo task to planning without writing " +
			"approved_by / approved_at.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]

			// An unresolvable current_user is not fatal here: the operation refuses only
			// when neither --assignee nor the task's existing assignee names an owner, so
			// a task that already carries one stays approvable on a host with no
			// current_user configured. Passing "" lets that keep case proceed.
			currentUser, err := (*configLoader).GetCurrentUser(ctx)
			if err != nil {
				currentUser = ""
			}

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			currentDateTime := libtime.NewCurrentDateTime()

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				taskStore := storage.NewTaskStorage(storageConfig)
				approveOp := ops.NewTaskApproveOperation(taskStore, currentDateTime)
				result, err := approveOp.Execute(
					ctx,
					vault.Path,
					taskName,
					vault.Name,
					approvedBy,
					assigneeFlag,
					currentUser,
				)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": true,
						"name":    result.Name,
						"phase":   string(domain.TaskPhasePlanning),
					})
				}
				fmt.Printf("✅ Approved %s: phase %s\n", result.Name, domain.TaskPhasePlanning)
				return nil
			})
			if err != nil {
				// The JSON error object is printed and the error is then returned, so a
				// refusal exits non-zero in both output modes. This deliberately differs
				// from `task set`, whose frozen JSON branch returns PrintJSON's nil result
				// and exits 0 on a refusal.
				if OutputFormat(*outputFormat).IsJSON() {
					_ = PrintJSON(map[string]any{"success": false, "error": err.Error()})
				}
				return err
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&approvedBy, "by", "operator", "Who is approving; recorded as approved_by")
	cmd.Flags().StringVar(&assigneeFlag, "assignee", "", "Set the task's assignee; overrides an empty or existing assignee (defaults to the configured current user)")
	return cmd
}

// createTaskRequestReviewCommand builds `vault-cli task request-review`, the
// CLI surface over the pkg/ops request-review operation. It moves a task from
// phase execution to phase human_review when only the operator's verdict
// remains, and like `task approve` exits non-zero when a refusal is printed as
// JSON.
//
//nolint:dupl // Mutation commands have similar structure but different operations
func createTaskRequestReviewCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "request-review <task-name>",
		Short: "Move a task from execution to human_review when only the operator's verdict remains",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				taskStore := storage.NewTaskStorage(storageConfig)
				requestOp := ops.NewTaskRequestReviewOperation(taskStore)
				result, err := requestOp.Execute(ctx, vault.Path, taskName, vault.Name)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": true,
						"name":    result.Name,
						"phase":   string(domain.TaskPhaseHumanReview),
					})
				}
				fmt.Printf(
					"✅ Requested review of %s: phase %s\n",
					result.Name,
					domain.TaskPhaseHumanReview,
				)
				return nil
			})
			if err != nil {
				// The JSON error object is printed and the error is then returned,
				// so a refusal exits non-zero in both output modes — matching
				// `task approve`.
				if OutputFormat(*outputFormat).IsJSON() {
					_ = PrintJSON(map[string]any{"success": false, "error": err.Error()})
				}
				return err
			}
			return nil
		},
	}
	return cmd
}

// createTaskAnswerCommand builds `vault-cli task answer`, the CLI surface over
// the pkg/ops answer operation. It records the operator's answers into the
// named task's Open Questions section and, like `task approve`, exits non-zero
// when a refusal is printed as JSON.
//
//nolint:dupl // Mutation commands have similar structure but different operations
func createTaskAnswerCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	var rawAnswers []string

	cmd := &cobra.Command{
		Use:   "answer <task-name>",
		Short: "Record answers to a task's Open Questions section",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]

			answers, err := parseOpenAnswers(ctx, rawAnswers)
			if err != nil {
				return err
			}

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				taskStore := storage.NewTaskStorage(storageConfig)
				answerOp := ops.NewTaskAnswerOperation(taskStore)
				result, err := answerOp.Execute(ctx, vault.Path, taskName, vault.Name, answers)
				if err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(map[string]any{
						"success": true,
						"name":    result.Name,
						"answers": len(answers),
					})
				}
				fmt.Printf("✅ Answered %d question(s) on %s\n", len(answers), result.Name)
				return nil
			})
			if err != nil {
				// The JSON error object is printed and the error is then returned,
				// so a refusal exits non-zero in both output modes — matching
				// `task approve`.
				if OutputFormat(*outputFormat).IsJSON() {
					_ = PrintJSON(map[string]any{"success": false, "error": err.Error()})
				}
				return err
			}
			return nil
		},
	}
	cmd.Flags().
		StringArrayVar(&rawAnswers, "answer", nil, "Answer as <index>=<text>; repeat for each open question")
	return cmd
}

// parseOpenAnswers parses the repeatable --answer flag values into answers. Each
// value is `<index>=<text>`; a missing `=`, a non-numeric or non-positive index,
// or an empty text is a usage error naming the offending value. At least one
// value is required.
func parseOpenAnswers(ctx context.Context, raw []string) ([]domain.OpenAnswer, error) {
	if len(raw) == 0 {
		return nil, errors.Errorf(
			ctx,
			"--answer is required: pass at least one --answer <index>=<text>",
		)
	}

	answers := make([]domain.OpenAnswer, 0, len(raw))
	for _, value := range raw {
		indexText, answerText, found := strings.Cut(value, "=")
		if !found {
			return nil, errors.Errorf(
				ctx,
				"invalid --answer %q: expected <index>=<text>",
				value,
			)
		}
		index, err := strconv.Atoi(strings.TrimSpace(indexText))
		if err != nil || index < 1 {
			return nil, errors.Errorf(
				ctx,
				"invalid --answer %q: index %q is not a positive integer",
				value, indexText,
			)
		}
		answer := strings.TrimSpace(answerText)
		if answer == "" {
			return nil, errors.Errorf(
				ctx,
				"invalid --answer %q: answer text must not be empty",
				value,
			)
		}
		// TrimSpace removes a leading or trailing break but not an embedded one,
		// and an answer is written into the task file as a single line. Reject it
		// here so the operator gets a usage error rather than a refusal after the
		// task has been read.
		if strings.ContainsAny(answer, "\r\n") {
			return nil, errors.Errorf(
				ctx,
				"invalid --answer %q: answer text must be a single line",
				value,
			)
		}
		answers = append(answers, domain.OpenAnswer{Index: index, Answer: answer})
	}
	return answers, nil
}

//nolint:dupl,gocognit,nestif // Mutation commands have similar structure but different operations
func createTaskClearCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "clear <task-name> <key>",
		Short: "Clear a frontmatter field value",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]
			key := args[1]

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			publisher, err := escalationPublisher(ctx, configLoader)
			if err != nil {
				return err
			}

			dispatcher := ops.NewVaultDispatcher()
			err = dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				taskStore := storage.NewTaskStorage(storageConfig)
				clearOp := ops.NewFrontmatterClearOperation(taskStore, publisher, vault.Name, vault.GetTasksDir())
				if err := clearOp.Execute(ctx, vault.Path, taskName, key); err != nil {
					return err
				}
				if OutputFormat(*outputFormat).IsJSON() {
					result := map[string]any{
						"success": true,
						"key":     key,
						"name":    taskName,
					}
					return PrintJSON(result)
				}
				fmt.Printf("✅ Cleared %s on: %s\n", key, taskName)
				return nil
			})
			if err != nil {
				if OutputFormat(*outputFormat).IsJSON() {
					result := map[string]any{
						"success": false,
						"error":   err.Error(),
					}
					return PrintJSON(result)
				}
				return err
			}
			return nil
		},
	}
}

func createTaskShowCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "show <task-name>",
		Short: "Show full detail for a single task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			taskName := args[0]
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			dispatcher := ops.NewVaultDispatcher()
			return dispatcher.FirstSuccess(ctx, vaults, func(vault *config.Vault) error {
				storageConfig := storage.NewConfigFromVault(vault)
				taskStore := storage.NewTaskStorage(storageConfig)
				showOp := ops.NewShowOperation(taskStore)
				detail, err := showOp.Execute(ctx, vault.Path, vault.Name, taskName)
				if err != nil {
					return errors.Wrap(ctx, err, "show task")
				}
				if OutputFormat(*outputFormat).IsJSON() {
					return PrintJSON(detail)
				}
				fmt.Printf("Task: %s\n", detail.Name)
				fmt.Printf("Status: %s\n", detail.Status)
				if detail.Assignee != "" {
					fmt.Printf("Assignee: %s\n", detail.Assignee)
				}
				if detail.Priority != 0 {
					fmt.Printf("Priority: %d\n", detail.Priority)
				}
				if detail.Phase != "" {
					fmt.Printf("Phase: %s\n", detail.Phase)
				}
				return nil
			})
		},
	}
}

func createTaskWatchCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "watch",
		Short: "Watch task folders for changes (streaming JSON output)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(
				cmd.ErrOrStderr(),
				"DEPRECATED: 'vault-cli task watch' is deprecated; use 'vault-cli watch' instead. See spec 011.",
			)

			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			watchOp := ops.NewWatchOperation()
			return watchOp.Execute(
				ctx,
				buildWatchTargets(vaults),
				func(event ops.WatchEvent) error {
					enc := json.NewEncoder(os.Stdout)
					return enc.Encode(event)
				},
			)
		},
	}
}

// parseWatchTypes validates and parses the --types flag value.
// Returns nil typeFilter (all types) when the flag was not set.
func parseWatchTypes(ctx context.Context, changed bool, typesStr string) ([]string, error) {
	if !changed {
		return nil, nil
	}
	if typesStr == "" {
		return nil, errors.Errorf(
			ctx,
			"--types requires at least one value; valid values: task, goal, theme, objective",
		)
	}
	validKinds := []string{"task", "goal", "theme", "objective"}
	parts := strings.Split(typesStr, ",")
	for _, part := range parts {
		if !watchTypeIsValid(part, validKinds) {
			return nil, errors.Errorf(
				ctx,
				"unknown type %q in --types; valid values: task, goal, theme, objective",
				part,
			)
		}
	}
	return parts, nil
}

func watchTypeIsValid(part string, validKinds []string) bool {
	for _, v := range validKinds {
		if part == v {
			return true
		}
	}
	return false
}

func watchEventMatchesFilter(event ops.WatchEvent, typeFilter []string) bool {
	if len(typeFilter) == 0 {
		return true
	}
	for _, t := range typeFilter {
		if event.Type == t {
			return true
		}
	}
	return false
}

func createWatchCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
) *cobra.Command {
	var typesStr string
	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Watch vault directories for changes (streaming JSON output)",
		Long: `Watch tasks, goals, themes, and objectives directories for file changes.
Emits one newline-delimited JSON event per debounced change.

Each event includes:
  event  - change type: created, modified, deleted
  name   - filename without .md extension
  vault  - vault name
  path   - vault-relative file path
  type   - entity kind: task, goal, theme, objective

Use --vault with a comma-separated vault list to watch several vaults in one
process, e.g. --vault personal,trading. Omit --vault to watch every configured
vault. Every event names its own vault in the vault field.

Use --types to filter to a subset of entity kinds.
Valid type values: task, goal, theme, objective`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			typeFilter, err := parseWatchTypes(ctx, cmd.Flags().Lookup("types").Changed, typesStr)
			if err != nil {
				return err
			}

			vaults, err := getWatchVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			targets := buildWatchTargets(vaults)
			watchOp := ops.NewWatchOperation()
			return watchOp.Execute(ctx, targets, func(event ops.WatchEvent) error {
				if !watchEventMatchesFilter(event, typeFilter) {
					return nil
				}
				enc := json.NewEncoder(os.Stdout)
				return enc.Encode(event)
			})
		},
	}
	cmd.Flags().
		StringVar(&typesStr, "types", "", "Comma-separated entity types to emit (task,goal,theme,objective). Omit for all types.")
	return cmd
}

func buildWatchTargets(vaults []*config.Vault) []ops.WatchTarget {
	targets := make([]ops.WatchTarget, 0, len(vaults))
	for _, vault := range vaults {
		targets = append(targets, ops.WatchTarget{
			VaultPath: vault.Path,
			VaultName: vault.Name,
			WatchDirs: []ops.WatchDir{
				{Dir: vault.GetTasksDir(), Kind: "task"},
				{Dir: vault.GetGoalsDir(), Kind: "goal"},
				{Dir: vault.GetThemesDir(), Kind: "theme"},
				{Dir: vault.GetObjectivesDir(), Kind: "objective"},
			},
		})
	}
	return targets
}

// configListEntry is the JSON projection `config list --output json` emits.
// Embedding the stored vault keeps every existing key unchanged and cannot
// drift when config.Vault grows; the two outer fields shadow the stored
// launcher keys with the resolved values a consumer reads instead of
// re-deriving them from claude_script.
type configListEntry struct {
	*config.Vault
	WorkerLauncher  string `json:"worker_launcher,omitempty"`
	ManagerLauncher string `json:"manager_launcher,omitempty"`
}

func createConfigListCommand(
	ctx context.Context,
	configLoader *config.Loader,
	vaultName *string,
	outputFormat *string,
) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List configured vaults",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			vaults, err := getVaults(ctx, configLoader, vaultName)
			if err != nil {
				return errors.Wrap(ctx, err, "get vaults")
			}

			if OutputFormat(*outputFormat).IsJSON() {
				entries := make([]configListEntry, 0, len(vaults))
				for _, vault := range vaults {
					entries = append(entries, configListEntry{
						Vault:           vault,
						WorkerLauncher:  vault.GetWorkerLauncher(),
						ManagerLauncher: vault.GetManagerLauncher(),
					})
				}
				return PrintJSON(entries)
			}

			for _, vault := range vaults {
				fmt.Printf("%s\t%s\n", vault.Name, vault.Path)
			}
			return nil
		},
	}
}

func createConfigCurrentUserCommand(
	ctx context.Context,
	configLoader *config.Loader,
) *cobra.Command {
	return &cobra.Command{
		Use:   "current-user",
		Short: "Print the current user",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			user, err := (*configLoader).GetCurrentUser(ctx)
			if err != nil {
				return errors.Wrap(ctx, err, "get current user")
			}
			fmt.Println(user)
			return nil
		},
	}
}

// Execute is the main entry point for the CLI.
func Execute() {
	ctx := context.Background()
	if err := Run(ctx, os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		var coder interface{ ExitCode() int }
		if stderrors.As(err, &coder) {
			os.Exit(coder.ExitCode())
		}
		os.Exit(1)
	}
}
