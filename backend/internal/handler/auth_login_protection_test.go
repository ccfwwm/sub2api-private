package handler

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReservedLoginJSON(t *testing.T) {
	for _, body := range []string{
		`{"email":"admin"}`, `{"EMAIL":" Admin@xx ","password":"fixture"}`,
		`{"email":"\u0061dmin-123@example.com"}`,
	} {
		reserved, err := reservedLoginJSON([]byte(body))
		require.NoError(t, err)
		require.True(t, reserved, body)
	}
	for _, body := range []string{
		`{"email":"user@admin.example"}`, `{"nested":{"email":"admin"}}`,
		`{"email":"person@example.com","password":"admin"}`,
	} {
		reserved, err := reservedLoginJSON([]byte(body))
		require.NoError(t, err)
		require.False(t, reserved, body)
	}
	for _, body := range []string{
		`{"email":"admin","Email":"user@example.net"}`, `{"email":"admin"}{}`, `{"email":1}`,
	} {
		_, err := reservedLoginJSON([]byte(body))
		require.Error(t, err, body)
	}
}
