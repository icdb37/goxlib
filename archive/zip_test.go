package archive

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"testing"
)

const (
	maskKey = "123456789"
)

type crw struct {
	pos    int
	reader io.Reader
	writer io.Writer
}

func (c *crw) Write(p []byte) (n int, err error) {
	strData := string(p)
	fmt.Println("before", strData)
	for i, size := 0, len(p); i < size; i++ {
		j := c.pos % len(maskKey)
		p[i] = p[i] ^ maskKey[j]
		c.pos++
	}
	strData = string(p)
	fmt.Println("after", strData)
	return c.writer.Write(p)
}
func (c *crw) Close() error {
	return nil
}
func (c *crw) Read(p []byte) (n int, err error) {
	n, err = c.reader.Read(p)
	if err != nil && err != io.EOF {
		return
	}
	strData := string(p[:n])
	fmt.Println("before", strData)
	for i := 0; i < n; i++ {
		j := c.pos % len(maskKey)
		p[i] = p[i] ^ maskKey[j]
		c.pos++
	}
	strData = string(p[:n])
	fmt.Println("after", strData)
	return n, err
}

func customerCompressor(w io.Writer) (io.WriteCloser, error) {
	return &crw{writer: w}, nil
}
func customerDecompressor(r io.Reader) io.ReadCloser {
	return &crw{reader: r}
}

func TestZipCustomerCompressor(t *testing.T) {
	zf, err := os.OpenFile("data/writer-c1.zip", os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer zf.Close()
	zw := zip.NewWriter(zf)
	defer zw.Close()
	zw.RegisterCompressor(16, customerCompressor)
	wf1, err := zw.CreateHeader(&zip.FileHeader{
		Name:   "1.txt",
		Method: 16,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = wf1.Write([]byte("012345678"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestZipCustomerDecompressor(t *testing.T) {
	zf, err := zip.OpenReader("data/writer-c1.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer zf.Close()
	zf.RegisterDecompressor(16, customerDecompressor)
	for _, f := range zf.File {
		f.Method = 16
		rf, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rf)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println(string(data))
		rf.Close()
	}
}
