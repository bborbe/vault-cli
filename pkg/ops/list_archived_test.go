// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops_test

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/mocks"
	"github.com/bborbe/vault-cli/pkg/domain"
	"github.com/bborbe/vault-cli/pkg/ops"
)

var _ = Describe("ListOperation Archive", func() {
	var (
		ctx         context.Context
		pageStorage *mocks.PageStorage
		livePage    *domain.Page
		archived    *domain.Page
	)

	BeforeEach(func() {
		ctx = context.Background()
		pageStorage = &mocks.PageStorage{}
		livePage = domain.NewPage(
			map[string]any{"status": "next"},
			domain.FileMetadata{Name: "Live", FilePath: "/vault/Tasks/Live.md"},
			domain.Content(""),
		)
		archived = domain.NewPage(
			map[string]any{"status": "completed"},
			domain.FileMetadata{
				Name:     "Name",
				FilePath: "/vault/Tasks/archive/2026/12/15/Name.md",
			},
			domain.Content(""),
		)
		pageStorage.ListPagesReturns([]*domain.Page{livePage}, nil)
		pageStorage.ListArchivedPagesReturns([]*domain.Page{archived}, nil)
	})

	It("lists only live pages when archived is false", func() {
		items, err := ops.NewListOperation(pageStorage).Execute(
			ctx, "/vault", "vault", "Tasks", nil, false, "", "", false,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(items).To(HaveLen(1))
		Expect(items[0].Name).To(Equal("Live"))
		Expect(items[0].ArchivePath).To(BeEmpty())
		Expect(pageStorage.ListPagesCallCount()).To(Equal(1))
		Expect(pageStorage.ListArchivedPagesCallCount()).To(Equal(0))
	})

	It("lists archived pages and their archive path when archived is true", func() {
		items, err := ops.NewListOperation(pageStorage).Execute(
			ctx, "/vault", "vault", "Tasks", nil, false, "", "", true,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(items).To(HaveLen(1))
		Expect(items[0].Name).To(Equal("Name"))
		Expect(items[0].Status).To(Equal("completed"))
		Expect(items[0].ArchivePath).To(Equal("Tasks/archive/2026/12/15/Name.md"))
		Expect(pageStorage.ListPagesCallCount()).To(Equal(0))
		Expect(pageStorage.ListArchivedPagesCallCount()).To(Equal(1))
	})

	It("still applies explicit status filters to archived pages", func() {
		items, err := ops.NewListOperation(pageStorage).Execute(
			ctx, "/vault", "vault", "Tasks", []string{"next"}, false, "", "", true,
		)
		Expect(err).NotTo(HaveOccurred())
		Expect(items).To(BeEmpty())
	})
})
