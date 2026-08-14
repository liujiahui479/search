package encryptor

import (
	"fmt"
)

type Honor struct {
}

func (h *Honor) ThirdEncryptPrice(price int64) string {
	return fmt.Sprintf("%d", price)
}

func NewHonor() ThirdEncryptor {
	return &Honor{}
}
