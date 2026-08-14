package aescbc

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
)

type Decryptor struct {
	key []byte
	iv  []byte
}

func NewDecryptor(key, iv string) *Decryptor {
	return &Decryptor{
		key: []byte(key),
		iv:  []byte(iv),
	}
}

func (d *Decryptor) Decrypt(data []byte) ([]byte, error) {

	block, err := aes.NewCipher(d.key)
	if err != nil {
		return nil, err
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("the ciphertext is empty")
	}
	if len(data)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("ciphertext length %d is not a multiple of block size %d", len(data), aes.BlockSize)
	}

	mode := cipher.NewCBCDecrypter(block, d.iv)
	plaintext := make([]byte, len(data))
	mode.CryptBlocks(plaintext, data)

	plaintext, err = d.pkcs7Unpad(plaintext)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

func (d *Decryptor) pkcs7Unpad(data []byte) ([]byte, error) {
	length := len(data)
	if length == 0 {
		return nil, fmt.Errorf("data is empty")
	}

	padLen := int(data[length-1])
	if padLen < 1 || padLen > aes.BlockSize {
		return nil, fmt.Errorf("invalid padding length:%d", padLen)
	}
	if padLen > length {
		return nil, fmt.Errorf("the padding length %d exceeds the data length %d", padLen, length)
	}

	for i := length - padLen; i < length; i++ {
		if data[i] != byte(padLen) {
			return nil, fmt.Errorf("invalid padding bytes")
		}
	}
	return data[:length-padLen], nil
}
