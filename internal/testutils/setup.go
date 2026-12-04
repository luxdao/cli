// Copyright (C) 2022-2025, Lux Industries Inc. All rights reserved.
// See the file LICENSE for licensing terms.

package testutils

import (
	"io"
	"testing"

	"lux.network/cli/pkg/application"
	"lux.network/cli/pkg/config"
	"lux.network/cli/pkg/ux"
	luxlog "lux.network/log"
	"github.com/stretchr/testify/require"
)

func SetupTest(t *testing.T) *require.Assertions {
	// use io.Discard to not print anything
	ux.NewUserLog(luxlog.NewNoOpLogger(), io.Discard)
	return require.New(t)
}

func SetupTestInTempDir(t *testing.T) *application.Lux {
	testDir := t.TempDir()

	app := application.New()
	app.Setup(testDir, luxlog.NewNoOpLogger(), &config.Config{}, nil, nil)
	ux.NewUserLog(luxlog.NewNoOpLogger(), io.Discard)
	return app
}
