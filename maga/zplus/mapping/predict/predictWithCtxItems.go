package predict

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
)

const (
	PAGE_SIZE = 64
)

type PredictWithCtxItemsLogic struct {
	*mapping.Paginator

	Client serving.PredictServiceClient `inject:"predictService"`
	Model  string                       `inject:"modelName"`

	MappingFeild map[string]string `inject:"map"`

	filterOcpxGoals map[int64]struct{}

	pageSize int
}

func NewPredictWithCtxItemsLogic(
	name string,
	config map[string]string,
	client serving.PredictServiceClient,
	modelName string,
	_mapping map[string]string,
) *PredictWithCtxItemsLogic {

	logic := &PredictWithCtxItemsLogic{
		Paginator: mapping.NewPaginator(name, config),

		Client: client,
		Model:  modelName,

		MappingFeild: _mapping,
	}

	logic.BizNodeType = "predict"
	logic.Func = logic.bizMapping
	logic.parseOcpxGoalFilter(config)

	pageSize, err := strconv.Atoi(config["pageSize"])
	if err != nil {
		logic.pageSize = 0
	} else {
		logic.pageSize = pageSize
	}

	return logic
}

func (p *PredictWithCtxItemsLogic) InitLogic(name string, config map[string]string) (any, error) {

	p.Paginator = mapping.NewPaginator(name, config)
	p.BizNodeType = "predict"
	p.Func = p.bizMapping
	p.parseOcpxGoalFilter(config)
	return p, nil
}

func (p *PredictWithCtxItemsLogic) bizMapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	bizContext := zplusContext.ZplusContext3(requestCtx)
	allItems := bizContext.Internal.PrerankItems

	predictItems := p.filterItemsByOcpxGoal(allItems)

	statsd.Gauge(strings.Join([]string{"zplus_engine.predict_ctx.item_size", p.Model}, "."), float64(len(predictItems)))

	fn := func(pageItems []*model.FrameItem) []*model.FrameItem {
		defer func() {
			if r := recover(); r != nil {
				log.Errorf(ctx, "PredictWithCtxItemsLogic recover: %v", r)
			}
		}()
		_, err := p.bizMappingOnce(ctx, requestCtx, user, pageItems)
		if err != nil {
			log.Errorf(ctx, "predict: %v", err)
		}
		return pageItems
	}

	pageSize := config.GetIntByNamespace("application", "predict_page_size", PAGE_SIZE)
	if p.pageSize > 0 {
		pageSize = p.pageSize
	}
	slices.PaginateWithRet(predictItems, pageSize, fn)

	return allItems, nil
}

func (p *PredictWithCtxItemsLogic) filterItemsByOcpxGoal(items []*model.FrameItem) []*model.FrameItem {
	if len(p.filterOcpxGoals) == 0 {
		return items
	}
	filtered := make([]*model.FrameItem, 0, len(items))
	for _, item := range items {
		ocpxGoal := zplusItem.ZplusItem3(item).GetPromotion().OcpxGoal
		if _, ok := p.filterOcpxGoals[ocpxGoal]; ok {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (p *PredictWithCtxItemsLogic) parseOcpxGoalFilter(cfg map[string]string) {
	raw := strings.TrimSpace(cfg["filterOcpxGoals"])
	if raw == "" {
		return
	}
	result := make(map[int64]struct{})
	for _, part := range strings.Split(raw, ",") {
		if id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64); err == nil {
			result[id] = struct{}{}
		}
	}
	p.filterOcpxGoals = result
}

func (p *PredictWithCtxItemsLogic) bizMappingOnce(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	featureSet := buildFeatureSet(requestCtx, user, items)

	req := &serving.PredictRequest{ModelName: p.Model, Request: featureSet}
	resp, err := p.Client.PredictModel(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("predict: %w", err)
	}

	if len(resp.Result) != len(items) {
		log.Errorf(ctx, "predict: result count not match, expect %d, got %d", len(items), len(resp.Result))
		return items, nil
	}

	p.handlePredictedResult(items, resp)

	return items, nil
}

func (p *PredictWithCtxItemsLogic) handlePredictedResult(items []*model.FrameItem, resp *serving.PredictResponse) {
	results := resp.GetResult()

	for idx, item := range items {
		scores := results[idx].GetTaskScore()
		bizItem := zplusItem.ZplusItem3(item)

		for k, v := range p.MappingFeild {
			score := scores[v]

			switch k {
			case fieldCTR:
				bizItem.Prediction.Ctr = score

				bizItem.Prediction.ModelName = resp.GetModelName()
				bizItem.Prediction.ModelVersion = resp.GetModelVersion()
			case fieldCVR:
				bizItem.Prediction.Cvr = score
			case fieldOrderCVR:
				bizItem.Prediction.OrderCvr = score
			case fieldDeepCVR:
				bizItem.Prediction.DeepCvr = score
			case fieldOcpxCTR:
				bizItem.Prediction.OcpxCtr = score
			case fieldOcpxCVR:
				bizItem.Prediction.OcpxCvr = score
			case fieldPrerankCTR:
				bizItem.Prediction.PrerankCtr = score

				bizItem.Prediction.PrerankModelName = resp.GetModelName()
				bizItem.Prediction.PrerankModelVersion = resp.GetModelVersion()
			case fieldPrerankCVR:
				bizItem.Prediction.PrerankCvr = score
			case fieldPrerankOrderCVR:
				bizItem.Prediction.PrerankOrderCvr = score
			case fieldPrerankDeepCVR:
				bizItem.Prediction.PrerankDeepCvr = score
			case fieldPrerankOcpxCTR:
				bizItem.Prediction.PrerankOcpxCtr = score
			case fieldPrerankOcpxCVR:
				bizItem.Prediction.PrerankOcpxCvr = score
			case fieldPrerankRel:
				bizItem.Prediction.PrerankRelScore = score
			}

			if score == 0 {
				statsd.Increment(strings.Join([]string{"zplus_engine.predict.zero_score", k}, "."))
			}

			if score == 0 {
				statsd.Increment(strings.Join([]string{"zplus_engine.predict.zero_score", p.Model, k}, "."))
			}
		}
	}
}
