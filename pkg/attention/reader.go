// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package attention reads stored answers from the attention-controller store.
//
// The store keeps one card per question a worker asked, plus a delivery report
// per card. A card whose answer exists but was never delivered is an answer the
// worker never saw; re-surfacing it on the next resume is what lets the task
// continue instead of asking the same question again.
package attention

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/bborbe/errors"
)

// pageLimit is the history page size requested from the store. A full page
// triggers an offset walk; a short page ends it.
const pageLimit = 1000

// deliveredStatus is the only delivery-report status that marks an answer as
// consumed. Every other status — including never_attempted and the unknown
// pre-trail state — is treated as undelivered. See the attention-controller's
// pkg/delivery-attempt.go for the authoritative value set.
const deliveredStatus = "delivered"

// StoredAnswer is an answer that was stored against a task's session but never
// delivered to that session.
type StoredAnswer struct {
	// ItemID identifies the attention item the answer belongs to.
	ItemID string
	// Answer is the answer text, already formatted for display.
	Answer string
}

// StoredAnswerReader finds an unconsumed stored answer for a session.
//
// It returns (nil, nil) when the session has no undelivered answered item.
type StoredAnswerReader interface {
	FindUnconsumed(ctx context.Context, sessionID string) (*StoredAnswer, error)
}

// NewHTTPStoredAnswerReader creates a reader backed by the attention store at
// baseURL. The caller owns client and must supply one with a timeout — a
// blackholed store must never block a resume forever.
func NewHTTPStoredAnswerReader(baseURL string, client *http.Client) StoredAnswerReader {
	return &httpStoredAnswerReader{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  client,
	}
}

type httpStoredAnswerReader struct {
	baseURL string
	client  *http.Client
}

// answer is the wire shape of one answer in the attention store. Only the
// fields this reader needs are decoded.
type answer struct {
	Kind     string   `json:"kind"`
	Question string   `json:"question"`
	Value    string   `json:"value"`
	Values   []string `json:"values"`
}

// item is the wire shape of one attention history element. Only the fields this
// reader needs are decoded.
type item struct {
	ItemID     string   `json:"item_id"`
	ProducerID string   `json:"producer_id"`
	Answer     answer   `json:"answer"`
	Answers    []answer `json:"answers"`
}

// deliveryReport is the wire shape of the per-item delivery attempt endpoint.
type deliveryReport struct {
	ItemID string `json:"item_id"`
	Status string `json:"status"`
}

// FindUnconsumed walks the store's history for sessionID and returns the first
// answered, not-yet-delivered item.
func (r *httpStoredAnswerReader) FindUnconsumed(
	ctx context.Context,
	sessionID string,
) (*StoredAnswer, error) {
	offset := 0
	for {
		select {
		case <-ctx.Done():
			return nil, errors.Wrap(ctx, ctx.Err(), "context cancelled reading attention history")
		default:
		}

		page, err := r.fetchHistory(ctx, sessionID, offset)
		if err != nil {
			return nil, err
		}
		found, err := r.firstUnconsumed(ctx, page, sessionID)
		if err != nil {
			return nil, err
		}
		if found != nil {
			return found, nil
		}

		// producer_id narrows server-side before limit/offset, so a healthy store
		// answers in one short page. The walk is only a fallback.
		if len(page) < pageLimit {
			return nil, nil
		}
		offset += len(page)
	}
}

// firstUnconsumed returns the first item in page that belongs to sessionID,
// carries answer text, and has not been delivered.
func (r *httpStoredAnswerReader) firstUnconsumed(
	ctx context.Context,
	page []item,
	sessionID string,
) (*StoredAnswer, error) {
	for _, it := range page {
		select {
		case <-ctx.Done():
			return nil, errors.Wrap(ctx, ctx.Err(), "context cancelled reading attention history")
		default:
		}

		if it.ProducerID != sessionID {
			continue
		}
		text := it.answerText()
		if text == "" {
			continue
		}
		delivered, err := r.isDelivered(ctx, it.ItemID)
		if err != nil {
			return nil, err
		}
		if delivered {
			continue
		}
		return &StoredAnswer{ItemID: it.ItemID, Answer: text}, nil
	}
	return nil, nil
}

// fetchHistory GETs one page of the store's history.
func (r *httpStoredAnswerReader) fetchHistory(
	ctx context.Context,
	sessionID string,
	offset int,
) ([]item, error) {
	historyURL := r.baseURL + "/api/1.0/attention/history"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, historyURL, nil)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "create attention history request")
	}
	query := req.URL.Query()
	query.Set("producer_id", sessionID)
	query.Set("limit", strconv.Itoa(pageLimit))
	query.Set("offset", strconv.Itoa(offset))
	req.URL.RawQuery = query.Encode()

	resp, err := r.client.Do(req)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "get attention history")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.Errorf(
			ctx,
			"attention history returned status %d",
			resp.StatusCode,
		)
	}

	var page []item
	if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
		return nil, errors.Wrap(ctx, err, "decode attention history")
	}
	return page, nil
}

// isDelivered reports whether the item's delivery report says the answer
// reached the session. A 404 means the item vanished between the two reads; it
// is treated as undelivered rather than as an error.
func (r *httpStoredAnswerReader) isDelivered(ctx context.Context, itemID string) (bool, error) {
	attemptURL := r.baseURL + "/api/1.0/attention/" + url.PathEscape(itemID) + "/attempt"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, attemptURL, nil)
	if err != nil {
		return false, errors.Wrap(ctx, err, "create attention attempt request")
	}

	resp, err := r.client.Do(req)
	if err != nil {
		return false, errors.Wrap(ctx, err, "get attention delivery attempt")
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}
	if resp.StatusCode != http.StatusOK {
		return false, errors.Errorf(
			ctx,
			"attention attempt returned status %d",
			resp.StatusCode,
		)
	}

	var report deliveryReport
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		return false, errors.Wrap(ctx, err, "decode attention delivery attempt")
	}
	return report.Status == deliveredStatus, nil
}

// answerText returns the display text for an item, or "" when it carries no
// answer. A multi-question item yields one line per question.
func (it item) answerText() string {
	if len(it.Answers) > 0 {
		lines := make([]string, 0, len(it.Answers))
		for _, a := range it.Answers {
			text := a.text()
			if text == "" {
				continue
			}
			lines = append(lines, fmt.Sprintf("%s: %s", a.label(), text))
		}
		if len(lines) > 0 {
			return strings.Join(lines, "\n")
		}
	}
	return it.Answer.text()
}

// text returns the answer value, preferring the single value over a multi-pick
// list.
func (a answer) text() string {
	if a.Value != "" {
		return a.Value
	}
	if len(a.Values) > 0 {
		return strings.Join(a.Values, ", ")
	}
	return ""
}

// label names the question an answer belongs to. The question text is used when
// the store carries it; otherwise the answer kind is the best available label.
func (a answer) label() string {
	if a.Question != "" {
		return a.Question
	}
	return a.Kind
}
