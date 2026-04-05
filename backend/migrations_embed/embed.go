package migrationsembed

import "embed"

// FS holds the embedded SQL migration files.
//
//go:embed sql/*.sql
var FS embed.FS
