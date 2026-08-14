package tagfeature

import (
	"context"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"github.com/chenyanchen/breaker"
	"google.golang.org/grpc"
)

type tagFeatureBreaker struct {
	breaker breaker.Breaker
	service tag_core.TagServiceClient
}

func (t tagFeatureBreaker) BatchGetTag(ctx context.Context, in *tag_core.BatchGetTagRequest, opts ...grpc.CallOption) (*tag_core.ObjectProfiles, error) {
	var resp *tag_core.ObjectProfiles
	err := t.breaker.Do(func() (innerErr error) {
		resp, innerErr = t.service.BatchGetTag(ctx, in, opts...)
		return innerErr
	})
	return resp, err
}

func (t tagFeatureBreaker) BatchGetCPTagFormatAI(ctx context.Context, in *tag_core.BatchGetTagRequest, opts ...grpc.CallOption) (*tag_core.ObjectProfilesAIFormat, error) {
	var resp *tag_core.ObjectProfilesAIFormat
	err := t.breaker.Do(func() (innerErr error) {
		resp, innerErr = t.service.BatchGetCPTagFormatAI(ctx, in, opts...)
		return innerErr
	})
	return resp, err
}

func (t tagFeatureBreaker) HitAB(ctx context.Context, in *tag_core.GetABRequest, opts ...grpc.CallOption) (*tag_core.ABResponse, error) {
	var resp *tag_core.ABResponse
	err := t.breaker.Do(func() (innerErr error) {
		resp, innerErr = t.service.HitAB(ctx, in, opts...)
		return innerErr
	})
	return resp, err
}

func (t tagFeatureBreaker) BatchGetTagWithAB(ctx context.Context, in *tag_core.BatchGetTagRequestWithAB, opts ...grpc.CallOption) (*tag_core.ObjectProfiles, error) {
	var resp *tag_core.ObjectProfiles
	err := t.breaker.Do(func() (innerErr error) {
		resp, innerErr = t.service.BatchGetTagWithAB(ctx, in, opts...)
		return innerErr
	})
	return resp, err
}

func NewBreaker(service tag_core.TagServiceClient) *tagFeatureBreaker {
	return &tagFeatureBreaker{
		breaker: breaker.NewGoogleBreaker(),
		service: service,
	}
}
