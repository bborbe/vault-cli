// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops

import (
	"bytes"
	"context"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/bborbe/errors"

	"github.com/bborbe/vault-cli/pkg/domain"
	"github.com/bborbe/vault-cli/pkg/storage"
)

// archiveTreeEntry is one blob entry from git ls-tree.
type archiveTreeEntry struct {
	Mode string
	Type string
	SHA  string
}

// archivePage is one task page parsed from the fetched snapshot.
type archivePage struct {
	path   string
	name   string
	entry  archiveTreeEntry
	fm     domain.FrontmatterMap
	parsed bool
}

// archiveSnapshot is the read-only view of the fetched head tree.
type archiveSnapshot struct {
	tree         map[string]archiveTreeEntry
	tasksPrefix  string
	goalsPrefix  string
	taskPages    map[string]archivePage
	goalTerminal map[string]bool
	goalByBase   map[string]string
}

// archiveCandidate is one page selected for archiving.
type archiveCandidate struct {
	Name              string
	LivePath          string
	ArchivePath       string
	Mode              string
	BlobSHA           string
	Finish            time.Time
	FinishFromHistory bool
}

// archiveMove returns the public move description for this candidate.
func (c archiveCandidate) archiveMove() ArchiveMove {
	finish := c.Finish.UTC()
	return ArchiveMove{
		Name:       c.Name,
		From:       c.Name + ".md",
		To:         "archive/" + finish.Format("2006/01/02") + "/" + c.Name + ".md",
		FinishDate: finish.Format("2006-01-02"),
	}
}

// loadArchiveSnapshot reads the tree once with ls-tree and reads every needed
// blob with one batched cat-file --batch call. No working tree is checked out.
func loadArchiveSnapshot(
	ctx context.Context,
	git ArchiveGitRunner,
	cloneDir string,
	head string,
	tasksDir string,
	goalsDir string,
	onlyLive map[string]struct{},
) (*archiveSnapshot, error) {
	tree, err := readArchiveTree(ctx, git, cloneDir, head)
	if err != nil {
		return nil, err
	}
	snapshot := &archiveSnapshot{
		tree:         tree,
		tasksPrefix:  archiveDirPrefix(tasksDir),
		goalsPrefix:  archiveDirPrefix(goalsDir),
		taskPages:    make(map[string]archivePage),
		goalTerminal: make(map[string]bool),
		goalByBase:   make(map[string]string),
	}
	livePaths, goalPaths := snapshot.collectPaths(onlyLive)
	blobs, err := catFileBatch(ctx, git, cloneDir, snapshot.collectShas(livePaths, goalPaths))
	if err != nil {
		return nil, err
	}
	snapshot.parseTaskPages(ctx, livePaths, blobs)
	snapshot.parseGoalPages(ctx, goalPaths, blobs)
	return snapshot, nil
}

// readArchiveTree reads the full tree of head in one git ls-tree call.
func readArchiveTree(
	ctx context.Context,
	git ArchiveGitRunner,
	cloneDir string,
	head string,
) (map[string]archiveTreeEntry, error) {
	stdout, stderr, err := git.Run(ctx, cloneDir, nil, nil, "ls-tree", "-r", "-z", head)
	if err != nil {
		return nil, archiveGitError(ctx, err, stderr, "git ls-tree -r -z "+head)
	}
	tree := make(map[string]archiveTreeEntry)
	for _, record := range bytes.Split(stdout, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		tab := bytes.IndexByte(record, '\t')
		if tab < 0 {
			return nil, errors.Errorf(ctx, "git ls-tree: malformed entry %q", string(record))
		}
		fields := strings.Fields(string(record[:tab]))
		if len(fields) < 3 {
			return nil, errors.Errorf(ctx, "git ls-tree: malformed metadata %q", string(record[:tab]))
		}
		pathName := string(record[tab+1:])
		tree[pathName] = archiveTreeEntry{Mode: fields[0], Type: fields[1], SHA: fields[2]}
	}
	return tree, nil
}

