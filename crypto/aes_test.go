package demo

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
	"testing"
)

// AES-GCM模式加密
func encryptAESGCM(plaintext, key, nonce, add []byte) ([]byte, error) {
	// 创建AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	// 创建GCM模式
	// gcm, err := cipher.NewGCM(block)
	cipher.NewGCM(block)
	gcm, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	// 加密， cipher.NewGCM时指定nonce
	ciphertext := gcm.Seal(nil, nil, plaintext, add)
	return ciphertext, nil
}

// AES-GCM模式解密
func decryptAESGCM(ciphertext, key, nonce, add []byte) ([]byte, error) {
	// 创建AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	// 创建GCM模式
	// gcm, err := cipher.NewGCM(block)
	gcm, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	// 解密，cipher.NewGCM时指定nonce
	plaintext := make([]byte, 0, len(ciphertext)+gcm.Overhead())
	if plaintext, err = gcm.Open(plaintext, nil, ciphertext, add); err != nil {
		return nil, err
	}
	return plaintext, nil
}

func TestAesGcm(t *testing.T) {
	// 测试数据
	plaintext := []byte("啊啊啊诶诶诶咦咦咦哦哦哦呜呜呜")
	key := []byte("0123456789abcdef0123456789abcdef") // 32字节密钥 (AES-256)
	nonce := make([]byte, 12)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		t.Fatal("生成nonce失败", err)
	}
	add := []byte("user_id:aaa,user_name:bbb,filename:xxx.json")
	// 加密
	ciphertext, err := encryptAESGCM(plaintext, key, nonce, add)
	if err != nil {
		t.Fatalf("加密失败: %v", err)
	}
	t.Logf("密文 (hex): %s", string(ciphertext))
	// add = append(add, ' ')
	// 解密
	decrypted, err := decryptAESGCM(ciphertext, key, nonce, add)
	if err != nil {
		t.Fatalf("解密失败: %v", err)
	}
	t.Logf("解密结果: %s", string(decrypted))
}
