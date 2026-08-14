package queryindustry

import (
	"context"

	"git.in.zhihu.com/go/base/telemetry/log"
	ahocorasick "github.com/BobuSumisu/aho-corasick"
	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type IsTopQueryLogic struct {
	*model.FrameUserLogic

	TopQueryKV db.KV[struct{}, *ahocorasick.Trie] `inject:"topQueryKV"`
}

func NewIsTopQueryLogic(name string, config map[string]string, kv db.KV[struct{}, *ahocorasick.Trie]) *IsTopQueryLogic {
	logic := &IsTopQueryLogic{
		FrameUserLogic: model.NewFrameUserLogic(name, config),
		TopQueryKV:     kv,
	}
	logic.UserFunc = logic.isTopQuery

	return logic
}

func (l *IsTopQueryLogic) InitLogic(name string, config map[string]string) (any, error) {
	l.FrameUserLogic = model.NewFrameUserLogic(name, config)
	l.UserFunc = l.isTopQuery

	return l, nil
}

func (l *IsTopQueryLogic) isTopQuery(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	bizContext := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)

	trie, err := l.TopQueryKV.Get(ctx, struct{}{})
	if err != nil || trie == nil {
		log.Errorf(ctx, "[IsTopQueryLogic] get trie err: %+v", err)
		return nil
	}

	matchWords := make([]string, 0)
	matched := trie.MatchString(bizContext.Features.QueryInfo.QueryTerm)
	for _, matcher := range matched {
		matchWords = append(matchWords, matcher.MatchString())
	}

	if bizContext.Features == nil {
		bizContext.Features = &zplusContext.FeatureSet{}
	}

	if bizContext.Features.QueryInfo == nil {
		bizContext.Features.QueryInfo = &zplusContext.QueryInfo{}
	}
	bizContext.Features.QueryInfo.MatchedTopQuery = matchWords

	return nil
}
