package aescfb

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type AesCFB struct {
	key string
}

func NewAesCFB(key string) *AesCFB {
	return &AesCFB{key: key}
}

func (a *AesCFB) Decrypt(text string) string {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf(context.Background(), "decrypt aes error, key:%s, text:%s, err:%v\n", a.key, text, r)
		}
	}()
	keyBytes := []byte(a.getMD5Format(a.key))
	iv := a.getMD5FormatToBytes("")
	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		panic(err)
	}
	cfb := cipher.NewCFBDecrypter(block, iv)
	ciphertext, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		panic(err)
	}
	plaintext := make([]byte, len(ciphertext))
	cfb.XORKeyStream(plaintext, ciphertext)
	return string(plaintext)
}
func (a *AesCFB) getMD5FormatToBytes(data string) []byte {
	hash := md5.Sum([]byte(data))
	return hash[:]
}
func (a *AesCFB) getMD5Format(data string) string {
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}
