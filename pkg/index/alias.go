// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package index re-exports github.com/bborbe/vault/pkg/index so consumers can switch one at a time.
package index

import (
	"github.com/bborbe/vault/pkg/index"
)

type DirectoryLister = index.DirectoryLister
type Entry = index.Entry
type FileEntry = index.FileEntry
type FileFingerprint = index.FileFingerprint
type Key = index.Key
type Metrics = index.Metrics
type PageIndex = index.PageIndex
type PageReader = index.PageReader
type Store = index.Store
type StoredEntry = index.StoredEntry
type WriterIdentity = index.WriterIdentity

const ReadReasonBuild = index.ReadReasonBuild
const ReadReasonEvent = index.ReadReasonEvent
const ReadReasonReload = index.ReadReasonReload
const ReadReasonRescan = index.ReadReasonRescan
const ReadReasonWrite = index.ReadReasonWrite
const RescanInterval = index.RescanInterval
const StoreFormatVersion = index.StoreFormatVersion
const UnboundedFirstPublication = index.UnboundedFirstPublication
const UnboundedFolderMarkExplicit = index.UnboundedFolderMarkExplicit
const UnboundedFolderMarkWidenedFile = index.UnboundedFolderMarkWidenedFile
const UnboundedFolderMarkWidenedKey = index.UnboundedFolderMarkWidenedKey
const UnboundedFolderMarkWidenedName = index.UnboundedFolderMarkWidenedName
const UnboundedFolderMarkWidenedNameInvalid = index.UnboundedFolderMarkWidenedNameInvalid
const UnboundedForcedReload = index.UnboundedForcedReload
const UnboundedRevisionAhead = index.UnboundedRevisionAhead
const UnboundedUnknownKey = index.UnboundedUnknownKey
const UnboundedWindowNotRetained = index.UnboundedWindowNotRetained

var ReadReasons = index.ReadReasons
var UnboundedReasons = index.UnboundedReasons
var CurrentWriterIdentity = index.CurrentWriterIdentity
var DefaultStorePath = index.DefaultStorePath
var NewBoltStore = index.NewBoltStore
var NewDirectoryLister = index.NewDirectoryLister
var NewKey = index.NewKey
var NewNoopMetrics = index.NewNoopMetrics
var NewPageIndex = index.NewPageIndex
var NewPageIndexWithStore = index.NewPageIndexWithStore
var NewPageReader = index.NewPageReader
var SetWarnf = index.SetWarnf
