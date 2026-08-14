package encryptor

import (
	"context"
	"crypto/aes"
	"encoding/base64"
	"net/url"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
)

type BaiQingtengEncrypt struct {
	key []byte
}

func (bqt *BaiQingtengEncrypt) generateKey(key []byte) (genKey []byte) {
	genKey = make([]byte, 16)
	copy(genKey, key)
	for i := 16; i < len(key); {
		for j := 0; j < 16 && i < len(key); j, i = j+1, i+1 {
			genKey[j] ^= key[i]
		}
	}
	return genKey
}

func (bqt *BaiQingtengEncrypt) aesEncryptECB(origData []byte, key []byte) (encrypted []byte) {
	cipher, _ := aes.NewCipher(bqt.generateKey(key))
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

func (bqt *BaiQingtengEncrypt) ThirdEncryptPrice(price int64) string {
	origData := byteconv.StringToBytes(strconv.FormatInt(price, 10))
	encrypted := bqt.aesEncryptECB(origData, bqt.key)
	finalMsg := base64.URLEncoding.EncodeToString(encrypted)
	return url.QueryEscape(finalMsg)
}

func NewBaiQingtengEncrypt(cfg *ThirdKeyConfig) ThirdEncryptor {
	if cfg.PubKey == "" {
		log.Fatal(context.Background(), "new third bqt key is empty")
	}
	return &BaiQingtengEncrypt{
		key: byteconv.StringToBytes(cfg.PubKey),
	}
}
