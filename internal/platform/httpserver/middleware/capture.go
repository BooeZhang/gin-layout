package middleware

import (
	"bytes"

	"github.com/gin-gonic/gin"
)

type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	total     int
	truncated bool
}

func newLimitedBuffer(limit int) *limitedBuffer {
	return &limitedBuffer{limit: limit}
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	b.total += len(p)
	if b.buf.Len() < b.limit {
		remaining := b.limit - b.buf.Len()
		if len(p) > remaining {
			_, _ = b.buf.Write(p[:remaining])
			b.truncated = true
		} else {
			_, _ = b.buf.Write(p)
		}
	} else if len(p) > 0 {
		b.truncated = true
	}
	return len(p), nil
}

func (b *limitedBuffer) WriteString(s string) (int, error) {
	return b.Write([]byte(s))
}

func (b *limitedBuffer) Bytes() []byte   { return b.buf.Bytes() }
func (b *limitedBuffer) String() string  { return b.buf.String() }
func (b *limitedBuffer) Total() int      { return b.total }
func (b *limitedBuffer) Truncated() bool { return b.truncated }

type responseRecorder struct {
	gin.ResponseWriter
	body *limitedBuffer
}

func newResponseRecorder(w gin.ResponseWriter, limit int) *responseRecorder {
	return &responseRecorder{ResponseWriter: w, body: newLimitedBuffer(limit)}
}

func (w *responseRecorder) Write(b []byte) (int, error) {
	_, _ = w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *responseRecorder) WriteString(s string) (int, error) {
	_, _ = w.body.WriteString(s)
	return w.ResponseWriter.WriteString(s)
}
