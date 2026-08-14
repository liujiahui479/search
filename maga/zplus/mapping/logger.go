package mapping

import (
	"context"
	"os"
	"path/filepath"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/duke-git/lancet/v2/slice"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

type logger struct {
	*telemetry

	enabled bool

	name string

	ctxLogConfig string

	logFunc func(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

func newLogger(name string, config map[string]string) *logger {
	res := &logger{
		telemetry:    newTelemetry(name, config),
		enabled:      os.Getenv("DEBUG") == "true",
		name:         name,
		ctxLogConfig: os.Getenv("ctx_log_config"),
	}
	res.telFunc = res.logging
	return res
}

func (p *logger) logging(ctx context.Context, ctx2 *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if !p.enabled {
		return p.logFunc(ctx, ctx2, user, items)
	}

	if p.ctxLogConfig == "" {
		return p.logFunc(ctx, ctx2, user, items)
	}
	logger := ctxlog.NewCtxLogger(p.name, p.ctxLogConfig)
	if logger == nil {
		return p.logFunc(ctx, ctx2, user, items)
	}
	logger.CtxLogBefore(items, ctx2, user)

	result, err := p.logFunc(ctx, ctx2, user, items)

	logger.CtxLogAfter(result, ctx2, user)

	logs := make([]*_Log, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		predict := bizItem.Prediction
		bill := bizItem.GetBill()
		if bill == nil {
			bill = &zplusItem.Billing{}
		}
		title := bizItem.Title
		if title == nil {
			title = &zplusItem.Title{}
		}
		relation := title.Relation
		if relation == nil {
			relation = &zplusItem.Relation{}
		}
		logs = append(logs, &_Log{
			CreativeID: item.GetBizItem().CreativeID,
			Model:      predict.ModelName,
			CTR:        predict.Ctr,
			CVR:        predict.Cvr,
			ECPM:       bizItem.GetRanking().ECPM,
			BidPrice:   bill.BidPrice,
			Cost:       bill.Cost,
			IsOCPC:     bill.OcpcSecondStage,
			TitleID:    title.ID,
			Title:      title.Title,
			Relevance:  relation.RelationScore,
		})
	}

	slice.SortBy(logs, func(i, j *_Log) bool {
		return i.CreativeID < j.CreativeID
	})

	dir := filepath.Join("diff", "predict", zplusContext.ZplusContext2(ctx2.GetBizContext().Pandora).RequestID)
	if innerErr := os.MkdirAll(dir, os.ModePerm); innerErr != nil {
		log.Errorf(ctx, "create dir %s: %v", dir, innerErr)
		return items, err
	}

	path := filepath.Join(dir, p.name+".json")
	file, innerErr := os.Create(path)
	if innerErr != nil {
		log.Errorf(ctx, "create file %s: %v", path, innerErr)
		return items, err
	}
	defer file.Close()

	if innerErr = json.NewEncoder(file).Encode(logs); innerErr != nil {
		log.Errorf(ctx, "marshal items: %v", innerErr)
		return items, err
	}

	return items, nil
}

type _Log struct {
	CreativeID int64
	Model      string
	CTR        float64
	CVR        float64
	ECPM       float64
	BidPrice   float64
	Cost       float64
	IsOCPC     bool
	TitleID    string
	Title      string
	Relevance  float64
}
