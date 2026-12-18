package media

import (
	"context"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

func PublicImageID(id, operation string, created time.Time) string {
	mode := "g"
	if operation == "image_edit" {
		mode = "e"
	}
	sum := sha256.Sum256([]byte(id))
	suffix := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:12])
	return "task_" + mode + "_" + created.UTC().Format("20060102") + "_" + strings.ToLower(suffix)
}

func requestedImages(cap Capability, p map[string]any) (int, error) {
	limit := cap.MaxImageOutputs
	if limit == 0 {
		limit = 1
	}
	n := 1
	if value, ok := p["n"]; ok {
		var err error
		n, err = strconv.Atoi(stringValue(value))
		if err != nil {
			n = 0
		}
	}
	if n < 1 || n > limit || n > 10 {
		return 0, fail(400, "unsupported_output_count", "Requested image count is not supported")
	}
	return n, nil
}

func (e *Engine) publishImage(ctx context.Context, path, mime string) (string, error) {
	if e.MaterialExternalizer == nil {
		return "", errors.New("image storage unavailable")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	url, _, err := e.MaterialExternalizer.Externalize(ctx, "image", "data:"+mime+";base64,"+base64.StdEncoding.EncodeToString(raw), mime)
	if err != nil || !strings.HasPrefix(url, "https://") {
		return "", errors.New("image publication failed")
	}
	return url, nil
}
