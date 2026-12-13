//go:build !darwin && !windows

package update

import "errors"

// exchangePaths は macOS 以外では使わない（SwapApp が 2 段階の入れ替えにする）。
func exchangePaths(string, string) error { return errors.ErrUnsupported }
