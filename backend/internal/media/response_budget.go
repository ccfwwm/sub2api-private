package media

import (
	"context"
	"io"
	"net/http"
	"os"
	"time"
)

type responseKey struct{}
type responseHold struct{ release func(int64) }

func (hold *responseHold) close() {
	if hold.release != nil {
		hold.release(0)
	}
}
func upstreamRequest(ctx context.Context, submission bool) func(*http.Response, error) {
	current := work(ctx)
	rt := current.runtime
	name := "poll"
	if submission {
		name = "request"
	}
	stage(ctx, name)
	start := time.Now()
	return func(response *http.Response, err error) {
		rt.mu.Lock()
		defer rt.mu.Unlock()
		rt.sampleLocked(name, time.Since(start))
		rt.counters[name]++
		if err != nil {
			if timeout, ok := err.(interface{ Timeout() bool }); ok && timeout.Timeout() {
				rt.counters["timeout"]++
			} else {
				rt.counters["network_error"]++
			}
		} else if response.StatusCode == 429 {
			rt.counters["429"]++
		} else if response.StatusCode >= 500 {
			rt.counters["5xx"]++
		} else if response.StatusCode >= 200 && response.StatusCode < 300 {
			rt.counters[name+"_ok"]++
		}
	}
}
func readMediaResponse(ctx context.Context, response *http.Response, binary bool) ([]byte, error) {
	const maximum = 256 << 20
	size := response.ContentLength
	if size > maximum {
		return nil, io.ErrShortBuffer
	}
	reader := io.LimitReader(response.Body, maximum+1)
	if binary || size <= 0 {
		temp, err := os.CreateTemp("", "media-response-*")
		if err != nil {
			return nil, err
		}
		defer func() { _ = temp.Close(); _ = os.Remove(temp.Name()) }()
		size, err = io.Copy(temp, reader)
		if err != nil {
			return nil, err
		}
		if size > maximum {
			return nil, io.ErrShortBuffer
		}
		if _, err = temp.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
		reader = temp
	}
	free, err := workSlots("response").reserve(ctx, "", max(1, size))
	if err != nil {
		return nil, err
	}
	if hold, ok := ctx.Value(responseKey{}).(*responseHold); ok {
		hold.release = free
	} else {
		defer free(size)
	}
	raw := make([]byte, size)
	_, err = io.ReadFull(reader, raw)
	return raw, err
}
