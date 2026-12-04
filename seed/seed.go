// Package seed holds the demo data. The server loads it into an empty database,
// and again when the registrar's office presses Reset demo data.
package seed

import _ "embed"

// SQL fills the tables of src/internal/db/schema.sql with the starting demo data.
// All of it is made up. The passwords are set by db.Reset.
//
//go:embed seed.sql
var SQL string
