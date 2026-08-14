package item

import (
	"context"

	"git.in.zhihu.com/ad-engine/framework/common/macro"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feed"
)

type AlgFactor struct {
	OcpcBf            float64 `json:"ocpc_bf"`
	Boot              float64 `json:"boot"`
	Ecpc              float64 `json:"ecpc"`
	Nobid             float64 `json:"nobid"`
	Cost              float64 `json:"cost"`
	EcpmWeight        float64 `json:"ecpm_weight"`
	WeightCoef        float64 `json:"weight_coef"`
	BootFactor        float64 `json:"boot_factor"`
	CostFactor        float64 `json:"cost_factor"`
	Allowance         float64 `json:"allowance"`
	BudgetFactorValue float64 `json:"budget_factor_value"`
	AlgorithmWeight   float64 `json:"algorithm_weight"`
	FeedControlType   float64 `json:"feed_control_type"`

	RelBiddingFactor float64 `json:",omitempty"`
}

func (f *AlgFactor) JSONMarshal(ctx context.Context) string {
	str, err := json.Marshal(f)
	if err != nil {
		log.Errorf(ctx, "[AlgFactorJsonMarshalErr] af: %+v, err: %+v", f, err)
		return ""
	}
	return string(str)
}

func (f *AlgFactor) JonMarshalString() string {
	str, err := json.Marshal(f)
	if err != nil {
		log.Errorf(context.Background(), "[AlgFactorJsonMarshalErr] af: %+v, err: %+v", f, err)
		return ""
	}
	return string(str)
}

type ColdStartData struct {
	AlgorithmWeight float64
	Status          int64   `json:"cold_start_status"`
	PassRate        float64 `json:"cold_start_pass_rate"`
	OriEcpm         float64 `json:"cold_start_ori_ecpm"`
	Level           int     `json:"cold_start_level"`
}

type RankingData struct {
	AlgFactor *AlgFactor `json:"alg_factor"`
	BfFactor  *BfFactor  `json:"bf_factor"`
	ColdStart *ColdStartData

	ECPM            float64
	ECPMExp         float64
	PremiumECPM     float64
	RankScore       float64 `json:"rank_score"`
	EcpmIdx         int
	MOScore         float64
	MORankScore     float64
	Cpm             float64
	MultiTaskResult *macro.MultiTaskPredictResult
	OcpcResult      *macro.OcpcPredictResult
	OcpcInfo        *macro.OcpcInfo
	IsSkipPreRank   bool    `json:"is_skip_pre_rank"`
	PredictECpm     float64 `json:"predict_ecpm"`
	PredictOcpxCvr  float64 `json:"predict_ocpx_cvr"`
	Ltr             float64 `json:"ltr"`
	SpuCtrCvrECpm   float64 `json:"spu_ctr_cvr_ecpm"`
	MtVoteupReward  float64 `json:"mt_voteup_reward"`
	MtCollectReward float64 `json:"mt_collect_reward"`
	MtCommentReward float64 `json:"mt_comment_reward"`
	MtShareReward   float64 `json:"mt_share_reward"`
	MtFollowReward  float64 `json:"mt_follow_reward"`
	MtThankReward   float64 `json:"mt_thank_reward"`
	OriginEcpm      float64 `json:"origin_ecpm"`
	RankEcpm        float64 `json:"rank_ecpm"`
	DeliverEcpm     float64 `json:"deliver_ecpm"`

	Interaction             float64            `json:"pos_interaction"`
	Finish                  float64            `json:"finish"`
	PrerankPredictVal       string             `json:"cp_predict_val"`
	PrerankStrategyVal      string             `json:"cp_strategy_val"`
	PrerankCustomBoostRatio float64            `json:"custom_boost_ratio_cp"`
	PrerankOriginalECpm     float64            `json:"cp_original_ecpm"`
	OriECpm                 float64            `json:"ori_ecpm"`
	PureECpm                float64            `json:"jp_pure_ecpm"`
	PredictVal              string             `json:"jp_predict_val"`
	StrategyVal             string             `json:"jp_strategy_val"`
	FeedRankInfo            *feed.FeedRankInfo `json:"feed_rank_info"`
	CustomBoostRatio        float64            `json:"custom_boost_ratio_jp"`

	PreankRelevance float32 `json:",omitempty"`
	PreankCtcvr     float64 `json:",omitempty"`
	PrerankOcpxCvr  float64 `json:",omitempty"`
	PrerankEcpm     float64 `json:",omitempty"`
}
