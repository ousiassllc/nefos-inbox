//go:build !windows

package localai

// retryableRemoveError は Windows 以外では常に false（削除の失敗はすぐ失敗にする）。
func retryableRemoveError(error) bool { return false }
