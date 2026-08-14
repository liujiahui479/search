package mimarketdirectlink

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	_ "embed"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"

	crypto2 "git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"golang.org/x/crypto/pkcs12"
)

type MiMarketDirectLinkTools struct {
	privateKey *rsa.PrivateKey
	miSecret   string
}

const (
	//nolint:gosec
	MiMarketDirectSecret = "SgyHaNniroM6Y2AyPJ2h7g=="
	MiPrivatPassword     = "zhihuformi"
	OneMinuteSeconds     = 60
)

//go:embed xiaomi.p12
var xiaomiDataP12 []byte

func NewMiGenerateMarketDirectLinkTools() *MiMarketDirectLinkTools {
	privateKey, err := getPrivateKeyByPKCS12(MiPrivatPassword)
	if err != nil || privateKey == nil {
		log.Fatalf("init mi market direct privateKey error %s", err)
	}

	return &MiMarketDirectLinkTools{
		miSecret:   MiMarketDirectSecret,
		privateKey: privateKey,
	}
}

func getPrivateKeyByPKCS12(password string) (*rsa.PrivateKey, error) {
	privateKey, _, err := pkcs12.Decode(xiaomiDataP12, password)
	if err != nil {
		return nil, err
	}
	rsaPriKey, ok := privateKey.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("not an RSA private key")
	}

	return rsaPriKey, nil
}

func (g *MiMarketDirectLinkTools) generateNonce() string {
	var n int64
	_ = binary.Read(rand.Reader, binary.BigEndian, &n)
	m := time.Now().Unix() / OneMinuteSeconds
	return fmt.Sprintf("%d:%d", n, m)
}

func (g *MiMarketDirectLinkTools) deeplinkParam(pakName string) string {
	var buf bytes.Buffer
	buf.WriteString("appClientId=zhihu")
	buf.WriteString("&detailStyle=1")
	buf.WriteString("&id=")
	buf.WriteString(pakName)
	buf.WriteString("&nonce=")
	buf.WriteString(g.generateNonce())
	buf.WriteString("&senderPackageName=com.zhihu.android")
	return buf.String()
}

func (g *MiMarketDirectLinkTools) encryptWithPrivateKey(data []byte) ([]byte, error) {
	ciphertext, err := rsa.SignPKCS1v15(nil, g.privateKey, crypto.Hash(0), data)
	return ciphertext, err
}

func (g *MiMarketDirectLinkTools) GenerateMarketDirectLink(pkgName string) (string, error) {
	dpp := g.deeplinkParam(pkgName)
	originalSign := crypto2.HMACSHA256(g.miSecret, dpp)
	result, err := g.encryptWithPrivateKey([]byte(originalSign))
	if err != nil {
		return "", err
	}
	enStrBase64 := url.QueryEscape(base64.StdEncoding.EncodeToString(result))
	return fmt.Sprintf("mimarket://details?%s&sign=%s", dpp, enStrBase64), nil
}

func (g *MiMarketDirectLinkTools) IsMiBrand(brand string) bool {
	brand = strings.ToLower(brand)
	return brand == "xiaomi" || brand == "redmi"
}
