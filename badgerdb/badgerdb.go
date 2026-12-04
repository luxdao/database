// Copyright (C) 2020-2025, Lux Industries Inc. All rights reserved.
// See the file LICENSE for licensing terms.

// Package badgerdb provides backwards compatibility for code importing
// lux.network/database/badgerdb. The implementation has moved to
// lux.network/database/zapdb.
package badgerdb

import (
	"lux.network/database"
	"lux.network/database/zapdb"
	"lux.network/metric"
)

const Name = zapdb.Name

// New creates a new badgerdb-backed database.
// This is a compatibility wrapper around zapdb.New.
func New(file string, configBytes []byte, namespace string, metrics metric.Registerer) (database.Database, error) {
	return zapdb.New(file, configBytes, namespace, metrics)
}
