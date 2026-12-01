//go:build windows

package localai

import (
	"io/fs"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

func TestRetryableRemoveError(t *testing.T) {
	wrap := func(en syscall.Errno) error {
		return withErrno(&fs.PathError{Op: "unlinkat", Path: `C:\x`, Err: en})
	}
	for _, tc := range []struct {
		err  error
		want bool
	}{
		{wrap(windows.ERROR_ACCESS_DENIED), true},
		{wrap(windows.ERROR_SHARING_VIOLATION), true},
		{wrap(windows.ERROR_FILE_NOT_FOUND), false},
		{wrap(windows.ERROR_DISK_FULL), false},
		{fs.ErrPermission, false},
	} {
		if got := retryableRemoveError(tc.err); got != tc.want {
			t.Errorf("retryableRemoveError(%v) = %v, want %v", tc.err, got, tc.want)
		}
	}
}
