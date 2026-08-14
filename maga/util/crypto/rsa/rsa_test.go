package rsa

import (
	"testing"
)

var pubKey = []byte(`-----BEGIN PUBLIC KEY-----
MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQC/NEIIB5N6YOAso72s1dkHmyFG
zueRHTDJwge0NxMJTB1ga8o75dq0z9PqubJ11wDe3nksWho40uFPErcyJARES7AM
QCnEXH2Kw6SDeN+ejvWtlPLnIZRisEwCfmesfi0YPOciDF7oZdJgT/cdnEcG4zN5
iIBobNYs49R27OvK6QIDAQAB
-----END PUBLIC KEY-----`)

var priKey = []byte(`-----BEGIN PRIVATE KEY-----
MIICdgIBADANBgkqhkiG9w0BAQEFAASCAmAwggJcAgEAAoGBAL80QggHk3pg4Cyj
vazV2QebIUbO55EdMMnCB7Q3EwlMHWBryjvl2rTP0+q5snXXAN7eeSxaGjjS4U8S
tzIkBERLsAxAKcRcfYrDpIN4356O9a2U8uchlGKwTAJ+Z6x+LRg85yIMXuhl0mBP
9x2cRwbjM3mIgGhs1izj1Hbs68rpAgMBAAECgYEAvKs4LOws3ikRi3rXAuDREuxE
XbZ0UYDYT32iVHWz1wzAQBCcsZYRxTD+DzPFoPnS5hfowZb3IPMVWA1Dr7pSacmH
2mosTpgQnRKTBdzceEkckmhJ22YTJ5fnp0bHjlFwZSpjvVnvpr8NGOzby1mMal++
vmb5gxSmYxSLi0bdAMECQQD7VKiAvf50RknS7hx0yULIugyu5T2+HgNfgL/3tvou
ED5UnmslsNNwgvRFGsICDdGfQDg5zpvXTLFKWKvL0yE1AkEAwsGiehX2L4nf8KIJ
hzim52MvgLXHumaYJnBnSORUSEuh66tJYaoSruTSoLvNAWM71hGR8mTt5E8Z61rD
UDANZQJAU7pzXFhvUbss0ulib4GxDv/0Q7u5IwIKq6FP0q2RkRD2Quh315meBwiJ
ahAs+9QwtnYFhTSQdFxnX9ZEfWW71QJAI6wb+oizQxnZ7tV/MUlrKM6+ELE7GCVa
kQ/dmzhXR7ayvdvt4Pmp2mcHPXGopyxp9Vfah69882iZssY5KCLlEQJAASnfTy1q
nK00vz6JYlD3eQDhEeXUOlEETMalifJF6DMW8m5NzJz6TytH9bTtx5jo3VAHj1RC
IMDyqffu5NBwMg==
-----END PRIVATE KEY-----`)

func TestGetPubKeyFromPem(t *testing.T) {
	_, err := GetPubKeyFromPem(pubKey)
	if err != nil {
		t.Errorf("TestGetPubKeyFromPem err: %s", err)
	}
}

func TestGetPriKeyFromPem(t *testing.T) {
	_, err := GetPriKeyFromPem(priKey)
	if err != nil {
		t.Errorf("TestGetPriKeyFromPem err: %s", err)
	}
}

func TestRSA1(t *testing.T) {
	pri, _ := GetPriKeyFromPem(priKey)
	data, err := RSAEncryptByPrivateKey(pri, []byte(`123`))
	if err != nil {
		t.Errorf("TestRSA1 RSAEncryptByPrivateKey err: %s", err)
	}

	pub, _ := GetPubKeyFromPem(pubKey)
	res, err := RSADecryptByPublicKey(pub, data)
	if err != nil {
		t.Errorf("TestRSA1 RSADecryptByPublicKey err: %s", err)
	}
	t.Log(string(res))
}

func TestRSA2(t *testing.T) {
	pub, _ := GetPubKeyFromPem(pubKey)
	data, err := RSAEncryptByPublicKey(pub, []byte(`123`))
	if err != nil {
		t.Errorf("TestRSA2 RSAEncryptByPublicKey err: %s", err)
	}

	pri, _ := GetPriKeyFromPem(priKey)
	res, err := RSADecryptByPrivateKey(pri, data)
	if err != nil {
		t.Errorf("TestRSA2 RSADecryptByPrivateKey err: %s", err)
	}

	t.Log(string(res))
}
