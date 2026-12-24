// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package storage_test

import (
	"bytes"
	"context"
	stderrors "errors"
	"log/slog"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/bborbe/vault-cli/pkg/config"
	"github.com/bborbe/vault-cli/pkg/storage"
)

var _ = Describe("pageStorage.ListArchivedPages Archive", func() {
	var (
		ctx        context.Context
		vaultPath  string
		store      storage.PageStorage
		logBuf     *bytes.Buffer
		prevLogger *slog.Logger
	)

	writePage := func(relPath, content string) {
		fullPath := filepath.Join(vaultPath, relPath)
		Expect(os.MkdirAll(filepath.Dir(fullPath), 0o750)).To(Succeed())
		Expect(os.WriteFile(fullPath, []byte(content), 0o600)).To(Succeed())
	}

	BeforeEach(func() {
		ctx = context.Background()
		vaultPath = GinkgoT().TempDir()
		logBuf = &bytes.Buffer{}
		prevLogger = slog.Default()
		slog.SetDefault(
			slog.New(slog.NewTextHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelWarn})),
		)
		store = storage.NewPageStorage(storage.NewConfigFromVault(&config.Vault{}))
	})

	AfterEach(func() {
		slog.SetDefault(prevLogger)
	})

	It("Archive returns empty list when the archive directory is missing", func() {
		pages, err := store.ListArchivedPages(ctx, vaultPath, "Tasks")
		Expect(err).NotTo(HaveOccurred())
		Expect(pages).To(BeEmpty())
	})

	It("Archive returns both archived pages with their stems as names", func() {
		writePage(
			"Tasks/archive/2026/12/15/First.md",
			"---\nstatus: completed\n---\n# First\n",
		)
		writePage(
			"Tasks/archive/2026/12/16/Second.md",
			"---\nstatus: completed\n---\n# Second\n",
		)
		pages, err := store.ListArchivedPages(ctx, vaultPath, "Tasks")
		Expect(err).NotTo(HaveOccurred())
		Expect(pages).To(HaveLen(2))
		names := make([]string, 0, len(pages))
		for _, page := range pages {
			names = append(names, page.Name)
		}
		Expect(names).To(ConsistOf("First", "Second"))
	})

	It("Archive skips an unreadable page with a warning without failing", func() {
		writePage(
			"Tasks/archive/2026/12/15/Healthy.md",
			"---\nstatus: completed\n---\n# Healthy\n",
		)
		writePage(
			"Tasks/archive/2026/12/15/Broken.md",
			"---\nstatus: completed\nstatus: completed\n---\n# Broken\n",
		)
		pages, err := store.ListArchivedPages(ctx, vaultPath, "Tasks")
		Expect(err).NotTo(HaveOccurred())
		Expect(pages).To(HaveLen(1))
		Expect(pages[0].Name).To(Equal("Healthy"))
		Expect(logBuf.String()).To(ContainSubstring("skipping unreadable page"))
	})

	It("Archive returns the context error when the context is cancelled", func() {
		writePage(
			"Tasks/archive/2026/12/15/First.md",
			"---\nstatus: completed\n---\n# First\n",
		)
		cancelledCtx, cancel := context.WithCancel(ctx)
		cancel()
		_, err := store.ListArchivedPages(cancelledCtx, vaultPath, "Tasks")
		Expect(err).To(HaveOccurred())
		Expect(stderrors.Is(err, context.Canceled)).To(BeTrue())
	})

	It("Archive listing leaves ListPages returning only live top-level pages", func() {
		writePage(
			"Tasks/Live.md",
			"---\nstatus: next\n---\n# Live\n",
		)
		writePage(
			"Tasks/archive/2026/12/15/First.md",
			"---\nstatus: completed\n---\n# First\n",
		)
		live, err := store.ListPages(ctx, vaultPath, "Tasks")
		Expect(err).NotTo(HaveOccurred())
		Expect(live).To(HaveLen(1))
		Expect(live[0].Name).To(Equal("Live"))
	})
})
