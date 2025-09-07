package demo

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"testing"
)

func TestCbc(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef") // 32字节密钥 (AES-256)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	iv := make([]byte, block.BlockSize())
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		t.Fatal("生成iv失败", err)
	}
	bm := cipher.NewCBCEncrypter(block, iv)
	srcData := []byte("hello world test") // 注意加密数据长度必须是 block.BlockSize() 的整数倍
	encData := make([]byte, len(srcData))
	bm.CryptBlocks(encData, srcData)
	fmt.Println("加密前:", string(srcData))
	fmt.Println("加密后:", string(encData))

	bm = cipher.NewCBCDecrypter(block, iv)
	outData := make([]byte, len(encData))
	bm.CryptBlocks(outData, encData)
	fmt.Println("解密后:", string(outData))
}
