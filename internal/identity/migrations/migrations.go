<<<<<<< HEAD
// Package migrations holds identity's schema, one numbered SQL file per change.
=======
// package migrations holds identity's schema, one numbered SQL file per change
>>>>>>> origin/main
package migrations

import "embed"

<<<<<<< HEAD
// FS is every migration, compiled into the binary.
=======
// FS is every migration, compiled into the binary
>>>>>>> origin/main
//
//go:embed *.sql
var FS embed.FS
