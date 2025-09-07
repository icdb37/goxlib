package compress

import (
	"bytes"
	"compress/lzw"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestLzw(t *testing.T) {
	var err error
	// 压缩
	buf := bytes.NewBuffer([]byte(""))
	wc := lzw.NewWriter(buf, lzw.LSB, 8)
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
	rc := lzw.NewReader(buf, lzw.LSB, 8)
	defer rc.Close()
	if _, err = io.Copy(os.Stdout, rc); err != nil {
		t.Fatal(err)
	}
}
