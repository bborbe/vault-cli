// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package domain re-exports github.com/bborbe/vault/pkg/domain so consumers can switch one at a time.
package domain

import (
	"github.com/bborbe/vault/pkg/domain"
)

type CheckboxItem = domain.CheckboxItem
type Content = domain.Content
type Decision = domain.Decision
type DecisionID = domain.DecisionID
type FileMetadata = domain.FileMetadata
type FrontmatterMap = domain.FrontmatterMap
type Goal = domain.Goal
type GoalFrontmatter = domain.GoalFrontmatter
type GoalID = domain.GoalID
type GoalPhase = domain.GoalPhase
type GoalPhases = domain.GoalPhases
type GoalStatus = domain.GoalStatus
type GoalStatuses = domain.GoalStatuses
type MetricsCycle = domain.MetricsCycle
type MetricsSession = domain.MetricsSession
type Objective = domain.Objective
type ObjectiveFrontmatter = domain.ObjectiveFrontmatter
type ObjectiveID = domain.ObjectiveID
type ObjectiveStatus = domain.ObjectiveStatus
type ObjectiveStatuses = domain.ObjectiveStatuses
type OpenAnswer = domain.OpenAnswer
type OpenQuestion = domain.OpenQuestion
type Page = domain.Page
type Priority = domain.Priority
type RecurringInterval = domain.RecurringInterval
type ResolveCandidate = domain.ResolveCandidate
type ResolveResult = domain.ResolveResult
type Task = domain.Task
type TaskFrontmatter = domain.TaskFrontmatter
type TaskID = domain.TaskID
type TaskPhase = domain.TaskPhase
type TaskPhases = domain.TaskPhases
type TaskStatus = domain.TaskStatus
type TaskStatuses = domain.TaskStatuses
type Theme = domain.Theme
type ThemeFrontmatter = domain.ThemeFrontmatter
type ThemeID = domain.ThemeID
type ThemeStatus = domain.ThemeStatus
type ThemeStatuses = domain.ThemeStatuses
type Topic = domain.Topic
type TopicFrontmatter = domain.TopicFrontmatter
type TopicPhase = domain.TopicPhase
type TopicPhases = domain.TopicPhases
type Vision = domain.Vision
type VisionFrontmatter = domain.VisionFrontmatter
type VisionID = domain.VisionID
type VisionStatus = domain.VisionStatus
type VisionStatuses = domain.VisionStatuses

const GoalPhaseAIReview = domain.GoalPhaseAIReview
const GoalPhaseDone = domain.GoalPhaseDone
const GoalPhaseExecution = domain.GoalPhaseExecution
const GoalPhaseHumanReview = domain.GoalPhaseHumanReview
const GoalPhasePlanning = domain.GoalPhasePlanning
const GoalPhaseTodo = domain.GoalPhaseTodo
const GoalStatusAborted = domain.GoalStatusAborted
const GoalStatusActive = domain.GoalStatusActive
const GoalStatusBacklog = domain.GoalStatusBacklog
const GoalStatusCompleted = domain.GoalStatusCompleted
const GoalStatusHold = domain.GoalStatusHold
const GoalStatusInProgress = domain.GoalStatusInProgress
const GoalStatusNext = domain.GoalStatusNext
const GoalStatusOnHold = domain.GoalStatusOnHold
const ObjectiveStatusActive = domain.ObjectiveStatusActive
const ObjectiveStatusCompleted = domain.ObjectiveStatusCompleted
const ObjectiveStatusOnHold = domain.ObjectiveStatusOnHold
const TaskPhaseAIReview = domain.TaskPhaseAIReview
const TaskPhaseDone = domain.TaskPhaseDone
const TaskPhaseExecution = domain.TaskPhaseExecution
const TaskPhaseHumanReview = domain.TaskPhaseHumanReview
const TaskPhaseInProgress = domain.TaskPhaseInProgress
const TaskPhasePlanning = domain.TaskPhasePlanning
const TaskPhaseTodo = domain.TaskPhaseTodo
const TaskStatusAborted = domain.TaskStatusAborted
const TaskStatusBacklog = domain.TaskStatusBacklog
const TaskStatusCompleted = domain.TaskStatusCompleted
const TaskStatusHold = domain.TaskStatusHold
const TaskStatusInProgress = domain.TaskStatusInProgress
const TaskStatusNext = domain.TaskStatusNext
const TaskStatusTodo = domain.TaskStatusTodo
const ThemeStatusActive = domain.ThemeStatusActive
const ThemeStatusArchived = domain.ThemeStatusArchived
const ThemeStatusCompleted = domain.ThemeStatusCompleted
const TopicPhaseAIReview = domain.TopicPhaseAIReview
const TopicPhaseDone = domain.TopicPhaseDone
const TopicPhaseExecution = domain.TopicPhaseExecution
const TopicPhaseHumanReview = domain.TopicPhaseHumanReview
const TopicPhasePlanning = domain.TopicPhasePlanning
const TopicPhaseTodo = domain.TopicPhaseTodo
const TopicStatusCompleted = domain.TopicStatusCompleted
const TopicStatusInProgress = domain.TopicStatusInProgress
const VisionStatusActive = domain.VisionStatusActive
const VisionStatusArchived = domain.VisionStatusArchived
const VisionStatusCompleted = domain.VisionStatusCompleted

var AvailableGoalPhases = domain.AvailableGoalPhases
var AvailableGoalStatuses = domain.AvailableGoalStatuses
var AvailableObjectiveStatuses = domain.AvailableObjectiveStatuses
var AvailableTaskPhases = domain.AvailableTaskPhases
var AvailableTaskStatuses = domain.AvailableTaskStatuses
var AvailableThemeStatuses = domain.AvailableThemeStatuses
var AvailableTopicPhases = domain.AvailableTopicPhases
var AvailableVisionStatuses = domain.AvailableVisionStatuses
var BlockedByIsScalar = domain.BlockedByIsScalar
var IsValidTaskPhase = domain.IsValidTaskPhase
var IsValidTaskStatus = domain.IsValidTaskStatus
var NewDecision = domain.NewDecision
var NewFrontmatterMap = domain.NewFrontmatterMap
var NewGoal = domain.NewGoal
var NewGoalFrontmatter = domain.NewGoalFrontmatter
var NewObjective = domain.NewObjective
var NewObjectiveFrontmatter = domain.NewObjectiveFrontmatter
var NewPage = domain.NewPage
var NewTask = domain.NewTask
var NewTaskFrontmatter = domain.NewTaskFrontmatter
var NewTheme = domain.NewTheme
var NewThemeFrontmatter = domain.NewThemeFrontmatter
var NewTopic = domain.NewTopic
var NewTopicFrontmatter = domain.NewTopicFrontmatter
var NewVision = domain.NewVision
var NewVisionFrontmatter = domain.NewVisionFrontmatter
var NormalizeTaskPhase = domain.NormalizeTaskPhase
var NormalizeTaskStatus = domain.NormalizeTaskStatus
var ParseRecurringInterval = domain.ParseRecurringInterval
var ParseRecurringIntervalDefault = domain.ParseRecurringIntervalDefault
var SanitizeFilename = domain.SanitizeFilename
