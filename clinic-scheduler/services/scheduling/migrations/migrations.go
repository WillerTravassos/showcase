// Package migrations holds the scheduling database's schema changes, applied in order by
// golang-migrate (ADR 0006).
package migrations

import "embed"

// Files holds the migration files.
//
//go:embed *.sql
var Files embed.FS
