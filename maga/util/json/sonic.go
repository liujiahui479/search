//go:build !vanilla

package json

import (
	"bytes"

	"github.com/bytedance/sonic"
)

var (
	json          = sonic.ConfigStd
	Marshal       = json.Marshal
	Unmarshal     = json.Unmarshal
	MarshalIndent = json.MarshalIndent
	NewDecoder    = json.NewDecoder
	NewEncoder    = json.NewEncoder
)

func StructureToJSONString(structure interface{}) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(structure); err != nil {
		return err.Error()
	}
	return buffer.String()
}
