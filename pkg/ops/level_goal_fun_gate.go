// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops

import (
	"gopkg.in/yaml.v3"

	"github.com/bborbe/vault-cli/pkg/domain"
)

// levelGoalFunGateIssues reports a level-shipping goal whose # Definition of Done
// lacks the DoD5 measured-fun gate line.
//
// This is the goal-level analogue of levelTaskFunGateIssues: the population is a
// marker (`level_shipping: true`) and not `category: gaming`, because the vault
// carries many gaming goals that never ship a playable level (tooling, art,
// meta-goals), so a category-keyed rule would flag work the gate does not apply
// to. The marker is opt-in and shared with the task rule — the same key names the
// measured-fun population on either page type. Terminal rows (completed, aborted)
// are out of the population because a finished level is history and reporting it
// is noise; the rule fires while the goal is still open, before it closes on the
// rating rubric plus green CI alone. The rule is a static scan, so it fires on any
// lint run rather than only at close time.
//
// The finding is not auto-fixable: the gate line names per-section fun targets a
// writer must pre-register, so an automatic insert would fabricate the evidence
// the line exists to require.
//
// The check fails open on unparseable frontmatter — other rules report the parse
// error — and on an unterminated fence, which is unmeasurable elsewhere too.
func (l *lintOperation) levelGoalFunGateIssues(
	pageType string,
	filePath string,
	frontmatterYAML string,
	content string,
) []LintIssue {
	if pageType != PageTypeGoal {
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
			IssueType: IssueTypeLevelGoalMissingFunGate,
			Description: "level_shipping goal has no # Definition of Done section, " +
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
		IssueType: IssueTypeLevelGoalMissingFunGate,
		Description: "level_shipping goal has no DoD5 measured-fun gate line in " +
			"# Definition of Done — a level must not close on green checks alone; " +
			"add the gate line before closing the page",
		Fixable: false,
		Fixed:   false,
	}}
}
