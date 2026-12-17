package resource

import (
	"io"

	// Register image decoders so DecodeConfig can sniff dimensions.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

type sniffReader struct {
	reader  io.Reader
	limit   int64
	read    int64
	sniffed *[]byte
}

func (r *sniffReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	if n > 0 {
		if r.read+int64(n) > r.limit {
			return 0, errTooLarge
		}
		r.read += int64(n)
		if len(*r.sniffed) < sniffLength {
			take := sniffLength - len(*r.sniffed)
			if take > n {
				take = n
			}
			*r.sniffed = append(*r.sniffed, p[:take]...)
		}
	}
	return n, err
}
