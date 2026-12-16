// Package data contains the versioned inputs for Verse's PostgreSQL seed.
package data

import "embed"

// Files contains the Bible, the 2027 calendar snapshot, and the database schema.
//
//go:embed eng-web-c.vpl.txt.gz liturgy-2027.json.gz postgres/schema.sql
var Files embed.FS
