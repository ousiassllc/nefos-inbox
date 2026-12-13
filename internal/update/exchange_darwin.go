//go:build darwin

package update

import "golang.org/x/sys/unix"

// exchangePaths は a と b を原子的に入れ替える（renamex_np の RENAME_SWAP。APFS）。
func exchangePaths(a, b string) error { return unix.RenamexNp(a, b, unix.RENAME_SWAP) }
