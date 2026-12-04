// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package integration_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gexec"
)

const taskSessionID = "dddddddd-dddd-4ddd-8ddd-dddddddddddd"

var _ = Describe("task work-on stored answer delivery notice", func() {
	var (
		configPath string
		cleanup    func()
	)

	taskContent := fmt.Sprintf(`---
page_type: task
phase: planning
priority: 1
status: in_progress
task_identifier: 22222222-2222-4222-8222-222222222222
claude_session_id: %s
---
body line
`, taskSessionID)

	startStore := func(attemptStatus string) *httptest.Server {
		mux := http.NewServeMux()
		mux.HandleFunc("/api/1.0/attention/history", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `[{"item_id":"item-lost","producer_id":%q,"state":"answered","answered_at":"2020-01-01T00:00:00Z","answer":{"kind":"question","value":"Use the blue option"}}]`, taskSessionID)
		})
		mux.HandleFunc("/api/1.0/attention/item-lost/attempt", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"item_id":"item-lost","status":%q}`, attemptStatus)
		})
		server := httptest.NewServer(mux)
		DeferCleanup(server.Close)
		return server
	}

	runWithStore := func(storeURL string) *gexec.Session {
		cmd := exec.Command(binPath, "--config", configPath, "--vault", "test",
			"task", "work-on", "Alpha", "--mode", "headless")
		cmd.Env = append(os.Environ(), "ATTENTION_STORE_URL="+storeURL)
		session, err := gexec.Start(cmd, GinkgoWriter, GinkgoWriter)
		Expect(err).NotTo(HaveOccurred())
		return session
	}

	BeforeEach(func() {
		_, configPath, cleanup = createTempVaultWithCurrentUser(map[string]string{
			"Alpha": taskContent,
		})
		DeferCleanup(cleanup)
	})

	It("reports a failed delivery attempt and still exits 0", func() {
		server := startStore("failed")

		session := runWithStore(server.URL)
		Eventually(session, 30*time.Second).Should(gexec.Exit(0))

		Expect(string(session.Out.Contents())).To(ContainSubstring("⚠️"))
		Expect(string(session.Out.Contents())).To(ContainSubstring("item-lost"))
	})

	It("stays silent for a retrying delivery", func() {
		server := startStore("retrying")

		session := runWithStore(server.URL)
		Eventually(session, 30*time.Second).Should(gexec.Exit(0))

		Expect(string(session.Out.Contents())).NotTo(ContainSubstring("was not delivered"))
		Expect(string(session.Out.Contents())).NotTo(ContainSubstring("item-lost"))
	})
})
