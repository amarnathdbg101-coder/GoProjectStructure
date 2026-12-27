// Package migrations embeds all versioned SQL migration files into the compiled binary.
package migrations

import "embed"

// FS holds all *.up.sql and *.down.sql migration files from this directory.
//
//go:embed *.sql
var FS embed.FS
