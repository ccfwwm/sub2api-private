//go:build unit

package repository

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUserDashboardKeyCountsShareOneSnapshot(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	repo := &usageLogRepository{sql: db}
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*), COUNT(*) FILTER (WHERE status = $2) FROM api_keys WHERE user_id = $1 AND deleted_at IS NULL")).
		WithArgs(int64(12), service.StatusActive).
		WillReturnRows(sqlmock.NewRows([]string{"total", "active"}).AddRow(12, 3))
	end := errors.New("reached usage query")
	mock.ExpectQuery("FROM usage_logs").WithArgs(int64(12)).WillReturnError(end)
	_, err = repo.GetUserDashboardStats(context.Background(), 12)
	require.ErrorIs(t, err, end)
	require.NoError(t, mock.ExpectationsWereMet())
}
