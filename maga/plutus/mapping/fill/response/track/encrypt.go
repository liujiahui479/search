package track

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
)

//nolint:gochecknoglobals
var TrackEncrytKeys = []string{
	"at", "si", "az", "aid", "pi", "ci", "ct", "co", "bp", "lu",
	"ui", "ts", "aw", "sku", "cl", "ch", "au", "pai", "zsi", "tso",
	"cp", "ocs", "ocg", "mcr", "uuid", "aic", "tzi", "tu", "pn", "re",
	"rcr", "bf", "om", "im", "bdid", "pkg", "oneid", "tt", "uiv4", "mft",
	"dm", "rs", "cht", "mctr", "mcvr", "rctr", "rcvr", "oaid", "imei", "idfa",
	"caid", "caid2", "rtm", "rc", "bt", "cbr", "dcp", "cri",
}

const Sugar2CRCLEN int = 8

//nolint:gochecknoglobals
var Sugar2Cipher = []byte("kE9J8CZ@N%Rg1PL0")

func setEncrytData(ctx context.Context, logmap map[string]string) {
	var sb strings.Builder
	sb.Grow(2048)
	first := true
	for _, key := range TrackEncrytKeys {
		value := logmap[key]
		if value != "" {
			if !first {
				sb.WriteByte('&')
			}
			sb.WriteString(key)
			sb.WriteByte('=')
			sb.WriteString(value)
			first = false
			logmap[key] = ""
		}
	}
	edstr := sb.String()
	var enced string
	if res, err := xorEncrypt([]byte(edstr), Sugar2Cipher); err == nil {
		enced = base64.URLEncoding.EncodeToString(res)
	} else {
		log.Errorf(ctx, "track encrypt %s fail:%v", edstr, err)
	}

	logmap["ed"] = enced
}

func xorEncrypt(origData []byte, pubkey []byte) ([]byte, error) {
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
	signmd5 := sign.Sum(nil)[0:Sugar2CRCLEN]

	result = append(result, signmd5...)

	return result, nil
}
