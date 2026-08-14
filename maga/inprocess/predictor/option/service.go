package option

import (
	"context"
	"time"

	basegrpc "git.in.zhihu.com/go/base/grpc"
	"git.in.zhihu.com/go/base/tzone"
	"google.golang.org/grpc"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/pkg/grpc/interceptors/timeout"
)

type Service struct {
	RPC `yaml:"rpc"`
}

type RPC struct {
	Service string        `yaml:"service"`
	Target  string        `yaml:"target" validate:"required"`
	Timeout time.Duration `yaml:"timeout"`
}

func NewThriftClient(opt RPC) *tzone.Client {
	opts := []tzone.Option{tzone.TargetName(opt.Target)}
	if opt.Timeout > 0 {
		opts = append(opts, tzone.Timeout(opt.Timeout))
	}
	return tzone.NewClient(opt.Service, opts...)
}

func NewGRPCClient(opt RPC) (*basegrpc.ClientConn, error) {
	ctx := context.Background()

	var opts []basegrpc.DialOption

	if opt.Timeout > 0 {

		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opt.Timeout)
		defer cancel()

		opts = append(opts, grpc.WithUnaryInterceptor(timeout.UnaryClientInterceptor(opt.Timeout)))
	}

	return basegrpc.DialContextWithConnPool(ctx, opt.Target, 20, opts...)
}
