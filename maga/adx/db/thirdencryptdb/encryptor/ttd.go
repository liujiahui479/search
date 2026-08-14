package encryptor

import (
	"strconv"
)

type TTDEncrypt struct {
}

func (t *TTDEncrypt) ThirdEncryptPrice(price int64) string {
	winPrice := float64(price) / 100
	return strconv.FormatFloat(winPrice, 'f', -1, 64)
}

func NewTTDEncrypt() ThirdEncryptor {
	return &TTDEncrypt{}
}
