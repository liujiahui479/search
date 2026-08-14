package encryptor

type ThirdEncryptor interface {
	ThirdEncryptPrice(price int64) string
}

type ThirdKeyConfig struct {
	EKey   string `json:"e_key"`
	IKey   string `json:"i_key"`
	PubKey string `json:"pub_key"`
}
