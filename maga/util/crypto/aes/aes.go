package aes

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"fmt"
	"runtime/debug"

	"github.com/pkg/errors"
)

type AESECB struct {
	Key       []byte
	BlockSize int
}

func NewAESECB(key []byte, blockSize int) *AESECB {
	return &AESECB{Key: key, BlockSize: blockSize}
}

func (a *AESECB) padding(ciphertext []byte, blockSize int) []byte {
	padding := blockSize - len(ciphertext)%blockSize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

func (a *AESECB) unPadding(src []byte) []byte {
	length := len(src)
	unPadding := int(src[length-1])
	return src[:(length - unPadding)]
}

func (a *AESECB) Encrypt(src []byte) ([]byte, error) {
	block, err := aes.NewCipher(a.Key)
	if err != nil {
		return nil, err
	}
	e := NewECBEncryptor(block)
	src = a.padding(src, block.BlockSize())
	crypt := make([]byte, len(src))
	e.CryptBlocks(crypt, src)
	return crypt, nil
}

func (a *AESECB) Decrypt(src []byte) (origData []byte, err error) {
	defer func() {
		if re := recover(); re != nil {
			err = errors.New(fmt.Sprintf("Panic Recovered in AesTool.Decrypt:%s\n%s", re, string(debug.Stack())))
		}
	}()
	var block cipher.Block
	block, err = aes.NewCipher(a.Key)
	if err != nil {
		return
	}
	origData = make([]byte, len(src))
	blockMode := NewECBDecryptor(block)
	blockMode.CryptBlocks(origData, src)
	origData = a.unPadding(origData)
	return
}

type ecb struct {
	b         cipher.Block
	blockSize int
}

func newECB(b cipher.Block) *ecb {
	return &ecb{
		b:         b,
		blockSize: b.BlockSize(),
	}
}

type ecbEncrypter ecb

func NewECBEncryptor(b cipher.Block) cipher.BlockMode {
	return (*ecbEncrypter)(newECB(b))
}

func (x *ecbEncrypter) BlockSize() int { return x.blockSize }

func (x *ecbEncrypter) CryptBlocks(dst, src []byte) {
	if len(src)%x.blockSize != 0 {
		panic("crypto/cipher: input not full blocks")
	}
	if len(dst) < len(src) {
		panic("crypto/cipher: output smaller than input")
	}
	for len(src) > 0 {
		x.b.Encrypt(dst, src[:x.blockSize])
		src = src[x.blockSize:]
		dst = dst[x.blockSize:]
	}
}

type ecbDecrypter ecb

func NewECBDecryptor(b cipher.Block) cipher.BlockMode {
	return (*ecbDecrypter)(newECB(b))
}

func (x *ecbDecrypter) BlockSize() int { return x.blockSize }

func (x *ecbDecrypter) CryptBlocks(dst, src []byte) {
	if len(src)%x.blockSize != 0 {
		panic("crypto/cipher: input not full blocks")
	}
	if len(dst) < len(src) {
		panic("crypto/cipher: output smaller than input")
	}
	for len(src) > 0 {
		x.b.Decrypt(dst, src[:x.blockSize])
		src = src[x.blockSize:]
		dst = dst[x.blockSize:]
	}
}
