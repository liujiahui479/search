package contentcpdb

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/maps"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/utils"
	content2 "git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"
)

type ContentCPKV struct {
	CreativeKV  db.KV[string, *promotion.Creative]  `inject:"creativeKV"`
	PromotionKV db.KV[string, *promotion.Promotion] `inject:"promotionKV"`
	CacheClient redis.Cmdable                       `inject:"redis"`
	data        map[model.FrameUniqueID][]*promotion.CreativePromotion
}

func (c *ContentCPKV) InitKV(config map[string]string) (any, error) {
	c.data = make(map[model.FrameUniqueID][]*promotion.CreativePromotion, maxDataCount)

	c.syncData()
	utils.SafelyGo(func() {
		for {
			time.Sleep(syncIntervalSeconds * time.Second)
			c.syncData()
		}
	}, func(err error) {
	})
	return c, nil
}

func NewContentCPKV(creativeKV db.KV[string, *promotion.Creative],
	promotionKV db.KV[string, *promotion.Promotion],
	cacheClient redis.Cmdable,
) *ContentCPKV {
	kv := &ContentCPKV{
		CreativeKV:  creativeKV,
		PromotionKV: promotionKV,
		CacheClient: cacheClient,
		data:        make(map[model.FrameUniqueID][]*promotion.CreativePromotion, maxDataCount),
	}

	kv.syncData()
	utils.SafelyGo(func() {
		for {
			time.Sleep(syncIntervalSeconds * time.Second)
			kv.syncData()
		}
	}, func(err error) {
	})
	return kv
}

func (c *ContentCPKV) syncData() {
	ctx := context.Background()
	ids, err := c.getProcessingContents(ctx)
	if err != nil {
		log.Errorf(ctx, "[SyncDataErr] content cp kv sync data err: %+v", err)
		return
	}

	result := c.getCpsByContents(ctx, ids)
	if len(result) > 0 {
		c.data = result
	}
}

func (c *ContentCPKV) getProcessingContents(ctx context.Context) ([]string, error) {
	ids := make([]string, 0, maxProcessingContentCount)
	var cursor uint64
	for {
		vals, newCursor, err := c.CacheClient.SScan(ctx, processingContentPrefix, cursor, "*", scanCount).Result()
		if err != nil {
			return ids, err
		}

		ids = append(ids, vals...)
		if newCursor == 0 {
			break
		} else {
			cursor = newCursor
		}
	}

	return ids, nil
}

func (c *ContentCPKV) getCpsByContents(ctx context.Context, ids []string) map[model.FrameUniqueID][]*promotion.CreativePromotion {
	result := make(map[model.FrameUniqueID][]*promotion.CreativePromotion, len(ids))
	pages := slices.Paginate(ids, pageSize)
	for _, subIDs := range pages {
		tmpResult, err := c.getCpsBySubContents(ctx, subIDs)
		if err != nil {
			continue
		}

		result = maps.Merge(result, tmpResult)
	}

	return result
}

func (c *ContentCPKV) getCpsBySubContents(ctx context.Context, ids []string) (map[model.FrameUniqueID][]*promotion.CreativePromotion, error) {
	cmds := make([]*redis.StringSliceCmd, 0, len(ids))
	_, err := c.CacheClient.Pipelined(ctx, func(pipeliner redis.Pipeliner) error {
		for _, id := range ids {
			cmds = append(cmds, pipeliner.SMembers(ctx, fmt.Sprintf("%s%s", indexInvertPrefix, id)))
		}
		return nil
	})
	if err != nil {
		return map[model.FrameUniqueID][]*promotion.CreativePromotion{}, err
	}

	results := make(map[model.FrameUniqueID][]*promotion.CreativePromotion, len(ids))
	for i, cmd := range cmds {
		resp, err := cmd.Result()
		if err != nil {
			log.Warnf(ctx, "[getCtIDsBySubContentsErr] err: %+v", err)
			continue
		}

		cps := c.buildCps(ctx, resp)
		if len(cps) == 0 {
			continue
		}

		if uniqueID := c.convertUniqueID(ids[i]); uniqueID.Id > 0 {
			results[uniqueID] = cps
		}
	}

	return results, nil
}

func (c *ContentCPKV) buildCps(ctx context.Context, ctIDs []string) []*promotion.CreativePromotion {
	cps := make([]*promotion.CreativePromotion, 0, len(ctIDs))
	for _, ctID := range ctIDs {
		creative, _ := c.CreativeKV.Get(ctx, ctID)
		if creative == nil {
			continue
		}

		pt, _ := c.PromotionKV.Get(ctx, creative.PID)
		if pt == nil {
			continue
		}

		cps = append(cps, promotion.NewCreativePromotion(creative, pt))
	}

	return cps
}

func (c *ContentCPKV) convertUniqueID(content string) model.FrameUniqueID {
	arrContent := strings.Split(content, ":")
	if len(arrContent) != contentLen {
		return model.FrameUniqueID{}
	}

	docID, err := strconv.ParseInt(arrContent[1], 10, 64)
	if err != nil {
		return model.FrameUniqueID{}
	}

	var docType content2.DocType_Type
	switch arrContent[0] {
	case "post":
		docType = content2.DocType_Article
	case "answer":
		docType = content2.DocType_Answer
	case "zvideo":
		docType = content2.DocType_ZVideo
	case "pin":
		docType = content2.DocType_Pin
	}

	return model.FrameUniqueID{
		DocType: docType,
		Id:      docID,
	}
}

func (c *ContentCPKV) Get(ctx context.Context, k model.FrameUniqueID) ([]*promotion.CreativePromotion, error) {
	return c.data[k], nil
}

func (c *ContentCPKV) Set(ctx context.Context, k model.FrameUniqueID, v []*promotion.CreativePromotion) error {

	panic("implement me")
}

func (c *ContentCPKV) Del(ctx context.Context, k model.FrameUniqueID) error {

	panic("implement me")
}

func (c *ContentCPKV) GetAllCPs() map[model.FrameUniqueID][]*promotion.CreativePromotion {
	return c.data
}
