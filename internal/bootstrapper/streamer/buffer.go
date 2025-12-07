package streamer

import "bytes"

// LimitBuffer captures output up to a max size to prevent OOM.
type LimitBuffer struct {
	buf bytes.Buffer
	max int
}

func (b *LimitBuffer) Write(p []byte) (n int, err error) {
	// TODO: Enforce max size
	return b.buf.Write(p)
}
