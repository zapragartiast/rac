//go:build !unix

package racdir

import "io/fs"

// ownedByMe cannot be told without Unix ownership; the mode check still runs.
func ownedByMe(fs.FileInfo) bool { return true }
