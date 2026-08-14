package bizuser

import (
	"testing"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"
)

func TestNewBizUserReadsOneID(t *testing.T) {
	user := NewBizUser(&assigner_thrift.Request{Info: map[string]string{"one_id": "123"}}, nil)
	if user.OneID != 123 {
		t.Fatalf("OneID = %d, want 123", user.OneID)
	}
}

func TestOneID(t *testing.T) {
	tests := []struct {
		name string
		info map[string]string
		want int64
	}{
		{name: "valid", info: map[string]string{"one_id": "123"}, want: 123},
		{name: "missing", info: nil},
		{name: "invalid", info: map[string]string{"one_id": "invalid"}},
		{name: "non-positive", info: map[string]string{"one_id": "-1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := oneID(tt.info); got != tt.want {
				t.Fatalf("oneID() = %d, want %d", got, tt.want)
			}
		})
	}
}
