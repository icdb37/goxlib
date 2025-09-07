package demo

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"testing"
)

func TestEcdsa(t *testing.T) {
	// 生成密钥对
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	// 公钥
	publicKey := &privateKey.PublicKey
	// 私钥
	privateKeyBytes := privateKey.D.Bytes()
	// 公钥
	publicKeyBytes := append(publicKey.X.Bytes(), publicKey.Y.Bytes()...)

	fmt.Println("privateKey:", hex.EncodeToString(privateKeyBytes))
	fmt.Println("publicKey:", hex.EncodeToString(publicKeyBytes))

	data := []byte("hello world")
	// 签名
	r, s, err := ecdsa.Sign(rand.Reader, privateKey, data)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("r:", r)
	fmt.Println("s:", s)
	// 验证
	if !ecdsa.Verify(publicKey, data, r, s) {
		t.Fatal("verify failed")
	}
}
