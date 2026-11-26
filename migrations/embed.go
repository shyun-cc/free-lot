// Package migrations embeds the schema shipped with the executable.
package migrations

import "embed"

//go:embed *.sql
var Files embed.FS
