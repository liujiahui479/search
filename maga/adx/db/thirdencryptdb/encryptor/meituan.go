package encryptor

import (
	"context"
	"encoding/base64"
	"net/url"
	"strconv"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto/aes"
)

type MeiTuanEncrypt struct {
	blockSize int
	key       []byte
}

func (mt *MeiTuanEncrypt) ThirdEncryptPrice(price int64) string {
	tool := aes.NewAESECB(mt.key, mt.blockSize)
	encryptData, err := tool.Encrypt(byteconv.StringToBytes(strconv.FormatInt(price, 10)))
	if err != nil {
		log.Errorf(context.Background(), "meituan encrypt price error: %s", err)
		return ""
	}
	return url.QueryEscape(base64.StdEncoding.EncodeToString(encryptData))
}

func NewMeiTuanEncrypt(cfg *ThirdKeyConfig) ThirdEncryptor {
	if cfg.PubKey == "" {
		log.Fatal(context.Background(), "new third mt key is empty")
	}
	return &MeiTuanEncrypt{
		key:       byteconv.StringToBytes(cfg.PubKey),
		blockSize: 256,
	}
}
