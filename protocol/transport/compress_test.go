package transport

import (
	"bytes"
	"compress/gzip"
	"io"
	"testing"
)

func TestGzipBytesReuse(t *testing.T) {
	for _, tc := range []string{"", "report", "basic-info", "metrics"} {
		t.Run(tc, func(t *testing.T) {
			t.Parallel()
			payload := bytes.Repeat([]byte(tc), 4096)
			for i := 0; i < 8; i++ {
				compressed, err := GzipBytes(payload)
				if err != nil {
					t.Fatal(err)
				}
				reader, err := gzip.NewReader(bytes.NewReader(compressed))
				if err != nil {
					t.Fatal(err)
				}
				got, err := io.ReadAll(reader)
				if err != nil {
					t.Fatal(err)
				}
				if err := reader.Close(); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, payload) {
					t.Fatal("gzip round trip changed payload")
				}
			}
		})
	}
}
