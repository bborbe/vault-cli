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

// A stopped row is listed only when an operator re-flag is newer than its stop,
// so the stopped cases carry a later flag_set_at to stay in the output; the
// item then reports the raw stop mark and leaves the override to the caller.
var _ = Describe("Stopped and StopDate fields in TaskListItem", func() {
	stopAt := time.Date(2026, 11, 24, 18, 5, 33, 0, time.UTC)
	flagAfter := time.Date(2026, 11, 24, 19, 36, 58, 0, time.UTC)

	list := func(fm map[string]any) ops.TaskListItem {
		pageStorage := &mocks.PageStorage{}
		pageStorage.ListPagesReturns([]*domain.Page{
			domain.NewPage(fm, domain.FileMetadata{Name: "T"}, domain.Content("")),
		}, nil)
		items, err := ops.NewListOperation(pageStorage).Execute(
			context.Background(), "/vault", "vault", "25 Tasks", nil, true, "", "",
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(items).To(HaveLen(1))
		return items[0]
	}

	marshal := func(item ops.TaskListItem) string {
		data, err := json.Marshal(item)
		Expect(err).NotTo(HaveOccurred())
		return string(data)
	}

	It("reports stopped for a bool true", func() {
		item := list(map[string]any{
			"status": "in_progress", "stopped": true,
			"stop_date": stopAt, "flag_set_at": flagAfter,
		})
		Expect(item.Stopped).To(BeTrue())
		Expect(item.StopDate).To(Equal("2026-11-24T18:05:33Z"))
		Expect(marshal(item)).To(ContainSubstring(`"stopped":true`))
		Expect(marshal(item)).To(ContainSubstring(`"stop_date":"2026-11-24T18:05:33Z"`))
	})

	It("reports stopped for the string \"true\"", func() {
		item := list(map[string]any{
			"status": "in_progress", "stopped": "true",
			"stop_date": "2026-11-24T18:05:33Z", "flag_set_at": flagAfter,
		})
		Expect(item.Stopped).To(BeTrue())
		Expect(item.StopDate).To(Equal("2026-11-24T18:05:33Z"))
	})

	It("reports stopped for other truthy shapes", func() {
		for _, v := range []any{"TRUE", " yes ", "1", 1} {
			item := list(map[string]any{
				"status": "in_progress", "stopped": v,
				"stop_date": stopAt, "flag_set_at": flagAfter,
			})
			Expect(item.Stopped).To(BeTrue(), "value %#v", v)
		}
	})

	It("omits stopped and stop_date when absent", func() {
		item := list(map[string]any{"status": "in_progress"})
		Expect(item.Stopped).To(BeFalse())
		Expect(item.StopDate).To(BeEmpty())
		Expect(marshal(item)).NotTo(ContainSubstring(`"stopped"`))
		Expect(marshal(item)).NotTo(ContainSubstring(`"stop_date"`))
	})

	It("reports not stopped for the string \"false\"", func() {
		item := list(map[string]any{"status": "in_progress", "stopped": "false"})
		Expect(item.Stopped).To(BeFalse())
		Expect(marshal(item)).NotTo(ContainSubstring(`"stopped"`))
	})

	It("leaves stop_date empty when unparseable", func() {
		item := list(map[string]any{"status": "in_progress", "stop_date": "not-a-date"})
		Expect(item.StopDate).To(BeEmpty())
	})
})
