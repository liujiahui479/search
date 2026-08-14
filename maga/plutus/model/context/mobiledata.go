package context

type MobileData struct {
	Valid       bool
	EcpmExpFlag string
	Items       *TokenItem
	Result      *RtaResult
}

func IsEcpmCalExpEnabled(flag string) bool {
	return flag == "1" || flag == "2"
}
