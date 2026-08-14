package encryptor

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/url"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
)

type YouLianghuiEncrypt struct {
	publicKey *rsa.PublicKey
}

func (y *YouLianghuiEncrypt) ThirdEncryptPrice(price int64) string {
	plainText := byteconv.StringToBytes(strconv.FormatInt(price, 10))
	cipherText, err := rsa.EncryptPKCS1v15(rand.Reader, y.publicKey, plainText)
	if err != nil {
		log.Errorf(context.Background(), "Youlianghui EncryptPrice error %s", err)
	}
	return url.QueryEscape(base64.StdEncoding.EncodeToString(cipherText))
}

func NewYouLianghuiEncrypt(cfg *ThirdKeyConfig) ThirdEncryptor {
	if cfg.PubKey == "" {
		log.Fatal(context.Background(), "new third gdt key is empty")
	}
	block, _ := pem.Decode(byteconv.StringToBytes(cfg.PubKey))
	publicKeyInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		log.Fatalf(context.Background(), "Youlianghui x509.ParsePKIXPublicKey error %s", err)
	}
	publicKey := publicKeyInterface.(*rsa.PublicKey)
	if publicKey == nil {
		log.Fatal(context.Background(), "Youlianghui rsa.PublicKey is null")
	}
	return &YouLianghuiEncrypt{
		publicKey: publicKey,
	}
}
