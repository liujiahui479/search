package userfeaturedb

import (
	"context"
	"testing"
	"time"

	"git.in.zhihu.com/pb-go/feature-schema-proto/feature"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

type mockFeatureClient struct {
	deadlineRecorded time.Time
	returnEmpty      bool
}

func (m *mockFeatureClient) BatchGetFeatureInfo(ctx context.Context, _ *serving.BatchGetFeatureInfoRequest, _ ...grpc.CallOption) (*serving.BatchGetFeatureInfoResponse, error) {
	if dl, ok := ctx.Deadline(); ok {
		m.deadlineRecorded = dl
	}
	if m.returnEmpty {
		return &serving.BatchGetFeatureInfoResponse{}, nil
	}
	return &serving.BatchGetFeatureInfoResponse{
		FeatureInfos: []*serving.FeatureInfo{
			{UserInfo: &feature.UserInfo{}},
		},
	}, nil
}

func (m *mockFeatureClient) GetUserLastNAggregate(_ context.Context, _ *serving.LastNRequest, _ ...grpc.CallOption) (*serving.LastNAggregateResponse, error) {
	return nil, nil
}

func (m *mockFeatureClient) BatchGetHistoryFeatureInfo(_ context.Context, _ *serving.BatchGetHistoryFeatureInfoRequest, _ ...grpc.CallOption) (*serving.BatchGetFeatureInfoResponse, error) {
	return nil, nil
}

func (m *mockFeatureClient) GetSceneABParam(_ context.Context, _ *serving.GetSceneABParamRequest, _ ...grpc.CallOption) (*serving.GetSceneABParamResponse, error) {
	return nil, nil
}

func (m *mockFeatureClient) UpdateHotNews(_ context.Context, _ *serving.UpdateHotNewsRequest, _ ...grpc.CallOption) (*serving.UpdateHotNewsResponse, error) {
	return nil, nil
}

func (m *mockFeatureClient) GetSocialContents(_ context.Context, _ *serving.GetSocialContentsRequest, _ ...grpc.CallOption) (*serving.GetSocialContentsResponse, error) {
	return nil, nil
}

func (m *mockFeatureClient) BatchGetLastPublish(_ context.Context, _ *serving.BatchGetLastPublishRequest, _ ...grpc.CallOption) (*serving.BatchGetLastPublishResponse, error) {
	return nil, nil
}

func (m *mockFeatureClient) BatchGetLastBehaviors(_ context.Context, _ *serving.BatchGetLastBehaviorsRequest, _ ...grpc.CallOption) (*serving.BatchGetLastBehaviorsResponse, error) {
	return nil, nil
}

func (m *mockFeatureClient) GetUserPolicyData(_ context.Context, _ *serving.GetUserPolicyDataRequest, _ ...grpc.CallOption) (*serving.GetUserPolicyDataResponse, error) {
	return nil, nil
}

func TestWithZoneID(t *testing.T) {
	ctx := WithZoneID(context.Background(), 542)
	id, ok := zoneIDFromContext(ctx)
	assert.True(t, ok)
	assert.Equal(t, int32(542), id)
}

func TestZoneIDFromContext_Missing(t *testing.T) {
	_, ok := zoneIDFromContext(context.Background())
	assert.False(t, ok)
}

func TestGet_ZoneSpecificTimeout(t *testing.T) {
	mock := &mockFeatureClient{}
	kv := New(mock, "test-scene", map[int32]time.Duration{542: 40 * time.Millisecond}, 70*time.Millisecond)

	before := time.Now()
	_, err := kv.Get(WithZoneID(context.Background(), 542), 1)
	require.NoError(t, err)

	assert.WithinDuration(t, before.Add(40*time.Millisecond), mock.deadlineRecorded, 5*time.Millisecond)
}

func TestGet_DefaultTimeout(t *testing.T) {
	mock := &mockFeatureClient{}
	kv := New(mock, "test-scene", map[int32]time.Duration{542: 40 * time.Millisecond}, 70*time.Millisecond)

	before := time.Now()
	_, err := kv.Get(WithZoneID(context.Background(), 105), 1)
	require.NoError(t, err)

	assert.WithinDuration(t, before.Add(70*time.Millisecond), mock.deadlineRecorded, 5*time.Millisecond)
}

func TestGet_NoTimeout(t *testing.T) {
	mock := &mockFeatureClient{}
	kv := New(mock, "test-scene", nil, 0)

	_, err := kv.Get(context.Background(), 1)
	require.NoError(t, err)

	assert.True(t, mock.deadlineRecorded.IsZero(), "不应设置 deadline")
}

func TestGet_EmptyResponse(t *testing.T) {
	mock := &mockFeatureClient{returnEmpty: true}
	kv := New(mock, "test-scene", nil, 0)

	info, err := kv.Get(context.Background(), 1)
	require.NoError(t, err)
	assert.NotNil(t, info, "空响应应返回空 UserInfo 而非 nil")
}
