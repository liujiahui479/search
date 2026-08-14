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

type JingDongEncrypt struct {
	eKey     []byte
	iKey     []byte
	ivLength int
}

func (jd *JingDongEncrypt) int64ToBytes(value int64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, uint64(value))
	return b
}

func (jd *JingDongEncrypt) ThirdEncryptPrice(price int64) string {
	ekeyHmac := hmac.New(sha1.New, jd.eKey)
	ikeyHmac := hmac.New(sha1.New, jd.iKey)
	requestID := []byte(uuid.NewV4().String())
	if len(requestID) < jd.ivLength {
		log.Errorf(context.Background(), "salt length must bigger than %d", jd.ivLength)
	}
	iv := requestID[:jd.ivLength]
	ekeyHmac.Write(iv)
	pad := ekeyHmac.Sum(nil)
	padValue := binary.BigEndian.Uint64(pad[:8])
	buf := int64(padValue) ^ price
	comb := append(jd.int64ToBytes(price), iv...)
	ikeyHmac.Write(comb)
	sig := ikeyHmac.Sum(nil)[:4]
	temp := append(iv, jd.int64ToBytes(buf)...)
	finalMsg := append(temp, sig...)
	result := base64.URLEncoding.EncodeToString(finalMsg)
	return result
}

func NewJingDongEncrypt(cfg *ThirdKeyConfig) ThirdEncryptor {
	if cfg.EKey == "" || cfg.IKey == "" {
		log.Fatal(context.Background(), "new third jing dong key is empty")
	}
	return &JingDongEncrypt{
		eKey:     byteconv.StringToBytes(cfg.EKey),
		iKey:     byteconv.StringToBytes(cfg.IKey),
		ivLength: 16,
	}
}
