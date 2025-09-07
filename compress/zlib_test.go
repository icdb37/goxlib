package compress

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestZlib(t *testing.T) {
	var err error
	// 压缩
	buf := bytes.NewBuffer([]byte(""))
	wc := zlib.NewWriter(buf)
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
	rc, err := zlib.NewReader(buf)
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	if _, err = io.Copy(os.Stdout, rc); err != nil {
		t.Fatal(err)
	}
}
