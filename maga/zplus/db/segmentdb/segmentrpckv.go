package segmentdb

import (
	"context"
	"errors"
	"fmt"

	aiContent "git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"git.in.zhihu.com/thrift-go/zai_pb_thrift"
	"git.in.zhihu.com/thrift-go/zai_pb_thrift/segment"
	"github.com/gogo/protobuf/proto"
)

type SegmentKV struct {
	Service zai_pb_thrift.SegmentService `inject:"segmentService"`
}

func (s *SegmentKV) InitKV(config map[string]string) (any, error) {
	return s, nil
}

func (s *SegmentKV) Get(ctx context.Context, query string) (*aiContent.Segment, error) {
	rpcRes, err := s.Service.Segment(ctx, &segment.SegmentRequest{
		Content:          &query,
		FieldType:        aiContent.FieldType_Default.String(),
		StopWordType:     aiContent.StopWordType_Common.String(),
		MergeCoarse:      true,
		RequireIdf:       false,
		RequireEmbedding: false,
		RemovePuncts:     true,
		RemoveEmoji:      true,
	})
	if err != nil {
		return nil, fmt.Errorf("fetch segment: %w", err)
	}

	if len(rpcRes.GetSegment()) == 0 {
		return nil, errors.New("empty segment")
	}

	var aiSegment aiContent.Segment
	if err = proto.Unmarshal(rpcRes.GetSegment(), &aiSegment); err != nil {
		return nil, err
	}
	return &aiSegment, nil
}

func (s *SegmentKV) Set(ctx context.Context, k string, v *aiContent.Segment) error {
	return nil
}

func (s *SegmentKV) Del(ctx context.Context, k string) error {
	return nil
}

func NewSegmentKV(service zai_pb_thrift.SegmentService) *SegmentKV {
	return &SegmentKV{
		Service: service,
	}
}
