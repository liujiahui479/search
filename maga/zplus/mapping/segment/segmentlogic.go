package segment

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	aiContent "git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type SegmentLogic struct {
	*model.FrameUserLogic

	SegmentKV db.KV[string, *aiContent.Segment] `inject:"segmentKV"`
}

func NewSegmentLogic(name string, config map[string]string, kv db.KV[string, *aiContent.Segment]) *SegmentLogic {
	res := &SegmentLogic{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		SegmentKV:      kv,
	}
	res.UserFunc = res.getSegmentUserFeature
	return res
}

func (r *SegmentLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameUserLogic = model.NewFrameUserLogic(name, config)
	r.UserFunc = r.getSegmentUserFeature
	return r, nil
}

func (r *SegmentLogic) getSegmentUserFeature(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	segment, err := r.SegmentKV.Get(ctx, zplusContext.ZplusContext3(requestCtx).Features.QueryInfo.Query)
	if err != nil {
		log.Info(ctx, "SegmentKV get err : %w", err)
		return err
	}

	if len(segment.Words) == 0 {
		return nil
	}

	filterPosTypeMap := map[aiContent.PosType_Type]string{
		aiContent.PosType_c: aiContent.PosType_c.String(),
		aiContent.PosType_d: aiContent.PosType_d.String(),
		aiContent.PosType_p: aiContent.PosType_p.String(),
		aiContent.PosType_u: aiContent.PosType_u.String(),
		aiContent.PosType_w: aiContent.PosType_w.String(),
	}

	resp := make([]string, 0, len(segment.Words))
	for _, segmentWord := range segment.Words {

		if segmentWord.GrainType != aiContent.GrainType_Coarse {
			continue
		}

		if _, ok := filterPosTypeMap[segmentWord.PosType]; ok {
			continue
		}
		resp = append(resp, segmentWord.Word)
	}
	zplusContext.ZplusContext3(requestCtx).Features.QueryInfo.Segments = resp
	return nil
}
