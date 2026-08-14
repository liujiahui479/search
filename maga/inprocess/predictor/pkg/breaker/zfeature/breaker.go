package zfeature

import (
	"context"

	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"github.com/chenyanchen/breaker"
	"google.golang.org/grpc"
)

type zfeatureBreaker struct {
	breaker breaker.Breaker

	service serving.FeatureServiceClient
}

func (z zfeatureBreaker) UpdateHotNews(ctx context.Context, in *serving.UpdateHotNewsRequest, opts ...grpc.CallOption) (*serving.UpdateHotNewsResponse, error) {
	var res *serving.UpdateHotNewsResponse
	err := z.breaker.Do(func() (innerErr error) {
		res, innerErr = z.service.UpdateHotNews(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (z zfeatureBreaker) GetUserLastNAggregate(ctx context.Context, in *serving.LastNRequest, opts ...grpc.CallOption) (*serving.LastNAggregateResponse, error) {
	var res *serving.LastNAggregateResponse
	err := z.breaker.Do(func() (innerErr error) {
		res, innerErr = z.service.GetUserLastNAggregate(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (z zfeatureBreaker) BatchGetFeatureInfo(ctx context.Context, in *serving.BatchGetFeatureInfoRequest, opts ...grpc.CallOption) (*serving.BatchGetFeatureInfoResponse, error) {
	var res *serving.BatchGetFeatureInfoResponse
	err := z.breaker.Do(func() (innerErr error) {
		res, innerErr = z.service.BatchGetFeatureInfo(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (z zfeatureBreaker) BatchGetHistoryFeatureInfo(ctx context.Context, in *serving.BatchGetHistoryFeatureInfoRequest, opts ...grpc.CallOption) (*serving.BatchGetFeatureInfoResponse, error) {
	var res *serving.BatchGetFeatureInfoResponse
	err := z.breaker.Do(func() (innerErr error) {
		res, innerErr = z.service.BatchGetHistoryFeatureInfo(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (z zfeatureBreaker) GetSceneABParam(ctx context.Context, in *serving.GetSceneABParamRequest, opts ...grpc.CallOption) (*serving.GetSceneABParamResponse, error) {
	var res *serving.GetSceneABParamResponse
	err := z.breaker.Do(func() (innerErr error) {
		res, innerErr = z.service.GetSceneABParam(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (z zfeatureBreaker) GetSocialContents(ctx context.Context, in *serving.GetSocialContentsRequest, opts ...grpc.CallOption) (*serving.GetSocialContentsResponse, error) {
	var res *serving.GetSocialContentsResponse
	err := z.breaker.Do(func() (innerErr error) {
		res, innerErr = z.service.GetSocialContents(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (z zfeatureBreaker) BatchGetLastPublish(ctx context.Context, in *serving.BatchGetLastPublishRequest, opts ...grpc.CallOption) (*serving.BatchGetLastPublishResponse, error) {
	var res *serving.BatchGetLastPublishResponse
	err := z.breaker.Do(func() (innerErr error) {
		res, innerErr = z.service.BatchGetLastPublish(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (z zfeatureBreaker) BatchGetLastBehaviors(ctx context.Context, in *serving.BatchGetLastBehaviorsRequest, opts ...grpc.CallOption) (*serving.BatchGetLastBehaviorsResponse, error) {
	var res *serving.BatchGetLastBehaviorsResponse
	err := z.breaker.Do(func() (innerErr error) {
		res, innerErr = z.service.BatchGetLastBehaviors(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func (z zfeatureBreaker) GetUserPolicyData(ctx context.Context, in *serving.GetUserPolicyDataRequest, opts ...grpc.CallOption) (*serving.GetUserPolicyDataResponse, error) {
	var res *serving.GetUserPolicyDataResponse
	err := z.breaker.Do(func() (innerErr error) {
		res, innerErr = z.service.GetUserPolicyData(ctx, in, opts...)
		return innerErr
	})
	return res, err
}

func NewBreaker(service serving.FeatureServiceClient) serving.FeatureServiceClient {
	return &zfeatureBreaker{
		breaker: breaker.NewGoogleBreaker(),
		service: service,
	}
}
