// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"syscall"

	"github.com/bborbe/errors"
)

// withFileLock runs fn while holding an exclusive advisory lock on path, so two
// read-modify-write cycles of the same file cannot interleave.
//
// A re-read immediately before the write narrows the window but does not close it:
// a writer landing between the read and the write is still lost. The lock is what
// closes it, so both the read and the write happen inside fn.
//
// The lock file lives under the user cache dir, keyed by a hash of the target path —
// never beside the target. A sibling `<file>.lock` inside the vault would be swept
// up by the vault's autocommit and pushed, so a lock must never be a vault file.
//
// The cache dir, not os.TempDir(): $TMPDIR differs between a launchd daemon, a
// headless worker and an interactive shell, and a lock under a per-process temp dir
// is a lock no other writer shares.
func withFileLock(ctx context.Context, path string, fn func() error) error {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return errors.Wrapf(ctx, err, "resolve user cache dir")
	}
	dir := filepath.Join(cacheDir, "vault-cli", "locks")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return errors.Wrapf(ctx, err, "create lock dir %s", dir)
	}
	sum := sha256.Sum256([]byte(path))
	lockPath := filepath.Join(dir, hex.EncodeToString(sum[:16])+".lock")

	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return errors.Wrapf(ctx, err, "open lock file for %s", path)
	}
	defer func() { _ = f.Close() }()

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return errors.Wrapf(ctx, err, "lock %s", path)
	}
	defer func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }()

	return fn()
}
