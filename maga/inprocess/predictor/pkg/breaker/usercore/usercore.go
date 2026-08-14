package usercore

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/grpc-user_core/user_core"
	"github.com/chenyanchen/breaker"
	"google.golang.org/grpc"
)

type userCoreBreaker struct {
	breaker breaker.Breaker
	service user_core.UserServiceClient
}

func NewBreaker(service user_core.UserServiceClient) *userCoreBreaker {
	return &userCoreBreaker{
		breaker: breaker.NewGoogleBreaker(),
		service: service,
	}
}

func (r *userCoreBreaker) BatchGetUser(ctx context.Context, in *user_core.BatchGetUserRequest, opts ...grpc.CallOption) (*user_core.BatchGetUserResponse, error) {
	var resp *user_core.BatchGetUserResponse
	err := r.breaker.Do(func() (innerErr error) {
		resp, innerErr = r.service.BatchGetUser(ctx, in, opts...)
		return innerErr
	})
	return resp, err
}

func (r *userCoreBreaker) GetUserActivity(ctx context.Context, in *user_core.GetUserActivityRequest, opts ...grpc.CallOption) (*user_core.GetUserActivityResponse, error) {
	var resp *user_core.GetUserActivityResponse
	err := r.breaker.Do(func() (innerErr error) {
		resp, innerErr = r.service.GetUserActivity(ctx, in, opts...)
		return innerErr
	})
	return resp, err
}
