package encryptor

import (
	"context"
	"encoding/hex"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/aes"
)

type YongZengEncrypt struct {
	key       []byte
	blockSize int
}

func (yz *YongZengEncrypt) ThirdEncryptPrice(price int64) string {
	tool := aes.NewAESECB(yz.key, yz.blockSize)
	encryptData, err := tool.Encrypt(byteconv.StringToBytes(strconv.FormatInt(price, 10)))
	if err != nil {
		log.Errorf(context.Background(), "yz encrypt price error: %s", err)
		return ""
	}
	return hex.EncodeToString(encryptData)
}

func NewYongZengEncrypt(cfg *ThirdKeyConfig) ThirdEncryptor {
	if cfg.PubKey == "" {
		log.Fatal(context.Background(), "new third yz key is empty")
	}
	return &YongZengEncrypt{
		key:       []byte(cfg.PubKey),
		blockSize: 128,
	}
}
