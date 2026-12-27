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

func TestDownloadLeaseAndLegacyExpiry(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	s := &media.Store{DB: db}
	snap := fixture(t, db, "10")
	task, err := s.CreateTask(ctx, snap, snap.Capability.AccountIDs[0], "download-expiry", "hash", media.NewTaskID())
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `INSERT INTO media_artifacts(task_id,key,media_type,mime_type,available)
 VALUES ($1,'new','video','video/mp4',true), ($1,'old','video','video/mp4',true)`, task.ID)
	require.NoError(t, err)
	_, err = db.ExecContext(ctx, `UPDATE media_artifacts SET expire_after_download=false WHERE task_id=$1 AND key='old'`, task.ID)
	require.NoError(t, err)
	require.True(t, s.BeginArtifactDownload(ctx, task.ID, "new"))
	var first time.Time
	require.NoError(t, db.QueryRowContext(ctx, `SELECT first_accessed_at FROM media_artifacts WHERE task_id=$1 AND key='new'`, task.ID).Scan(&first))
	require.True(t, s.BeginArtifactDownload(ctx, task.ID, "new"))
	for remaining := 2; remaining >= 0; remaining-- {
		var recorded time.Time
		var active int
		var leased bool
		require.NoError(t, db.QueryRowContext(ctx, `SELECT first_accessed_at,active_downloads,coalesce(download_lease_until > now(),false)
 FROM media_artifacts WHERE task_id=$1 AND key='new'`, task.ID).Scan(&recorded, &active, &leased))
		require.Equal(t, first, recorded)
		require.Equal(t, remaining, active)
		require.Equal(t, remaining > 0, leased)
		if remaining > 0 {
			s.EndArtifactDownload(ctx, task.ID, "new")
		}
	}
	_, err = db.ExecContext(ctx, `UPDATE media_artifacts SET first_accessed_at=now()-interval '25 hours',
 delivered_at=now()-interval '26 hours' WHERE task_id=$1`, task.ID)
	require.NoError(t, err)
	assets, err := s.Artifacts(ctx, task.ID)
	require.NoError(t, err)
	require.Len(t, assets, 2)
	require.Equal(t, "new", assets[0].Key)
	require.False(t, assets[0].Available)
	require.True(t, assets[1].Available)
	require.False(t, s.BeginArtifactDownload(ctx, task.ID, "new"))
}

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
