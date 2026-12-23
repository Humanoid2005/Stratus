// Package migrations embeds the database schema.
package migrations

import _ "embed"

// Schema creates all tables and indexes; every statement is idempotent.
//
//go:embed schema.sql
var Schema string
