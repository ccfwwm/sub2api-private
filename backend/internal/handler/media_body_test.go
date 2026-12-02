package handler

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/media"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestMediaMultipartBillingProbeAndMixedGroupReplay(t *testing.T) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("image", "input.png")
	require.NoError(t, err)
	data := bytes.Repeat([]byte{57}, 2<<20)
	_, err = file.Write(data)
	require.NoError(t, err)
	require.NoError(t, writer.WriteField("model", "fixture"))
	require.NoError(t, writer.Close())
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("POST", "/v1/images/edits", bytes.NewReader(body.Bytes()))
	ctx, cancel := context.WithCancel(c.Request.Context())
	defer cancel()
	c.Request = c.Request.WithContext(ctx)
	c.Request.Header.Set("Content-Type", writer.FormDataContentType())
	h := &MediaHandler{Engine: &media.Engine{Blobs: &media.BlobStore{Root: t.TempDir()}}}
	fields, files, err := h.mediaPayload(c, "image_edit", false)
	require.NoError(t, err)
	require.Equal(t, "fixture", fields["model"])
	require.Empty(t, files)
	_, files, err = h.mediaPayload(c, "image_edit", true)
	require.NoError(t, err)
	require.Len(t, files, 1)
	require.Equal(t, data, files[0].Data)
	replay, err := io.ReadAll(c.Request.Body)
	require.NoError(t, err)
	require.Equal(t, body.Bytes(), replay)
}
