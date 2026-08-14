package zpredictor

import (
	"context"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"github.com/chenyanchen/breaker"
	"google.golang.org/grpc"
)

type zpredictorBreaker struct {
	breaker breaker.Breaker

	service serving.PredictServiceClient
}

func (r *zpredictorBreaker) Predict(ctx context.Context, in *feature.FeatureSet, opts ...grpc.CallOption) (*serving.PredictResponse, error) {
	var res *serving.PredictResponse
	err := r.breaker.Do(func() (innerErr error) {
		res, innerErr = r.service.Predict(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (r *zpredictorBreaker) PredictModel(ctx context.Context, in *serving.PredictRequest, opts ...grpc.CallOption) (*serving.PredictResponse, error) {
	var res *serving.PredictResponse
	err := r.breaker.Do(func() (innerErr error) {
		res, innerErr = r.service.PredictModel(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (r *zpredictorBreaker) PredictList(ctx context.Context, in *serving.PredictRequest, opts ...grpc.CallOption) (*serving.PredictResponse, error) {
	var res *serving.PredictResponse
	err := r.breaker.Do(func() (innerErr error) {
		res, innerErr = r.service.PredictList(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (r *zpredictorBreaker) GenerateUserEmbedding(ctx context.Context, in *serving.PredictRequest, opts ...grpc.CallOption) (*serving.PredictResponse, error) {
	var res *serving.PredictResponse
	err := r.breaker.Do(func() (innerErr error) {
		res, innerErr = r.service.GenerateUserEmbedding(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (r *zpredictorBreaker) UpdateItemEmbeddings(ctx context.Context, in *serving.UpdateRequest, opts ...grpc.CallOption) (*serving.UpdateResponse, error) {
	var res *serving.UpdateResponse
	err := r.breaker.Do(func() (innerErr error) {
		res, innerErr = r.service.UpdateItemEmbeddings(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (r *zpredictorBreaker) QueryItemEmbeddings(ctx context.Context, in *serving.PredictRequest, opts ...grpc.CallOption) (*serving.PredictResponse, error) {
	var res *serving.PredictResponse
	err := r.breaker.Do(func() (innerErr error) {
		res, innerErr = r.service.QueryItemEmbeddings(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (r *zpredictorBreaker) ComputeItemEmbedding(ctx context.Context, in *serving.PredictRequest, opts ...grpc.CallOption) (*serving.PredictResponse, error) {
	var res *serving.PredictResponse
	err := r.breaker.Do(func() (innerErr error) {
		res, innerErr = r.service.ComputeItemEmbedding(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func NewBreaker(service serving.PredictServiceClient) serving.PredictServiceClient {
	return &zpredictorBreaker{
		breaker: breaker.NewGoogleBreaker(),
		service: service,
	}
}
