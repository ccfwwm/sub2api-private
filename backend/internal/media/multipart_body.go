package media

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
)

// Multipart headers and scalar fields are small owned buffers. File segments
// borrow the immutable upload bytes already held by the prepared request.
type multipartBody struct {
	segments [][]byte
	reader   io.Reader
	size     int64
}

func (b *multipartBody) append(data []byte) {
	if len(data) == 0 {
		return
	}
	b.segments = append(b.segments, data)
	b.size += int64(len(data))
}

func (b *multipartBody) addFile(envelope *bytes.Buffer, file []byte) {
	b.append(envelope.Bytes())
	*envelope = bytes.Buffer{}
	b.append(file)
}

func (b *multipartBody) open() io.Reader {
	readers := make([]io.Reader, 0, len(b.segments))
	for _, data := range b.segments {
		readers = append(readers, bytes.NewReader(data))
	}
	return io.MultiReader(readers...)
}

func (b *multipartBody) Read(p []byte) (int, error) {
	if b.reader == nil {
		b.reader = b.open()
	}
	return b.reader.Read(p)
}

func (b *multipartBody) hash() string {
	sum := sha256.New()
	for _, data := range b.segments {
		_, _ = sum.Write(data)
	}
	return hex.EncodeToString(sum.Sum(nil))
}
