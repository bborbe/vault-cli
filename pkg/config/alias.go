// Copyright (c) 2026 Benjamin Borbe All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package config re-exports github.com/bborbe/vault/pkg/config so consumers can switch one at a time.
package config

import (
	"github.com/bborbe/vault/pkg/config"
)

type A2ADefaultClusterWriter = config.A2ADefaultClusterWriter
type BaselineWriter = config.BaselineWriter
type Config = config.Config
type Loader = config.Loader
type Notification = config.Notification
type Vault = config.Vault

var FindConfigDir = config.FindConfigDir
var NewA2ADefaultClusterWriter = config.NewA2ADefaultClusterWriter
var NewBaselineWriter = config.NewBaselineWriter
var NewLoader = config.NewLoader
var ValidateA2ADefaultCluster = config.ValidateA2ADefaultCluster
var ValidateBaselinePath = config.ValidateBaselinePath
