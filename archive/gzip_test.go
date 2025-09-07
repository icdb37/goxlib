package archive

import (
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"testing"
)

func TestGzip(t *testing.T) {
	buf := bytes.NewBuffer([]byte(""))
	gzw := gzip.NewWriter(buf)
	for i := 0; i < 26; i++ {
		gzw.Write(bytes.Repeat([]byte{byte('a' + i)}, 20))
		gzw.Write([]byte("\n"))
	}
	if err := gzw.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := gzw.Close(); err != nil {
		t.Fatal(err)
	}
	gzr, err := gzip.NewReader(buf)
	if err != nil {
		t.Fatal(err)
	}
	defer gzr.Close()
	if _, err := io.Copy(os.Stdout, gzr); err != nil {
		t.Fatal(err)
	}
}
