// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops

import (
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/bborbe/vault-cli/pkg/domain"
)

// funGateDoD5Prefix is the label the measured-fun gate checkbox must start with.
// It is a named constant so the detector and its tests cannot drift.
const funGateDoD5Prefix = "DoD5"

// funGatePhrase is the phrase the measured-fun gate checkbox must contain. Both
// the prefix and the phrase are required: the label alone could be a renamed box,
// the phrase alone could be prose.
const funGatePhrase = "Measured-fun gate"

// levelShippingMarker reports whether a frontmatter value marks a level-shipping
// task. It accepts a bare YAML boolean true and the quoted string "true" so a page
// the QUOTED_BOOLEAN fixer has not reached yet is still checked. Any other value —
// absent, false, a number — is not level shipping.
func levelShippingMarker(value any) bool {
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(strings.TrimSpace(typed), "true")
	default:
		return false
	}
}

// funGateLinePresent reports whether any checkbox line in a Definition of Done
// section is the measured-fun gate line: a checkbox whose text starts with DoD5
// and contains the measured-fun phrase.
func funGateLinePresent(lines []string) bool {
	for _, line := range lines {
		matches := closureCheckboxRegex.FindStringSubmatch(line)
		if matches == nil {
			continue
		}
		text := strings.TrimSpace(matches[2])
		if strings.HasPrefix(text, funGateDoD5Prefix) && strings.Contains(text, funGatePhrase) {
			return true
		}
	}
	return false
}

// levelTaskFunGateIssues reports a level-shipping task whose # Definition of Done
// lacks the DoD5 measured-fun gate line.
//
// The population is a marker (`level_shipping: true`) and not `category: gaming`:
// the personal vault carries 340 gaming tasks and nearly all lack the line, so a
// category-keyed rule would flag racing, sudoku and art work that never ships a
// level. Terminal rows (completed, aborted) are out of the population because a
// finished level is history and reporting it is noise. The rule is a static scan,
// so it fires on any lint run rather than only at close time.
//
// The finding is not auto-fixable: the gate line names per-section fun targets a
// writer must pre-register, so an automatic insert would fabricate the evidence
// the line exists to require.
//
// The check fails open on unparseable frontmatter — other rules report the parse
// error — and on an unterminated fence, which is unmeasurable elsewhere too.
func (l *lintOperation) levelTaskFunGateIssues(
	pageType string,
	filePath string,
	frontmatterYAML string,
	content string,
) []LintIssue {
	if pageType != PageTypeTask {
		return nil
	}

	var raw map[string]any
	if err := yaml.Unmarshal([]byte(frontmatterYAML), &raw); err != nil {
		return nil
	}
	if !levelShippingMarker(raw["level_shipping"]) {
		return nil
	}

	status, statusOK := domain.NormalizeTaskStatus(stringField(raw, "status"))
	if statusOK && (status == domain.TaskStatusCompleted || status == domain.TaskStatusAborted) {
		return nil
	}

	doc := normaliseDocument(content)
	body, ok := frontmatterBody(doc)
	if !ok {
		return nil
	}
	body, fenceOK := stripFencedBlocks(body)
	if !fenceOK {
		return nil
	}

	lines, found := findSection(body, "# Definition of Done")
	if !found {
		return []LintIssue{{
			FilePath:  filePath,
			IssueType: IssueTypeLevelTaskMissingFunGate,
			Description: "level_shipping task has no # Definition of Done section, " +
				"so it cannot carry the DoD5 measured-fun gate line",
			Fixable: false,
			Fixed:   false,
		}}
	}

	if funGateLinePresent(lines) {
		return nil
	}

	return []LintIssue{{
		FilePath:  filePath,
		IssueType: IssueTypeLevelTaskMissingFunGate,
		Description: "level_shipping task has no DoD5 measured-fun gate line in " +
			"# Definition of Done — a level must not ship on green checks alone; " +
			"add the gate line before closing the page",
		Fixable: false,
		Fixed:   false,
	}}
}
