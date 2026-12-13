// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ops

import (
	"context"
	"os"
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
// The lock file is a sibling of the target (path+".lock"), so it never collides
// with a vault file and is safe to leave behind.
func withFileLock(ctx context.Context, path string, fn func() error) error {
	f, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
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
