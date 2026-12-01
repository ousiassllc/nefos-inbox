//go:build windows

package localai

import (
	"errors"
	"syscall"

	"golang.org/x/sys/windows"
)

// retryableRemoveError は、あとで消せるかもしれない削除の失敗か。
// ほかのプロセス（ウイルス対策ソフトなど）が一時的にファイルを開いているときの ERROR_ACCESS_DENIED と ERROR_SHARING_VIOLATION だけ。
func retryableRemoveError(err error) bool {
	var en syscall.Errno
	if !errors.As(err, &en) {
		return false
	}
	return en == windows.ERROR_ACCESS_DENIED || en == windows.ERROR_SHARING_VIOLATION
}
