package media

import (
	"bytes"
	"context"
	"fmt"
	"github.com/stretchr/testify/require"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

func BenchmarkEightArtifactDownloads(b *testing.B) {
	const chunks = 512
	block := make([]byte, 64<<10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "video/mp4")
		for range chunks {
			if _, err := w.Write(block); err != nil {
				return
			}
		}
	}))
	defer server.Close()
	store, err := NewBlobStore(b.TempDir(), strings.Repeat("s", 32))
	require.NoError(b, err)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		var wg sync.WaitGroup
		for j := range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				task := StoredTask{ID: fmt.Sprintf("mt_bench%d", j)}
				a := Artifact{Key: "video", Type: "video", Source: server.URL}
				_, _, _, err := store.Download(context.Background(), server.Client(), task, a, Account{BaseURL: server.URL}, int64(len(block)*chunks))
				if err != nil {
					b.Error(err)
				}
			}()
		}
		wg.Wait()
	}
}

func TestArtifactDownloadLimitsAndAtomicity(t *testing.T) {
	store, err := NewBlobStore(t.TempDir(), strings.Repeat("k", 32))
	require.NoError(t, err)
	data := []byte("small artifact")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "video/mp4")
		if r.URL.Path == "/short" {
			w.Header().Set("Content-Length", "100")
		}
		_, _ = io.Copy(w, bytes.NewReader(data))
	}))
	defer server.Close()
	task := StoredTask{ID: "mt_limit"}
	a := Artifact{Key: "video", Type: "video", Source: server.URL}
	account := Account{BaseURL: server.URL}
	_, path, _, err := store.Download(context.Background(), server.Client(), task, a, account, int64(len(data)))
	require.NoError(t, err)
	for _, test := range []struct {
		url   string
		limit int64
	}{{server.URL, 3}, {server.URL + "/short", 100}} {
		a.Source = test.url
		_, _, _, err = store.Download(context.Background(), server.Client(), task, a, account, test.limit)
		require.Error(t, err)
		got, e := os.ReadFile(path)
		require.NoError(t, e)
		require.Equal(t, data, got)
	}
}