// collectPaths returns the live task paths and the goal paths to read.
func (s *archiveSnapshot) collectPaths(
	onlyLive map[string]struct{},
) ([]string, []string) {
	var livePaths, goalPaths []string
	for pathName, entry := range s.tree {
		if entry.Type != "blob" {
			continue
		}
		if strings.HasPrefix(pathName, s.goalsPrefix) && strings.HasSuffix(pathName, ".md") {
			goalPaths = append(goalPaths, pathName)
			base := path.Base(pathName)
			if existing, ok := s.goalByBase[base]; !ok || pathName < existing {
				s.goalByBase[base] = pathName
			}
		}
		if _, ok := archiveIsLiveTaskPath(pathName, s.tasksPrefix); !ok {
			continue
		}
		if onlyLive != nil {
			if _, ok := onlyLive[pathName]; !ok {
				continue
			}
		}
		livePaths = append(livePaths, pathName)
	}
	sort.Strings(livePaths)
	sort.Strings(goalPaths)
	return livePaths, goalPaths
}

// collectShas returns the blob SHAs for the given tree paths.
func (s *archiveSnapshot) collectShas(livePaths, goalPaths []string) []string {
	shas := make([]string, 0, len(livePaths)+len(goalPaths))
	for _, pathName := range livePaths {
		shas = append(shas, s.tree[pathName].SHA)
	}
	for _, pathName := range goalPaths {
		shas = append(shas, s.tree[pathName].SHA)
	}
	return shas
}

// parseTaskPages parses the frontmatter of every live task page.
func (s *archiveSnapshot) parseTaskPages(
	ctx context.Context,
	livePaths []string,
	blobs map[string][]byte,
) {
	for _, pathName := range livePaths {
		entry := s.tree[pathName]
		base := path.Base(pathName)
		page := archivePage{
			path:  pathName,
			name:  strings.TrimSuffix(base, ".md"),
			entry: entry,
		}
		if content, ok := blobs[entry.SHA]; ok {
			data, err := storage.ParseFrontmatterMap(ctx, content)
			if err == nil {
				page.fm = domain.NewFrontmatterMap(data)
				page.parsed = true
			}
		}
		s.taskPages[pathName] = page
	}
}

// parseGoalPages records whether each goal page's status is terminal.
func (s *archiveSnapshot) parseGoalPages(
	ctx context.Context,
	goalPaths []string,
	blobs map[string][]byte,
) {
	for _, pathName := range goalPaths {
		entry := s.tree[pathName]
		content, ok := blobs[entry.SHA]
		if !ok {
			s.goalTerminal[pathName] = false
			continue
		}
		data, err := storage.ParseFrontmatterMap(ctx, content)
		if err != nil {
			s.goalTerminal[pathName] = false
			continue
		}
		s.goalTerminal[pathName] = archiveTerminalStatus(domain.NewFrontmatterMap(data)) != ""
	}
}

// catFileBatch reads the given blob SHAs in one git cat-file --batch process.
func catFileBatch(
	ctx context.Context,
	git ArchiveGitRunner,
	cloneDir string,
	shas []string,
) (map[string][]byte, error) {
	result := make(map[string][]byte)
	ordered := archiveUniqueNonEmpty(shas)
	if len(ordered) == 0 {
		return result, nil
	}
	stdin := []byte(strings.Join(ordered, "\n") + "\n")
	stdout, stderr, err := git.Run(ctx, cloneDir, nil, stdin, "cat-file", "--batch")
	if err != nil {
		return nil, archiveGitError(ctx, err, stderr, "git cat-file --batch")
	}
	pos := 0
	for _, requested := range ordered {
		content, next, err := archiveParseBatchEntry(ctx, stdout, pos, requested)
		if err != nil {
			return nil, err
		}
		pos = next
		if content != nil {
			result[requested] = content
		}
	}
	return result, nil
}

