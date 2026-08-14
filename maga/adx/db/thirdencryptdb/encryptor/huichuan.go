package encryptor

import "strconv"

type HuiChuanEncrypt struct{}

func (hc *HuiChuanEncrypt) ThirdEncryptPrice(price int64) string {
	return strconv.FormatInt(price, 10)
}

func NewHuiChuanEncrypt() ThirdEncryptor {
	return &HuiChuanEncrypt{}
}
