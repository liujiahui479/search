package encryptor

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"

	"git.in.zhihu.com/go/base/telemetry/log"
	uuid "github.com/satori/go.uuid"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
)

type PangolinEncrypt struct {
	eKey     []byte
	iKey     []byte
	ivLength int
}

func Int64ToBytes(value int64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, uint64(value))
	return b
}

func (p *PangolinEncrypt) ThirdEncryptPrice(price int64) string {
	ekeyHmac := hmac.New(sha1.New, p.eKey)
	ikeyHmac := hmac.New(sha1.New, p.iKey)
	requestID := byteconv.StringToBytes(uuid.NewV4().String())
	iv := requestID[:p.ivLength]
	ekeyHmac.Write(iv)
	pad := ekeyHmac.Sum(nil)
	padValue := binary.BigEndian.Uint64(pad[:8])
	buf := int64(padValue) ^ price
	comb := append(Int64ToBytes(price), iv...)
	ikeyHmac.Write(comb)
	sig := ikeyHmac.Sum(nil)[:4]
	temp := append(iv, Int64ToBytes(buf)...)
	finalMsg := append(temp, sig...)
	result := base64.URLEncoding.EncodeToString(finalMsg)
	return result
}

func NewPangolinEncrypt(cfg *ThirdKeyConfig) ThirdEncryptor {
	if cfg.EKey == "" || cfg.IKey == "" {
		log.Fatal(context.Background(), "new third pangolin key is empty")
	}
	return &PangolinEncrypt{
		eKey:     byteconv.StringToBytes(cfg.EKey),
		iKey:     byteconv.StringToBytes(cfg.IKey),
		ivLength: 16,
	}
}
