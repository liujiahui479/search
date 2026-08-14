package recall

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	modelItem "git.in.zhihu.com/ad-engine/tower/maga/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/xgconfig"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

type Recall struct {
	Redis    redis.Client       `inject:"redis"`
	XGConfig *xgconfig.XGConfig `inject:"xg_config"`
}

func (r *Recall) ProcessRecall(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) ([]*model.FrameItem, error) {
	if len(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.DeliverUUID) == 0 {
		return nil, nil
	}

	if requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeIOS && requestCtx.GetBizContext().PlatformType != modelContext.PlatformTypeAndroid {
		return nil, nil
	}
	templates := r.convertTemplates(requestCtx)
	if len(templates) == 0 {
		templates = []string{"horizontal_image", "vertical_image", "horizontal_video", "vertical_video"}
	}

	result := make([]*model.FrameItem, 0, len(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.DeliverUUID)*len(templates)*10)
	for _, uuid := range plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RetentionData.DeliverUUID {
		items, err := r.getFromRedis(ctx, uuid, requestCtx.GetBizContext().PlatformType, templates)
		if err != nil {
			return nil, err
		}
		result = append(result, items...)
		if len(items) > 0 {
			statsd.Increment(fmt.Sprintf("plutus-adserver-service.retention.uuid.%d.%s.count", uuid, "recall_item"))
		}
	}
	return result, nil
}

func (r *Recall) getFromRedis(ctx context.Context, uuid int64, platformType int64, templates []string) ([]*model.FrameItem, error) {
	result := make([]*model.FrameItem, 0, len(templates)*10)
	for _, tp := range templates {
		key := fmt.Sprintf("retention:uuid:%d:os:%d:%s", uuid, platformType, tp)
		creativeIDs, err := r.Redis.ZRevRange(ctx, key, 0, 10).Result()
		if err != nil {
			if !errors.Is(err, redis.Nil) {
				log.Errorf(ctx, "retention recall get creative ids from redis error: %s", err.Error())
			}
			continue
		}
		result = append(result, r.convertItem(creativeIDs, uuid)...)
	}

	return result, nil
}

func (r *Recall) convertItem(ids []string, uuid int64) []*model.FrameItem {
	cfg := r.XGConfig.DRetentionConfig()[uuid]
	if cfg == nil {
		return nil
	}
	result := make([]*model.FrameItem, 0, len(ids))
	for _, id := range ids {
		idInt, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			continue
		}
		item := model.NewFrameBizItemRowWithFieldCap(model.FrameDefaultFieldCap)
		item.SetBizItem(&modelItem.Item{
			Pandora: &plutusItem.Item{
				Retention: plutusItem.RetentionData{
					Mark:   true,
					Config: cfg,
				},
			},
			CreativeID: idInt,
		})
		result = append(result, item)
	}
	return result
}

func (r *Recall) convertTemplates(requestCtx *model.FrameRequestContext) []string {
	zmTemplate := requestCtx.GetBizContext().Headers["zm_templates"]
	if zmTemplate == "" {
		return nil
	}
	zmTemplates := strings.Split(zmTemplate, ",")
	if len(zmTemplates) == 0 {
		return nil
	}
	templates := make([]string, 0, len(zmTemplates))
	for _, t := range zmTemplates {
		switch t {
		case "1":
			templates = append(templates, "horizontal_image")
		case "2":
			templates = append(templates, "vertical_image")
		case "3":
			templates = append(templates, "horizontal_video")
		case "4":
			templates = append(templates, "vertical_video")
		}
	}
	return templates
}
