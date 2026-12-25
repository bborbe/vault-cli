// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mocks

import (
	vaultmocks "github.com/bborbe/vault/mocks"
)

// Type aliases re-exporting the counterfeiter mocks that moved to
// github.com/bborbe/vault/mocks, so consumers importing the old
// github.com/bborbe/vault-cli/mocks path keep compiling.

type A2ADefaultClusterWriter = vaultmocks.A2ADefaultClusterWriter
type AppendMetricsSessionOperation = vaultmocks.AppendMetricsSessionOperation
type BaselineWriter = vaultmocks.BaselineWriter
type ClaudeResumer = vaultmocks.ClaudeResumer
type ClaudeSessionStarter = vaultmocks.ClaudeSessionStarter
type CompleteOperation = vaultmocks.CompleteOperation
type CountsOperation = vaultmocks.CountsOperation
type DailyNoteStorage = vaultmocks.DailyNoteStorage
type DecisionAckOperation = vaultmocks.DecisionAckOperation
type DecisionListOperation = vaultmocks.DecisionListOperation
type DecisionStorage = vaultmocks.DecisionStorage
type DeferOperation = vaultmocks.DeferOperation
type EnsureAllTaskIdentifiersOperation = vaultmocks.EnsureAllTaskIdentifiersOperation
type EntityClearOperation = vaultmocks.EntityClearOperation
type EntityGetOperation = vaultmocks.EntityGetOperation
type EntityListAddOperation = vaultmocks.EntityListAddOperation
type EntityListRemoveOperation = vaultmocks.EntityListRemoveOperation
type EntitySetOperation = vaultmocks.EntitySetOperation
type EntityShowOperation = vaultmocks.EntityShowOperation
type EscalationPublisher = vaultmocks.EscalationPublisher
type FrontmatterClearOperation = vaultmocks.FrontmatterClearOperation
type FrontmatterGetOperation = vaultmocks.FrontmatterGetOperation
type FrontmatterSetOperation = vaultmocks.FrontmatterSetOperation
type GoalApproveOperation = vaultmocks.GoalApproveOperation
type GoalCompleteOperation = vaultmocks.GoalCompleteOperation
type GoalDeferOperation = vaultmocks.GoalDeferOperation
type GoalStorage = vaultmocks.GoalStorage
type GoalTaskLinkSyncOperation = vaultmocks.GoalTaskLinkSyncOperation
type GoalWorkOnOperation = vaultmocks.GoalWorkOnOperation
type IndexDirectoryLister = vaultmocks.IndexDirectoryLister
type IndexMetrics = vaultmocks.IndexMetrics
type IndexPageIndex = vaultmocks.IndexPageIndex
type IndexPageReader = vaultmocks.IndexPageReader
type IndexStore = vaultmocks.IndexStore
type InteractionCounter = vaultmocks.InteractionCounter
type LintOperation = vaultmocks.LintOperation
type ListOperation = vaultmocks.ListOperation
type Loader = vaultmocks.Loader
type ObjectiveCompleteOperation = vaultmocks.ObjectiveCompleteOperation
type ObjectiveStorage = vaultmocks.ObjectiveStorage
type OpenPullRequestLister = vaultmocks.OpenPullRequestLister
type PageStorage = vaultmocks.PageStorage
type RemoveMetricsSessionOperation = vaultmocks.RemoveMetricsSessionOperation
type ResolveOperation = vaultmocks.ResolveOperation
type RollupWeeklyOperation = vaultmocks.RollupWeeklyOperation
type SearchOperation = vaultmocks.SearchOperation
type ShowOperation = vaultmocks.ShowOperation
type Storage = vaultmocks.Storage
type TaskAnswerOperation = vaultmocks.TaskAnswerOperation
type TaskApproveOperation = vaultmocks.TaskApproveOperation
type TaskRequestReviewOperation = vaultmocks.TaskRequestReviewOperation
type TaskStorage = vaultmocks.TaskStorage
type ThemeStorage = vaultmocks.ThemeStorage
type TopicApproveOperation = vaultmocks.TopicApproveOperation
type TopicCompleteOperation = vaultmocks.TopicCompleteOperation
type TopicDeferOperation = vaultmocks.TopicDeferOperation
type TopicStorage = vaultmocks.TopicStorage
type TopicWorkOnOperation = vaultmocks.TopicWorkOnOperation
type UpdateOperation = vaultmocks.UpdateOperation
type VaultDispatcher = vaultmocks.VaultDispatcher
type VisionStorage = vaultmocks.VisionStorage
type WatchOperation = vaultmocks.WatchOperation
type WorkOnOperation = vaultmocks.WorkOnOperation
