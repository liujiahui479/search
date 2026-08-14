package readfilter

import (
	"context"
	"errors"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/filter"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-moneta-plus/moneta_plus_thrift"
	monetaThrift "git.in.zhihu.com/one-rpc-go/thrift-moneta-plus/moneta_plus_thrift"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

const (
	defaultViewLimitHour = 24
	defaultClickLimitDay = 1
)

type ReadFilter struct {
	*filter.TelemetryFilter

	ReadClient *moneta_plus_thrift.HasReadServiceClient `inject:"read_client"`

	viewCheckHours int64
	clickCheckDays int64
}

func (f *ReadFilter) InitLogic(name string, config map[string]string) (any, error) {
	f.TelemetryFilter = filter.NewTelemetryFilter(name, config)
	f.TelemetryFilterFunc = f.Filter
	f.viewCheckHours = defaultViewLimitHour
	f.clickCheckDays = defaultClickLimitDay
	return f, nil
}

func (f *ReadFilter) Filter(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if err := f.batchGetReadInfo(ctx, user, items); err != nil {
		log.Errorf(ctx, "batchGetReadInfo err: %v", err)
		return nil, nil
	}

	results := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem == nil || bizItem.Business == nil {
			continue
		}
		if bizItem.Business.HasPageShow || bizItem.Business.HasCardShow {
			continue
		}

		results = append(results, item)
	}

	return results, nil
}

func (f *ReadFilter) batchGetReadInfo(ctx context.Context, user *model.FrameUser, items []*model.FrameItem) error {
	readContentList := f.convertHasReader(ctx, items)

	reqParams := &monetaThrift.ReadRequest{
		MemberID:        user.MemberId(),
		Contents:        readContentList,
		TouchCheckHours: &f.viewCheckHours,
		ReadCheckDays:   &f.clickCheckDays,
	}

	if len(reqParams.GetContents()) == 0 {
		return nil
	}
	hasReadResp, err := f.ReadClient.ZhiPlusHasReadV2(ctx, reqParams)
	if err != nil {
		return err
	}

	return f.handlerReadInfo(ctx, user, items, hasReadResp)
}

func (f *ReadFilter) convertHasReader(ctx context.Context, items []*model.FrameItem) []*monetaThrift.Content {
	contentPair := make([]*monetaThrift.Content, len(items))
	for i, item := range items {
		docID := item.GetCommonItem().Id()
		switch docID.GetDocType() {
		case content.DocType_Answer:
			contentPair[i] = &monetaThrift.Content{
				ContentID:   docID.GetId(),
				ContentType: monetaThrift.ContentType_ANSWER,
			}
		case content.DocType_Article:
			contentPair[i] = &monetaThrift.Content{
				ContentID:   docID.GetId(),
				ContentType: monetaThrift.ContentType_ARTICLE,
			}
		case content.DocType_ZVideo:
			contentPair[i] = &monetaThrift.Content{
				ContentID:   docID.GetId(),
				ContentType: monetaThrift.ContentType_ZVIDEO,
			}
		case content.DocType_Pin:
			contentPair[i] = &monetaThrift.Content{
				ContentID:   docID.GetId(),
				ContentType: monetaThrift.ContentType_PIN,
			}
		}

	}
	return contentPair
}

func (f *ReadFilter) handlerReadInfo(ctx context.Context, user *model.FrameUser, items []*model.FrameItem, hasReadRes []*monetaThrift.ReadStatus) error {
	if len(hasReadRes) != len(items) {
		return errors.New("hasReadRes length not equal to items length")
	}
	for i, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem == nil || bizItem.Business == nil {
			continue
		}

		log.Infof(ctx, "hasReadRes[%d]:  touch: %v, read: %v", i, hasReadRes[i].GetHasTouch(), hasReadRes[i].GetHasRead())
		bizItem.Business.HasPageShow = hasReadRes[i].GetHasTouch()
		bizItem.Business.HasCardShow = hasReadRes[i].GetHasRead()
	}
	return nil
}
