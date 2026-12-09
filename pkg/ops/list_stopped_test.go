// Copyright (c) 2025 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops_test

import (
	"context"
	"encoding/json"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/mocks"
	"github.com/bborbe/vault-cli/pkg/domain"
	"github.com/bborbe/vault-cli/pkg/ops"
)

// The list drops a row whose page says it is not running, so `Stopped` on a listed
// item is false by construction — the stand-down is expressed by the row's absence,
// not by a field on a present one. `StopDate` stays a display-only passthrough of
// the legacy `stop_date` until the vault-ui chip that renders it moves to `running`
// ([[vault-ui Stop Keeps the Flag and a Deferred Row Comes Back at Its Defer Date]]).
var _ = Describe("Stopped and StopDate fields in TaskListItem", func() {
	stopAt := time.Date(2026, 11, 24, 18, 5, 33, 0, time.UTC)
	flagBefore := time.Date(2026, 11, 24, 17, 10, 0, 0, time.UTC)
	flagAfter := time.Date(2026, 11, 24, 19, 36, 58, 0, time.UTC)

	list := func(fm map[string]any) []ops.TaskListItem {
		pageStorage := &mocks.PageStorage{}
		pageStorage.ListPagesReturns([]*domain.Page{
			domain.NewPage(fm, domain.FileMetadata{Name: "T"}, domain.Content("")),
		}, nil)
		items, err := ops.NewListOperation(pageStorage).Execute(
			context.Background(), "/vault", "vault", "25 Tasks", nil, true, "", "",
		)
		Expect(err).NotTo(HaveOccurred())
		return items
	}

	marshal := func(item ops.TaskListItem) string {
		data, err := json.Marshal(item)
		Expect(err).NotTo(HaveOccurred())
		return string(data)
	}

	It("omits a row whose running is false", func() {
		for _, v := range []any{false, "false", "FALSE", " no ", "0", 0} {
			items := list(map[string]any{"status": "in_progress", "running": v})
			Expect(items).To(BeEmpty(), "value %#v", v)
		}
	})

	// ⚠️ CUTOVER-DELETABLE: a WORKER's bare stop writes `stopped: true` + `stop_date`
	// on the task page and no state file. The legacy pair keeps its flag-recency
	// ordering, so a re-flagged row still lists and carries the mark.
	It("reports stopped for a legacy bool true that a later flag re-lists", func() {
		items := list(map[string]any{
			"status": "in_progress", "stopped": true,
			"stop_date": stopAt, "flag_set_at": flagAfter,
		})
		Expect(items).To(HaveLen(1))
		Expect(items[0].Stopped).To(BeTrue())
		Expect(items[0].StopDate).To(Equal("2026-11-24T18:05:33Z"))
		Expect(marshal(items[0])).To(ContainSubstring(`"stopped":true`))
	})

	It("reports stopped for the legacy string \"true\"", func() {
		items := list(map[string]any{
			"status": "in_progress", "stopped": "true",
			"stop_date": stopAt, "flag_set_at": flagAfter,
		})
		Expect(items).To(HaveLen(1))
		Expect(items[0].Stopped).To(BeTrue())
	})

	It("omits a legacy stopped row the flag does not outrank", func() {
		items := list(map[string]any{
			"status": "in_progress", "stopped": "true",
			"stop_date": stopAt, "flag_set_at": flagBefore,
		})
		Expect(items).To(BeEmpty())
	})

	It("lists a row whose running is true, with Stopped false", func() {
		items := list(map[string]any{"status": "in_progress", "running": true})
		Expect(items).To(HaveLen(1))
		Expect(items[0].Stopped).To(BeFalse())
		Expect(marshal(items[0])).NotTo(ContainSubstring(`"stopped"`))
	})

	It("lists a row with no running field at all", func() {
		// Absent is NOT a stand-down: the cutover writes the field, so a pre-cutover
		// page must keep listing exactly as before.
		items := list(map[string]any{"status": "in_progress"})
		Expect(items).To(HaveLen(1))
		Expect(items[0].Stopped).To(BeFalse())
	})

	It("still renders the legacy stop_date for the UI chip", func() {
		items := list(map[string]any{
			"status": "in_progress", "running": true, "stop_date": stopAt,
		})
		Expect(items).To(HaveLen(1))
		Expect(items[0].StopDate).To(Equal("2026-11-24T18:05:33Z"))
		Expect(marshal(items[0])).To(ContainSubstring(`"stop_date":"2026-11-24T18:05:33Z"`))
	})

	It("leaves stop_date empty when unparseable", func() {
		items := list(map[string]any{
			"status": "in_progress", "running": true, "stop_date": "not-a-date",
		})
		Expect(items).To(HaveLen(1))
		Expect(items[0].StopDate).To(BeEmpty())
	})
})
