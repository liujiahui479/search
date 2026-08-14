package crypto

import "testing"

func TestHMACSHA2561(t *testing.T) {
	type args struct {
		secret string
		data   string
	}
	tests := []struct {
		name string
		args args
		want string
	}{
		{
			name: "",
			args: args{
				secret: "4db3fbafdbc40bcbdb51183e843ac6da",
				data:   "e5eb7e25f67266258a41fad23de4bfdf&4caae28ae7620616d75d3be1fb0d196b&0&1&beadb53d-7313-4fb5-9eaf-da1578c27fbb",
			},
			want: "ad58b23681bfbd6647213c0f6aa28b7af129dbcf8a832072d2f3c80d98a6f02f",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HMACSHA256(tt.args.secret, tt.args.data); got != tt.want {
				t.Errorf("HMACSHA256() = %v, want %v", got, tt.want)
			}
		})
	}
}
