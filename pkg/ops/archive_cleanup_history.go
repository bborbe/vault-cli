// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/bborbe/errors"
)

// archiveHistoryChange is one commit that touched a task page.
type archiveHistoryChange struct {
	when   time.Time
	oldSHA string
	newSHA string
}

// archiveHistoryFinishes finds the finish instant for pages without
// completed_date using one git log walk and one batched cat-file call.
func archiveHistoryFinishes(
	ctx context.Context,
	git ArchiveGitRunner,
	cloneDir string,
	head string,
	tasksDir string,
	pages []archivePage,
) (map[string]time.Time, error) {
	pageByPath := make(map[string]archivePage, len(pages))
	for _, page := range pages {
		pageByPath[page.path] = page
	}
	tasksArg := strings.TrimSuffix(filepath.ToSlash(tasksDir), "/")
	stdout, stderr, err := git.Run(
		ctx, cloneDir, nil, nil,
		"log", "--format=commit:%ct", "--raw", "--no-renames", head, "--", tasksArg,
	)
	if err != nil {
		return nil, archiveGitError(ctx, err, stderr, "git log --raw "+head)
	}
	changes, err := archiveParseHistory(ctx, stdout, pageByPath)
	if err != nil {
		return nil, err
	}
	blobs, err := catFileBatch(ctx, git, cloneDir, archiveHistoryShas(changes))
	if err != nil {
		return nil, err
	}
	return archiveResolveHistoryFinishes(pageByPath, changes, blobs), nil
}

// archiveParseHistory parses git log --format=commit:%ct --raw output.
func archiveParseHistory(
	ctx context.Context,
	output []byte,
	pageByPath map[string]archivePage,
) (map[string][]archiveHistoryChange, error) {
	changes := make(map[string][]archiveHistoryChange)
	normalised := strings.ReplaceAll(string(output), "\r\n", "\n")
	var current time.Time
	hasCommit := false
	for _, line := range strings.Split(normalised, "\n") {
		if strings.HasPrefix(line, "commit:") {
			when, err := archiveParseCommitTime(ctx, line)
			if err != nil {
				return nil, err
			}
			current = when
			hasCommit = true
			continue
		}
		if !strings.HasPrefix(line, ":") || !hasCommit {
			continue
		}
		pathName, change, ok, err := archiveParseRawLine(ctx, line, current)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		if _, wanted := pageByPath[pathName]; !wanted {
			continue
		}
		changes[pathName] = append(changes[pathName], change)
	}
	return changes, nil
}

// archiveParseCommitTime parses one commit:<epoch> line.
func archiveParseCommitTime(ctx context.Context, line string) (time.Time, error) {
	raw := strings.TrimSpace(strings.TrimPrefix(line, "commit:"))
	seconds, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return time.Time{}, errors.Wrapf(ctx, err, "parse commit timestamp %q", raw)
	}
	return time.Unix(seconds, 0).UTC(), nil
}

// archiveParseRawLine parses one raw diff line into a change.
func archiveParseRawLine(
	ctx context.Context,
	line string,
	when time.Time,
) (string, archiveHistoryChange, bool, error) {
	tab := strings.IndexByte(line, '\t')
	if tab < 0 {
		return "", archiveHistoryChange{}, false, nil
	}
	pathName := line[tab+1:]
	fields := strings.Fields(strings.TrimPrefix(line[:tab], ":"))
	if len(fields) < 5 {
		return "", archiveHistoryChange{}, false, errors.Errorf(
			ctx, "malformed git log --raw line %q", line,
		)
	}
	return pathName, archiveHistoryChange{
		when:   when,
		oldSHA: fields[2],
		newSHA: fields[3],
	}, true, nil
}

// archiveHistoryShas collects the non-zero new and parent blob SHAs.
func archiveHistoryShas(changes map[string][]archiveHistoryChange) []string {
	shas := make([]string, 0)
	for _, list := range changes {
		for _, change := range list {
			if !archiveIsZeroSHA(change.oldSHA) {
				shas = append(shas, change.oldSHA)
			}
			if !archiveIsZeroSHA(change.newSHA) {
				shas = append(shas, change.newSHA)
			}
		}
	}
	return shas
}

// archiveIsZeroSHA reports whether sha is absent or all zeroes.
func archiveIsZeroSHA(sha string) bool {
	return sha == "" || strings.Trim(sha, "0") == ""
}

// archiveResolveHistoryFinishes picks the status-setting commit per page.
func archiveResolveHistoryFinishes(
	pageByPath map[string]archivePage,
	changes map[string][]archiveHistoryChange,
	blobs map[string][]byte,
) map[string]time.Time {
	result := make(map[string]time.Time)
	for pathName, page := range pageByPath {
		finish, ok := archiveResolveHistoryFinish(
			archiveTerminalStatus(page.fm), changes[pathName], blobs,
		)
		if ok {
			result[pathName] = finish
		}
	}
	return result
}

// archiveResolveHistoryFinish walks one page's changes newest-first.
func archiveResolveHistoryFinish(
	pageStatus string,
	list []archiveHistoryChange,
	blobs map[string][]byte,
) (time.Time, bool) {
	if pageStatus == "" || len(list) == 0 {
		return time.Time{}, false
	}
	for _, change := range list {
		newStatus := archiveBlobStatus(change.newSHA, blobs)
		if newStatus != pageStatus {
			continue
		}
		parentStatus := archiveBlobStatus(change.oldSHA, blobs)
		if parentStatus != pageStatus {
			return change.when, true
		}
	}
	return list[0].when, true
}

// archiveBlobStatus returns the status line of a blob, or "" when absent.
func archiveBlobStatus(sha string, blobs map[string][]byte) string {
	if archiveIsZeroSHA(sha) {
		return ""
	}
	content, ok := blobs[sha]
	if !ok {
		return ""
	}
	return archiveStatusFromContent(content)
}
