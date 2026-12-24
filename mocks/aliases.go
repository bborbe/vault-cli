// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mocks

import (
	vaultmocks "github.com/bborbe/vault/mocks"
)

// Type aliases re-exporting the counterfeiter mocks that moved to
// github.com/bborbe/vault/mocks, so consumers importing the old
// github.com/bborbe/vault-cli/mocks path keep compiling.

type BaselineWriter = vaultmocks.BaselineWriter
type Loader = vaultmocks.Loader
