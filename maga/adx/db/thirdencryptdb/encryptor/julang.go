package encryptor

import (
	"context"
	"encoding/hex"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/aes"
)

type JuLangEncrypt struct {
	key       []byte
	blockSize int
}

func (jl *JuLangEncrypt) ThirdEncryptPrice(price int64) string {
	tool := aes.NewAESECB(jl.key, jl.blockSize)
	encryptData, err := tool.Encrypt(byteconv.StringToBytes(strconv.FormatInt(price, 10)))
	if err != nil {
		log.Errorf(context.Background(), "julang encrypt price error: %s", err)
		return ""
	}
	return hex.EncodeToString(encryptData)
}

func NewJuLangEncrypt(cfg *ThirdKeyConfig) ThirdEncryptor {
	if cfg.PubKey == "" {
		log.Fatal(context.Background(), "new third jl key is empty")
	}
	return &JuLangEncrypt{
		key:       byteconv.StringToBytes(cfg.PubKey),
		blockSize: 128,
	}
}
