package encryptor

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/zae"
	uuid "github.com/satori/go.uuid"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
)

const (
	ivLength    = 16
	priceLength = 8
	crcLength   = 4
)

type ZhihuEncrypt struct {
	eKey     []byte
	iKey     []byte
	ivLength int
}

func (z *ZhihuEncrypt) xorBytes(origData []byte, pubkey []byte) []byte {
	elen := len(pubkey)
	result := make([]byte, len(origData))

	for i, obyte := range origData {
		ebyte := pubkey[i%elen]
		result[i] = obyte ^ ebyte
	}

	return result
}

func (z *ZhihuEncrypt) ThirdEncryptPrice(price int64) string {

	salt := byteconv.StringToBytes(uuid.NewV4().String())

	iv := salt[:ivLength]

	h1 := hmac.New(sha1.New, z.eKey)
	h1.Write(iv)
	pad := h1.Sum(nil)[:priceLength]

	priceBytes := make([]byte, priceLength)
	binary.BigEndian.PutUint64(priceBytes, uint64(price))

	priceEnc := z.xorBytes(priceBytes, pad)

	h2 := hmac.New(sha1.New, z.iKey)
	h2.Write(priceBytes)
	h2.Write(iv)
	signature := h2.Sum(nil)[:crcLength]

	return base64.URLEncoding.EncodeToString(append(append(iv, priceEnc...), signature...))
}

func NewZhihuEncrypt(cfg *ThirdKeyConfig) ThirdEncryptor {
	if (cfg.EKey == "" || cfg.IKey == "") && zae.IsProdEnv() {
		log.Errorf(context.Background(), "new third zhihu key is empty")
	}
	return &ZhihuEncrypt{
		eKey: byteconv.StringToBytes(cfg.EKey),
		iKey: byteconv.StringToBytes(cfg.IKey),
	}
}