// archiveUniqueNonEmpty deduplicates SHAs while preserving order.
func archiveUniqueNonEmpty(shas []string) []string {
	ordered := make([]string, 0, len(shas))
	seen := make(map[string]struct{}, len(shas))
	for _, sha := range shas {
		if sha == "" {
			continue
		}
		if _, ok := seen[sha]; ok {
			continue
		}
		seen[sha] = struct{}{}
		ordered = append(ordered, sha)
	}
	return ordered
}

// archiveParseBatchEntry parses one cat-file --batch entry at pos.
func archiveParseBatchEntry(
	ctx context.Context,
	stdout []byte,
	pos int,
	requested string,
) ([]byte, int, error) {
	if pos >= len(stdout) {
		return nil, pos, errors.Errorf(ctx, "git cat-file --batch: missing output for %s", requested)
	}
	nl := bytes.IndexByte(stdout[pos:], '\n')
	if nl < 0 {
		return nil, pos, errors.Errorf(ctx, "git cat-file --batch: malformed header for %s", requested)
	}
	header := string(stdout[pos : pos+nl])
	pos += nl + 1
	fields := strings.Fields(header)
	if len(fields) >= 2 && fields[1] == "missing" {
		return nil, pos, nil
	}
	if len(fields) < 3 {
		return nil, pos, errors.Errorf(ctx, "git cat-file --batch: malformed header %q", header)
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil || size < 0 {
		return nil, pos, errors.Errorf(ctx, "git cat-file --batch: invalid size in %q", header)
	}
	if pos+size > len(stdout) {
		return nil, pos, errors.Errorf(ctx, "git cat-file --batch: truncated blob for %s", requested)
	}
	content := make([]byte, size)
	copy(content, stdout[pos:pos+size])
	pos += size
	if pos < len(stdout) && stdout[pos] == '\n' {
		pos++
	}
	return content, pos, nil
}

// evaluateArchiveSnapshot applies every eligibility rule to the snapshot pages.
func evaluateArchiveSnapshot(
	ctx context.Context,
	git ArchiveGitRunner,
	cloneDir string,
	head string,
	options ArchiveCleanupOptions,
	now time.Time,
	snapshot *archiveSnapshot,
	prev map[string]archiveCandidate,
) ([]archiveCandidate, error) {
	paths := make([]string, 0, len(snapshot.taskPages))
	for pathName := range snapshot.taskPages {
		paths = append(paths, pathName)
	}
	sort.Strings(paths)
	resolved := make([]archiveCandidate, 0)
	pending := make([]archivePage, 0)
	for _, pathName := range paths {
		page := snapshot.taskPages[pathName]
		if !archivePageBasicEligible(page, snapshot, now) {
			continue
		}
		candidate, pendingPage, err := archiveClassifyPage(ctx, options, now, page, prev)
		if err != nil {
			return nil, err
		}
		if candidate != nil {
			resolved = append(resolved, *candidate)
		}
		if pendingPage != nil {
			pending = append(pending, *pendingPage)
		}
	}
	return archiveResolvePendingPages(
		ctx, git, cloneDir, head, options, now, resolved, pending,
	)
}

// archiveClassifyPage resolves one page's finish instant or defers to history.
func archiveClassifyPage(
	ctx context.Context,
	options ArchiveCleanupOptions,
	now time.Time,
	page archivePage,
	prev map[string]archiveCandidate,
) (*archiveCandidate, *archivePage, error) {
	if finish := archiveFinishFromFrontmatter(page.fm); finish != nil {
		candidate, err := archiveCandidateIfOldEnough(ctx, options, page, *finish, now, false)
		return candidate, nil, err
	}
	if previous, ok := prev[page.path]; ok &&
		previous.FinishFromHistory &&
		previous.BlobSHA == page.entry.SHA {
		candidate, err := archiveCandidateIfOldEnough(
			ctx, options, page, previous.Finish, now, true,
		)
		return candidate, nil, err
	}
	return nil, &page, nil
}

// archiveResolvePendingPages runs the one-pass history fallback for pending pages.
func archiveResolvePendingPages(
	ctx context.Context,
	git ArchiveGitRunner,
	cloneDir string,
	head string,
	options ArchiveCleanupOptions,
	now time.Time,
	resolved []archiveCandidate,
	pending []archivePage,
) ([]archiveCandidate, error) {
	if len(pending) == 0 {
		return resolved, nil
	}
	finishes, err := archiveHistoryFinishes(ctx, git, cloneDir, head, options.TasksDir, pending)
	if err != nil {
		return nil, err
	}
	for _, page := range pending {
		finish, ok := finishes[page.path]
		if !ok {
			continue
		}
		candidate, err := archiveCandidateIfOldEnough(ctx, options, page, finish, now, true)
		if err != nil {
			return nil, err
		}
		if candidate != nil {
			resolved = append(resolved, *candidate)
		}
	}
	return resolved, nil
}

// archiveCandidateIfOldEnough builds a candidate when finish is old enough.
func archiveCandidateIfOldEnough(
	ctx context.Context,
	options ArchiveCleanupOptions,
	page archivePage,
	finish time.Time,
	now time.Time,
	fromHistory bool,
) (*archiveCandidate, error) {
	if !archiveOldEnough(finish, now, options.AfterDays) {
		return nil, nil
	}
	candidate, err := newArchiveCandidate(ctx, options.TasksDir, page, finish, fromHistory)
	if err != nil {
		return nil, err
	}
	return &candidate, nil
}

// newArchiveCandidate validates the live and archive paths and builds a candidate.
func newArchiveCandidate(
	ctx context.Context,
	tasksDir string,
	page archivePage,
	finish time.Time,
	fromHistory bool,
) (archiveCandidate, error) {
	finishUTC := finish.UTC()
	move := ArchiveMove{
		Name:       page.name,
		From:       page.name + ".md",
		To:         "archive/" + finishUTC.Format("2006/01/02") + "/" + page.name + ".md",
		FinishDate: finishUTC.Format("2006-01-02"),
	}
	livePath, archivePath, err := validateArchiveMovePaths(ctx, tasksDir, move)
	if err != nil {
		return archiveCandidate{}, err
	}
	return archiveCandidate{
		Name:              page.name,
		LivePath:          livePath,
		ArchivePath:       archivePath,
		Mode:              page.entry.Mode,
		BlobSHA:           page.entry.SHA,
		Finish:            finishUTC,
		FinishFromHistory: fromHistory,
	}, nil
}

// archiveOldEnough reports whether finish is strictly older than afterDays.
func archiveOldEnough(finish, now time.Time, afterDays int) bool {
	return now.Sub(finish) > time.Duration(afterDays)*24*time.Hour
}

// archivePageBasicEligible applies the non-date eligibility rules to one page.
func archivePageBasicEligible(page archivePage, snapshot *archiveSnapshot, now time.Time) bool {
	if !page.parsed {
		return false
	}
	if archiveTerminalStatus(page.fm) == "" {
		return false
	}
	if page.fm.GetString("recurring") != "" {
		return false
	}
	if archiveHasLiveLock(page.fm, now) {
		return false
	}
	return snapshot.goalsFinished(page.fm)
}

// archiveTerminalStatus returns the canonical terminal status, or "".
func archiveTerminalStatus(fm domain.FrontmatterMap) string {
	raw := strings.TrimSpace(fm.GetString("status"))
	status, ok := domain.NormalizeTaskStatus(strings.ToLower(raw))
	if !ok {
		return ""
	}
	if status != domain.TaskStatusCompleted && status != domain.TaskStatusAborted {
		return ""
	}
	return string(status)
}

// archiveHasLiveLock reports whether lock_id names a live lock.
func archiveHasLiveLock(fm domain.FrontmatterMap, now time.Time) bool {
	if fm.GetString("lock_id") == "" {
		return false
	}
	validUntil := fm.GetTime("lock_valid_until")
	if validUntil == nil {
		return true
	}
	return !validUntil.Add(2 * time.Minute).Before(now)
}

// archiveFinishFromFrontmatter reads completed_date, treating a date-only
// value as midnight UTC of that written calendar date.
func archiveFinishFromFrontmatter(fm domain.FrontmatterMap) *time.Time {
	raw := fm.Get("completed_date")
	if raw == nil {
		return nil
	}
	if rawString, ok := raw.(string); ok {
		trimmed := strings.TrimSpace(rawString)
		if dateOnly, err := time.ParseInLocation("2006-01-02", trimmed, time.UTC); err == nil {
			return &dateOnly
		}
	}
	parsed := fm.GetTime("completed_date")
	if parsed == nil {
		return nil
	}
	utc := parsed.UTC()
	return &utc
}

// goalsFinished reports whether every declared goal resolves to a terminal goal.
func (s *archiveSnapshot) goalsFinished(fm domain.FrontmatterMap) bool {
	for _, link := range fm.GetStringSlice("goals") {
		name := archiveNormalizeGoalName(link)
		if name == "" {
			return false
		}
		goalPath, ok := s.resolveGoal(name)
		if !ok || !s.goalTerminal[goalPath] {
			return false
		}
	}
	return true
}

// resolveGoal resolves a goal name to a tree path under goalsDir.
func (s *archiveSnapshot) resolveGoal(name string) (string, bool) {
	base := name + ".md"
	direct := s.goalsPrefix + base
	if _, ok := s.tree[direct]; ok {
		return direct, true
	}
	if pathName, ok := s.goalByBase[base]; ok {
		return pathName, true
	}
	return "", false
}

// archiveNormalizeGoalName strips wikilink brackets, aliases, paths and .md.
func archiveNormalizeGoalName(raw string) string {
	value := archiveStripQuotes(raw)
	if strings.HasPrefix(value, "[[") && strings.HasSuffix(value, "]]") {
		value = value[2 : len(value)-2]
	}
	if idx := strings.Index(value, "|"); idx >= 0 {
		value = value[:idx]
	}
	if idx := strings.Index(value, "#"); idx >= 0 {
		value = value[:idx]
	}
	if idx := strings.LastIndex(value, "/"); idx >= 0 {
		value = value[idx+1:]
	}
	value = archiveStripQuotes(value)
	value = strings.TrimSuffix(value, ".md")
	return archiveStripQuotes(value)
}

// archiveStripQuotes trims whitespace and one layer of matching quotes.
func archiveStripQuotes(value string) string {
	value = strings.TrimSpace(value)
	for len(value) >= 2 && value[0] == value[len(value)-1] &&
		(value[0] == '\'' || value[0] == '"') {
		value = strings.TrimSpace(value[1 : len(value)-1])
	}
	return value
}

// archiveDirPrefix returns the slash-separated repository prefix for a dir.
func archiveDirPrefix(dir string) string {
	return strings.TrimSuffix(filepath.ToSlash(dir), "/") + "/"
}

// archiveIsLiveTaskPath reports whether path is a top-level task page.
func archiveIsLiveTaskPath(pathName, tasksPrefix string) (string, bool) {
	if !strings.HasPrefix(pathName, tasksPrefix) {
		return "", false
	}
	rest := pathName[len(tasksPrefix):]
	if rest == "" || strings.Contains(rest, "/") {
		return "", false
	}
	if !strings.HasSuffix(rest, ".md") || len(rest) <= len(".md") {
		return "", false
	}
	return rest, true
}

// validateArchiveMovePaths validates the move paths and returns repo paths.
func validateArchiveMovePaths(
	ctx context.Context,
	tasksDir string,
	move ArchiveMove,
) (string, string, error) {
	dir := strings.TrimSuffix(filepath.ToSlash(tasksDir), "/")
	if err := archiveValidateTasksDir(ctx, dir); err != nil {
		return "", "", err
	}
	if err := archiveValidateLiveRelPath(ctx, move.From); err != nil {
		return "", "", err
	}
	if err := archiveValidateToRelPath(ctx, move.From, move.To); err != nil {
		return "", "", err
	}
	prefix := dir + "/"
	livePath := prefix + move.From
	archivePath := prefix + move.To
	if path.Clean(livePath) != livePath || path.Clean(archivePath) != archivePath {
		return "", "", errors.Errorf(
			ctx, "archive move path escapes tasks_dir: %s -> %s", livePath, archivePath,
		)
	}
	if !strings.HasPrefix(livePath, prefix) || !strings.HasPrefix(archivePath, prefix) {
		return "", "", errors.Errorf(
			ctx, "archive move path escapes tasks_dir: %s -> %s", livePath, archivePath,
		)
	}
	return livePath, archivePath, nil
}

// archiveValidateTasksDir rejects an empty, absolute or escaping tasks_dir.
func archiveValidateTasksDir(ctx context.Context, dir string) error {
	if dir == "" {
		return errors.Errorf(ctx, "tasks_dir must not be empty")
	}
	if strings.HasPrefix(dir, "/") {
		return errors.Errorf(ctx, "tasks_dir must be relative: %s", dir)
	}
	for _, segment := range strings.Split(dir, "/") {
		if segment == ".." {
			return errors.Errorf(ctx, "tasks_dir must not escape the repository: %s", dir)
		}
	}
	return nil
}

// archiveValidateLiveRelPath validates the live path relative to tasks_dir.
func archiveValidateLiveRelPath(ctx context.Context, from string) error {
	if from == "" || from == "." || from == ".." {
		return errors.Errorf(ctx, "invalid archive source path %q", from)
	}
	if strings.ContainsAny(from, "/\\") {
		return errors.Errorf(ctx, "archive source path must be one segment: %q", from)
	}
	if !strings.HasSuffix(from, ".md") || len(from) <= len(".md") {
		return errors.Errorf(ctx, "archive source path must end with .md: %q", from)
	}
	return nil
}

// archiveValidateToRelPath validates archive/YYYY/MM/DD/<name>.md shape.
func archiveValidateToRelPath(ctx context.Context, from, to string) error {
	if !strings.HasPrefix(to, "archive/") {
		return errors.Errorf(ctx, "archive destination must start with archive/: %q", to)
	}
	segments := strings.Split(to, "/")
	if len(segments) != 5 {
		return errors.Errorf(ctx, "archive destination must be archive/YYYY/MM/DD/<name>.md: %q", to)
	}
	if segments[4] != from {
		return errors.Errorf(ctx, "archive destination must keep the filename: %q -> %q", from, to)
	}
	if len(segments[1]) != 4 || len(segments[2]) != 2 || len(segments[3]) != 2 {
		return errors.Errorf(ctx, "archive destination date must be YYYY/MM/DD: %q", to)
	}
	datePart := strings.Join(segments[1:4], "/")
	parsed, err := time.Parse("2006/01/02", datePart)
	if err != nil || parsed.Format("2006/01/02") != datePart {
		return errors.Errorf(ctx, "archive destination date is invalid: %q", to)
	}
	return nil
}

// archiveStatusFromContent parses only the status line of a page blob.
func archiveStatusFromContent(content []byte) string {
	normalised := strings.ReplaceAll(string(content), "\r\n", "\n")
	started := false
	for _, line := range strings.Split(normalised, "\n") {
		rawLine := strings.TrimPrefix(line, "\ufeff")
		trimmed := strings.TrimSpace(rawLine)
		if !started {
			if trimmed == "---" {
				started = true
				continue
			}
			return ""
		}
		if trimmed == "---" || trimmed == "..." {
			break
		}
		if strings.HasPrefix(rawLine, "status:") {
			return archiveStatusValue(rawLine)
		}
	}
	return ""
}

// archiveStatusValue parses the value of a status: line.
func archiveStatusValue(line string) string {
	value := strings.TrimSpace(strings.TrimPrefix(line, "status:"))
	if idx := strings.Index(value, " #"); idx >= 0 {
		value = strings.TrimSpace(value[:idx])
	}
	value = archiveStripQuotes(value)
	status, ok := domain.NormalizeTaskStatus(strings.ToLower(value))
	if !ok {
		return ""
	}
	return string(status)
}
