// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package index_test

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/index"
	"github.com/bborbe/vault-cli/pkg/storage"
)

// PageIndex embeds storage.PageStorage, so this compile-time check fails if the
// index stops exposing ListArchivedPages.
var _ storage.PageStorage = (index.PageIndex)(nil)

var _ = Describe("PageIndex ListArchivedPages Archive", func() {
	It("Archive returns the archived page through the index", func() {
		ctx := context.Background()
		vaultDir := GinkgoT().TempDir()
		archiveDir := filepath.Join(vaultDir, "Tasks", "archive", "2026", "12", "15")
		Expect(os.MkdirAll(archiveDir, 0o750)).To(Succeed())
		Expect(os.WriteFile(
			filepath.Join(archiveDir, "Archived.md"),
			[]byte("---\nstatus: completed\n---\n# Archived\n"),
			0o600,
		)).To(Succeed())

		idx := index.NewPageIndex(nil, nil, nil, nil, nil)
		pages, err := idx.ListArchivedPages(ctx, vaultDir, "Tasks")
		Expect(err).NotTo(HaveOccurred())
		Expect(pages).To(HaveLen(1))
		Expect(pages[0].Name).To(Equal("Archived"))
	})
})
