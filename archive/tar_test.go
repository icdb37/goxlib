package archive

import (
	"archive/tar"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestDoTar(t *testing.T) {
	wf, err := os.OpenFile("writer.tar", os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer wf.Close()
	if err = os.Chdir("./ttar"); err != nil {
		t.Fatal(err)
	}
	tw := tar.NewWriter(wf)
	defer tw.Close()
	filepath.WalkDir("./", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rf, err := os.Open(path)
		if err != nil {
			return err
		}
		defer rf.Close()
		fi, err := rf.Stat()
		if err != nil {
			return err
		}
		th, err := tar.FileInfoHeader(fi, "")
		if err != nil {
			return err
		}
		th.Name = path
		if err = tw.WriteHeader(th); err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if _, err = io.Copy(tw, rf); err != nil {
			return err
		}
		return nil
	})
}

func TestUnTar(t *testing.T) {
	// rf, err := os.OpenFile("./writer.tar", os.O_RDONLY, 0644)  // 此方式打开的文件解压tar失败了
	rf, err := os.Open("./writer.tar")
	if err != nil {
		t.Fatal(err)
	}
	defer rf.Close()
	rootPath := "writer"
	if err = os.MkdirAll(rootPath, 0755); err != nil {
		t.Fatal(err)
	}
	r := tar.NewReader(rf)
	for {
		h, err := r.Next()
		if err != nil {
			if err == io.EOF {
				break
			}
			t.Fatal(err)
		}
		switch h.Typeflag {
		case tar.TypeDir:
			if err = os.MkdirAll(filepath.Join(rootPath, h.Name), 0755); err != nil {
				t.Fatal(err)
			}
		case tar.TypeReg:
			tf, err := os.OpenFile(filepath.Join(rootPath, h.Name), os.O_CREATE|os.O_WRONLY, 0644)
			if err != nil {
				t.Fatal(err)
			}
			defer tf.Close()
			if _, err = io.Copy(tf, r); err != nil {
				t.Fatal(err)
			}
		}
	}
}
