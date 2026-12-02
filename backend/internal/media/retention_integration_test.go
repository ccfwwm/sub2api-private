//go:build integration

package media_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"github.com/Wei-Shaw/sub2api/internal/media"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRetentionChangeAppliesToExistingDelivery(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	s := &media.Store{DB: db}
	original, err := s.RetentionDays(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, s.SetRetentionDays(ctx, original)) })
	snap := fixture(t, db, "10")
	task, err := s.CreateTask(ctx, snap, snap.Capability.AccountIDs[0], "expiry-rule", "hash", media.NewTaskID())
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "asset")
	data := []byte("fixture")
	require.NoError(t, os.WriteFile(path, data, 0600))
	_, err = db.ExecContext(ctx, `INSERT INTO media_artifacts(task_id,key,media_type,mime_type,size_bytes,content_hash,file_path,available,delivered_at)
 VALUES ($1,'image1','image','image/png',$2,$3,$4,true,now()-interval '8 days')`, task.ID, len(data), fmt.Sprintf("%x", sha256.Sum256(data)), path)
	require.NoError(t, err)
	for _, days := range []int{14, 7, 10} {
		require.NoError(t, s.SetRetentionDays(ctx, days))
		assets, err := s.Artifacts(ctx, task.ID)
		require.NoError(t, err)
		require.Len(t, assets, 1)
		require.NotNil(t, assets[0].ExpiresAt)
		require.WithinDuration(t, time.Now().Add(time.Duration(days-8)*24*time.Hour), *assets[0].ExpiresAt, time.Minute)
		f, _, _, err := s.ArtifactFile(ctx, task.ID, "image1")
		if days == 7 {
			require.False(t, assets[0].Available)
			require.ErrorContains(t, err, "artifact_gone")
		} else {
			require.True(t, assets[0].Available)
			require.NoError(t, err)
			require.NoError(t, f.Close())
		}
	}
}
