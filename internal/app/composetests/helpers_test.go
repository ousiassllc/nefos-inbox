// Package composetests は ComposeService（作成・下書き）を、実 SQLite・フェイク（apptest）で検証する外部テスト。
package composetests

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ousiassllc/nefos-inbox/internal/app/apperr"
)

// requireCode は err が want コードの apperr.Error であることを検証し、その *apperr.Error を返す。
func requireCode(t *testing.T, want string, err error) *apperr.Error {
	t.Helper()
	require.Error(t, err)
	var ae *apperr.Error
	require.True(t, errors.As(err, &ae), "apperr.Error ではない: %v", err)
	require.Equal(t, want, ae.Code)
	return ae
}
