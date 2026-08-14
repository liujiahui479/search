package crypto

import (
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
)

func MD5(bytes []byte) string {
	md5str := md5.New()
	md5str.Write(bytes)
	return hex.EncodeToString(md5str.Sum(nil))
}

func MD5Bytes2Uint64(src []byte) uint64 {
	b := md5.Sum(src)
	h := binary.LittleEndian.Uint64(b[:8])
	l := binary.LittleEndian.Uint64(b[8:])

	return h ^ l
}

func MD5Bytes2Int64(src []byte) int64 {
	u64 := MD5Bytes2Uint64(src)
	return int64(u64 & 0x7FFFFFFFFFFFFFFF)
}
