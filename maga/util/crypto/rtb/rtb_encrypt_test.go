package util

import (
	"testing"
)

var message string
var ekey = "1234567887654321"

func TestEncrypt(t *testing.T) {

	msg, e := EncryptPrice([]byte(ekey), []byte(ekey), 123998)

	if e != nil {
		t.Error(e)
	}

	t.Logf("msg: %v", msg)

	message = msg
}

func TestDecrpty(t *testing.T) {

	p, e := DecryptPrice([]byte(ekey), []byte(ekey), message)

	if e != nil {
		t.Error(e)
	}

	t.Logf("price: %v", p)

}
