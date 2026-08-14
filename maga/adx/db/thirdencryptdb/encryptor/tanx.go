package encryptor

import (
	"crypto/aes"
	"encoding/base64"
	"strconv"
)

type TanxEncrypt struct {
	key string
}

func NewTanxEncrypt() ThirdEncryptor {
	return &TanxEncrypt{
		key: "9cc1d05da0c0dd76",
	}
}

func (t *TanxEncrypt) generateKey(key []byte) (genKey []byte) {
	genKey = make([]byte, 16)
	copy(genKey, key)
	for i := 16; i < len(key); {
		for j := 0; j < 16 && i < len(key); j, i = j+1, i+1 {
			genKey[j] ^= key[i]
		}
	}
	return genKey
}

func (t *TanxEncrypt) aesEncryptECB(origData []byte, key []byte) (encrypted []byte) {
	cipher, _ := aes.NewCipher(t.generateKey(key))
	length := (len(origData) + aes.BlockSize) / aes.BlockSize
	plain := make([]byte, length*aes.BlockSize)
	copy(plain, origData)
	pad := byte(len(plain) - len(origData))
	for i := len(origData); i < len(plain); i++ {
		plain[i] = pad
	}
	encrypted = make([]byte, len(plain))
	for bs, be := 0, cipher.BlockSize(); bs <= len(origData); bs, be = bs+cipher.BlockSize(), be+cipher.BlockSize() {
		cipher.Encrypt(encrypted[bs:be], plain[bs:be])
	}
	return encrypted
}

func (t *TanxEncrypt) ThirdEncryptPrice(price int64) string {
	origData := []byte(strconv.FormatInt(price, 10))
	encrypted := t.aesEncryptECB(origData, []byte(t.key))
	return base64.URLEncoding.EncodeToString(encrypted)
}
