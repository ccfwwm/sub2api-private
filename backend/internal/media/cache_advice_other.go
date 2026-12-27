//go:build !linux

package media

import "os"

// EvictFileCache is a no-op on platforms without Linux POSIX_FADV support.
func EvictFileCache(_ *os.File, _ int64) error { return nil }
