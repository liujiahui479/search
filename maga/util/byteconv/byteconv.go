package byteconv

import (
	"encoding/binary"
	"unsafe"
)

func StringToBytes(s string) []byte {
	return unsafe.Slice(unsafe.StringData(s), len(s))
}

func BytesToString(b []byte) string {
	return unsafe.String(unsafe.SliceData(b), len(b))
}

func IntToBytes(n int) []byte {
	bKey := make([]byte, binary.MaxVarintLen32)
	binary.LittleEndian.PutUint32(bKey[:], uint32(n))
	return bKey
}

func BytesToInt(b []byte) int {
	return int(binary.LittleEndian.Uint32(b))
}
