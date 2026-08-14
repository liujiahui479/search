package encryptor

import "strconv"

type HuaWeiEncrypt struct {
}

func (t *HuaWeiEncrypt) ThirdEncryptPrice(price int64) string {
	winPrice := float64(price) / 100
	return strconv.FormatFloat(winPrice, 'f', -1, 64)
}

func NewHuaWeiEncrypt() ThirdEncryptor {
	return &HuaWeiEncrypt{}
}
