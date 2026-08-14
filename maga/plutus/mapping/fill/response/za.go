package response

import (
	"context"
	"encoding/base64"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/typeconv"

	za_proto "git.in.zhihu.com/thrift-go/za-proto"
	"github.com/gogo/protobuf/proto"
)

func (f *FillResponseLogic) getZaInfo(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) string {
	z := f.constructZa(ctx, requestCtx, item)
	data, _ := proto.Marshal(z)
	return base64.StdEncoding.EncodeToString(data)
}

func (f *FillResponseLogic) getZaInfoJSON(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) *string {
	z := f.constructZa(ctx, requestCtx, item)
	data, _ := json.Marshal(z)
	return typeconv.ToPointer(string(data))
}

func (f *FillResponseLogic) constructZa(ctx context.Context, requestCtx *model.FrameRequestContext, item *model.FrameItem) *za_proto.AdInfo {
	var version *string
	if clientVersion := requestCtx.GetBizContext().ClientVersion; clientVersion != "" {
		version = &clientVersion
	}
	zoneID := requestCtx.GetBizContext().ZoneID
	timestamp := requestCtx.GetBizContext().Timestamp.Unix()
	adID := plutusModel.GetAdID(ctx, item)
	creativeID := plutusModel.GetCreativeID(ctx, item)

	info := &za_proto.AdInfo{
		AdId:       &adID,
		AdZoneId:   &zoneID,
		Category:   &[]string{"1"}[0],
		Version:    version,
		Timestamp:  &[]float32{float32(timestamp)}[0],
		CreativeId: &creativeID,
	}
	return info
}
