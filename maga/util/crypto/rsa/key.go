package rsa

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
)

func GetPubKey(in string) (*rsa.PublicKey, error) {
	key, err := base64.StdEncoding.DecodeString(in)
	if err != nil {
		return nil, err
	}

	return GetPubKeyFromPem(key)
}

func GetPubKeyFromPem(key []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(key)
	if block == nil {
		return nil, ErrPublicKey
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return pub.(*rsa.PublicKey), err
}

func GetPriKey(in string) (*rsa.PrivateKey, error) {
	key, err := base64.StdEncoding.DecodeString(in)
	if err != nil {
		return nil, err
	}

	return GetPriKeyFromPem(key)
}

func GetPriKeyFromPem(key []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(key)
	if block == nil {
		return nil, ErrPrivateKey
	}
	pri, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err == nil {
		return pri, nil
	}
	pri2, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return pri2.(*rsa.PrivateKey), nil
}
