package util

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"fmt"

	uuid "github.com/satori/go.uuid"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
)

const (
	ivLength    = 16
	priceLength = 8
	crcLength   = 4
)

func xorBytes(origData []byte, pubkey []byte) []byte {
	elen := len(pubkey)
	result := make([]byte, len(origData))

	for i, obyte := range origData {
		ebyte := pubkey[i%elen]
		result[i] = obyte ^ ebyte
	}

	return result
}

func EncryptPrice(eKey []byte, iKey []byte, price int64) (finalMessage string, err error) {
	salt := byteconv.StringToBytes(uuid.NewV4().String())
	if len(salt) < ivLength {
		return finalMessage, fmt.Errorf("salt length must bigger than %d", ivLength)
	}

	iv := salt[:ivLength]

	h1 := hmac.New(sha1.New, eKey)
	h1.Write(iv)
	pad := h1.Sum(nil)[:priceLength]

	priceBytes := make([]byte, priceLength)
	binary.BigEndian.PutUint64(priceBytes, uint64(price))

	priceEnc := xorBytes(priceBytes, pad)

	h2 := hmac.New(sha1.New, iKey)
	h2.Write(priceBytes)
	h2.Write(iv)
	signature := h2.Sum(nil)[:crcLength]

	finalMessage = base64.URLEncoding.EncodeToString(append(append(iv, priceEnc...), signature...))

	return
}

func DecryptPrice(eKey []byte, iKey []byte, finalMessage string) (price int64, err error) {
	finalMessageBytes, err := base64.URLEncoding.DecodeString(finalMessage)
	if err != nil {
		return price, fmt.Errorf("base64 decode error %s, %w", finalMessage, err)
	}

	if len(finalMessageBytes) != (ivLength + priceLength + crcLength) {
		return price, fmt.Errorf("len(finalMessageBytes)%d != %d", len(finalMessageBytes), (ivLength + priceLength + crcLength))
	}

	iv := finalMessageBytes[:ivLength]
	priceEnc := finalMessageBytes[ivLength : ivLength+priceLength]
	signature := finalMessageBytes[ivLength+priceLength : ivLength+priceLength+crcLength]

	h1 := hmac.New(sha1.New, eKey)
	h1.Write(iv)
	pad := h1.Sum(nil)[:priceLength]

	priceBytes := xorBytes(priceEnc, pad)

	h2 := hmac.New(sha1.New, iKey)
	h2.Write(priceBytes)
	h2.Write(iv)
	confSignature := h2.Sum(nil)[:crcLength]

	if !bytes.Equal(confSignature, signature) {
		return price, fmt.Errorf("sinature mismatch: confSignature = %v, sinature = %v", confSignature, signature)
	}

	priceBits := binary.BigEndian.Uint64(priceBytes)
	price = int64(priceBits)
	return price, err
}
