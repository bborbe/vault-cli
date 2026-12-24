// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package attention re-exports github.com/bborbe/vault/pkg/attention so consumers can switch one at a time.
package attention

import (
	"github.com/bborbe/vault/pkg/attention"
)

type AnsweredItem = attention.AnsweredItem
type DeliveryStatus = attention.DeliveryStatus
type ItemState = attention.ItemState
type StoredAnswer = attention.StoredAnswer
type StoredAnswerReader = attention.StoredAnswerReader

const DeliveryBound = attention.DeliveryBound
const DeliveryStatusDelivered = attention.DeliveryStatusDelivered
const DeliveryStatusFailed = attention.DeliveryStatusFailed
const DeliveryStatusHeld = attention.DeliveryStatusHeld
const DeliveryStatusNeverAttempted = attention.DeliveryStatusNeverAttempted
const DeliveryStatusPreTrailUnknown = attention.DeliveryStatusPreTrailUnknown
const DeliveryStatusRetrying = attention.DeliveryStatusRetrying
const ItemStateAnswered = attention.ItemStateAnswered
const ItemStateAwaitingEvidence = attention.ItemStateAwaitingEvidence
const ItemStateClosed = attention.ItemStateClosed
const ItemStateOpen = attention.ItemStateOpen

var NewHTTPStoredAnswerReader = attention.NewHTTPStoredAnswerReader
