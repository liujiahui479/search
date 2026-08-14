package grpc

import (
	"context"
	"fmt"
	"strings"
	"time"

	basegrpc "git.in.zhihu.com/go/base/grpc"
	"google.golang.org/grpc"
)

func NewGRPCClient(name string, config map[string]string) (*grpc.ClientConn, error) {

	target, ok := config["target"]
	if !ok {
		return nil, fmt.Errorf("%v target is required", name)
	}

	opts := []grpc.DialOption{}
	if timeOut, ok := config["timeout"]; ok {
		if !strings.HasSuffix(timeOut, "ms") {
			timeOut = fmt.Sprintf("%sms", timeOut)
		}
		to, err := time.ParseDuration(timeOut)
		if err != nil {
			return nil, err
		}
		opts = append(opts, grpc.WithChainUnaryInterceptor(UnaryClientInterceptor(to)))
	}

	if ip, ok := config["address"]; ok {
		split := strings.Split(ip, ":")
		if len(split) != 2 {
			return nil, fmt.Errorf("rpc:%v ip format error,it must be host:port", name)
		}
		target = ip
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	return basegrpc.DialContextWithConnPool(ctx, target, connNum, opts...)
}

const connNum = 20
