//go:build linux

package media

import (
	"os"

	"golang.org/x/sys/unix"
)

const cacheEvictionMinBytes int64 = 1 << 20

// EvictFileCache asks Linux to drop cached pages for a completed media read.
// A failed hint is returned to the caller and must never fail the download.
func EvictFileCache(file *os.File, size int64) error {
	if file == nil || size < cacheEvictionMinBytes {
		return nil
	}
	return unix.Fadvise(int(file.Fd()), 0, size, unix.FADV_DONTNEED)
}
