package encryptor

import (
	"context"
	"encoding/base64"
	"strconv"

	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/aes"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/cafe/config"
)

type OPPOEncrypt struct {
	aesTool *aes.AESECB
}

func (o *OPPOEncrypt) encrypt(content string) string {
	encryptedData, err := o.aesTool.Encrypt([]byte(content))
	if err != nil {
		log.Errorf(context.Background(), "oppo aes encrypt failed: %v", err)
		return ""
	}

	return base64.StdEncoding.EncodeToString(encryptedData)
}

func (o *OPPOEncrypt) ThirdEncryptPrice(price int64) string {

	encryptData := o.encrypt(strconv.FormatInt(price, 10))
	if encryptData == "" {
		log.Errorf(context.Background(), "oppo encrypt price failed for price: %d", price)
		return ""
	}

	return encryptData
}

func NewOPPOEncryptWithKey(key string) *OPPOEncrypt {

	keyBytes, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		log.Errorf(context.Background(), "oppo encrypt key base64 decode failed: %v", err)
		return nil
	}

	return &OPPOEncrypt{
		aesTool: aes.NewAESECB(keyBytes, 16),
	}
}

func NewOPPOEncrypt() *OPPOEncrypt {
	key := config.GetString("oppo_decrypt_key", "")
	if key == "" {
		log.Errorf(context.Background(), "oppo decrypt key is empty")
		return nil
	}

	keyBytes, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		log.Errorf(context.Background(), "oppo encrypt key base64 decode failed: %v", err)
		return nil
	}

	return &OPPOEncrypt{
		aesTool: aes.NewAESECB(keyBytes, 16),
	}
}
