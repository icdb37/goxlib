package compress

import (
	"bytes"
	"compress/flate"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestFlate(t *testing.T) {
	// 压缩
	buf := bytes.NewBuffer([]byte(""))
	wc, err := flate.NewWriter(buf, flate.DefaultCompression)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = wc.Write([]byte(`aaaaaaaaaa
bbbbbbbbbb
cccccccccc
eeeeeeeeee
`)); err != nil {
		t.Fatal(err)
	}
	if err = wc.Close(); err != nil {
		t.Fatal(err)
	}
	fmt.Println("dataSize", buf.Len(), "dataStr", buf.String())
	// 解压缩
	rc := flate.NewReader(buf)
	defer rc.Close()
	if _, err = io.Copy(os.Stdout, rc); err != nil {
		t.Fatal(err)
	}
}
