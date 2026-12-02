package handler

import (
	"bytes"
	"context"
	"io"
	"os"

	"github.com/Wei-Shaw/sub2api/internal/media"
	"github.com/Wei-Shaw/sub2api/internal/pkg/httputil"
	"github.com/gin-gonic/gin"
)

const mediaBodyLimit = 256 << 20

type mediaReplayBody struct {
	*io.SectionReader
	source io.ReaderAt
	size   int64
}

func (*mediaReplayBody) Close() error { return nil }

func (h *MediaHandler) mediaBodyReader(c *gin.Context) (io.Reader, error) {
	req := c.Request
	tooLarge := &media.Error{Status: 413, Code: "body_too_large", Message: "Request exceeds media limit"}
	if req.ContentLength > mediaBodyLimit {
		return nil, tooLarge
	}
	if cached, ok := req.Body.(*mediaReplayBody); ok {
		return io.NewSectionReader(cached.source, 0, cached.size), nil
	}
	if cached, ok := req.Body.(*httputil.PrereadBody); ok {
		if len(cached.Bytes()) > mediaBodyLimit {
			return nil, tooLarge
		}
		return bytes.NewReader(cached.Bytes()), nil
	}
	const memoryLimit = 1 << 20
	prefix, err := io.ReadAll(io.LimitReader(req.Body, memoryLimit+1))
	if err != nil {
		return nil, err
	}
	if len(prefix) <= memoryLimit {
		source := bytes.NewReader(prefix)
		req.Body = &mediaReplayBody{SectionReader: io.NewSectionReader(source, 0, int64(len(prefix))), source: source, size: int64(len(prefix))}
		return bytes.NewReader(prefix), nil
	}
	root := ""
	if h.Engine != nil && h.Engine.Blobs != nil {
		root = h.Engine.Blobs.Root
	}
	file, err := os.CreateTemp(root, ".incoming-")
	if err != nil {
		req.Body = io.NopCloser(io.MultiReader(bytes.NewReader(prefix), req.Body))
		return nil, err
	}
	// Unix keeps an unlinked file readable through its descriptor. Windows
	// releases the named file when the HTTP request finishes.
	name := file.Name()
	unlinked := os.Remove(name) == nil
	cleanup := func() {
		_ = file.Close()
		if !unlinked {
			_ = os.Remove(name)
		}
	}
	if _, err = file.Write(prefix); err != nil {
		cleanup()
		return nil, err
	}
	tail, err := io.Copy(file, io.LimitReader(req.Body, int64(mediaBodyLimit+1-len(prefix))))
	if err != nil {
		cleanup()
		return nil, err
	}
	size := int64(len(prefix)) + tail
	context.AfterFunc(req.Context(), cleanup)
	if size > mediaBodyLimit {
		req.Body = io.NopCloser(io.MultiReader(io.NewSectionReader(file, 0, size), req.Body))
		return nil, tooLarge
	}
	req.Body = &mediaReplayBody{SectionReader: io.NewSectionReader(file, 0, size), source: file, size: size}
	return io.NewSectionReader(file, 0, size), nil
}
