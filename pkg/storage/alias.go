// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package storage re-exports github.com/bborbe/vault/pkg/storage so consumers can switch one at a time.
package storage

import (
	"github.com/bborbe/vault/pkg/storage"
)

type Config = storage.Config
type DailyNoteStorage = storage.DailyNoteStorage
type DecisionStorage = storage.DecisionStorage
type GoalStorage = storage.GoalStorage
type ObjectiveStorage = storage.ObjectiveStorage
type OpenQuestionItem = storage.OpenQuestionItem
type PageStorage = storage.PageStorage
type Storage = storage.Storage
type TaskStorage = storage.TaskStorage
type ThemeStorage = storage.ThemeStorage
type TopicStorage = storage.TopicStorage
type VisionStorage = storage.VisionStorage

const AnswerDelimiter = storage.AnswerDelimiter

var CheckboxCompleteRegex = storage.CheckboxCompleteRegex
var CheckboxRegex = storage.CheckboxRegex
var CheckboxUncompleteRegex = storage.CheckboxUncompleteRegex
var ErrNotFound = storage.ErrNotFound
var DefaultConfig = storage.DefaultConfig
var FormatOpenQuestionItem = storage.FormatOpenQuestionItem
var NewConfigFromVault = storage.NewConfigFromVault
var NewDailyNoteStorage = storage.NewDailyNoteStorage
var NewDecisionStorage = storage.NewDecisionStorage
var NewGoalStorage = storage.NewGoalStorage
var NewObjectiveStorage = storage.NewObjectiveStorage
var NewPageStorage = storage.NewPageStorage
var NewStorage = storage.NewStorage
var NewTaskStorage = storage.NewTaskStorage
var NewThemeStorage = storage.NewThemeStorage
var NewTopicStorage = storage.NewTopicStorage
var NewVisionStorage = storage.NewVisionStorage
var ParseFrontmatterMap = storage.ParseFrontmatterMap
var ParseOpenQuestions = storage.ParseOpenQuestions
var PatchFrontmatter = storage.PatchFrontmatter
var SerializeFrontmatter = storage.SerializeFrontmatter
