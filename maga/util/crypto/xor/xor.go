package xor

import (
	"bytes"
	"crypto/md5"
	"errors"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
)

var pubkey = byteconv.StringToBytes("kE9J8CZ@N%Rg1PL0")

const crcLen = 8

func XorEncrypt(origData []byte) ([]byte, error) {
	elen := len(pubkey)
	result := make([]byte, len(origData))

	for i, obyte := range origData {
		ebyte := pubkey[i%elen]
		result[i] = obyte ^ ebyte
	}

	sign := md5.New()
	if _, err := sign.Write(origData); err != nil {
		return nil, err
	}
	signmd5 := sign.Sum(nil)[0:crcLen]

	result = append(result, signmd5...)

	return result, nil
}

func XorDecrypt(cipherData, pubkey []byte, crcLen int) ([]byte, error) {
	elen := len(pubkey)
	clen := len(cipherData)
	data := cipherData[:clen-crcLen]
	crc := cipherData[clen-crcLen : clen]

	for i := range data {
		ebyte := pubkey[i%elen]
		data[i] ^= ebyte
	}

	sign := md5.New()
	if _, err := sign.Write(data); err != nil {
		return nil, err
	}
	signmd5 := sign.Sum(nil)[0:crcLen]

	if bytes.Equal(crc, signmd5) {
		return data, nil
	}

	return nil, errors.New("crc error")
}
