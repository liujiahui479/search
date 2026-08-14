package queryindustry

import (
	"context"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
)

type QueryDomainLogic struct {
	*model.FrameUserLogic

	HeadStrong   string `inject:"headStrongDomains"`
	CommonStrong string `inject:"commonStrongDomains"`

	HeadStrongDomains   map[string]struct{}
	CommonStrongDomains map[string]struct{}
}

func NewQueryDomainLogic(
	name string,
	config map[string]string,
	headStrongDomains, commonStrongDomains map[string]struct{},
) *QueryDomainLogic {
	logic := &QueryDomainLogic{
		FrameUserLogic:      model.NewFrameUserLogic(name, config),
		HeadStrongDomains:   headStrongDomains,
		CommonStrongDomains: commonStrongDomains,
	}
	logic.UserFunc = logic.parseQueryDomainType

	return logic
}

func (r *QueryDomainLogic) InitLogic(name string, config map[string]string) (any, error) {
	r.FrameUserLogic = model.NewFrameUserLogic(name, config)
	r.UserFunc = r.parseQueryDomainType

	r.HeadStrongDomains = r.parseDomains(r.HeadStrong)
	r.CommonStrongDomains = r.parseDomains(r.CommonStrong)

	return r, nil
}

func (r *QueryDomainLogic) parseQueryDomainType(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser) error {
	bizContext := zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora)

	qp := bizContext.Features.QueryInfo.QueryProfile
	if qp == nil || qp.GetCategoryInfo().GetBayesL1() == nil {
		bizContext.Features.QueryInfo.DomainType = zplusContext.QueryDomainUnknown
		return nil
	}

	domain := zplusContext.QueryDomainUnknown
	for _, bslDomain := range qp.GetCategoryInfo().GetBayesL1() {
		if _, ok := r.HeadStrongDomains[bslDomain.GetName()]; ok {
			domain = zplusContext.QueryDomainTypeHeadStrong
			break
		} else if _, ok := r.CommonStrongDomains[bslDomain.GetName()]; ok {
			domain = zplusContext.QueryDomainTypeCommonStrong
			break
		}
	}

	if bizContext.Features == nil {
		bizContext.Features = &zplusContext.FeatureSet{}
	}

	if bizContext.Features.QueryInfo == nil {
		bizContext.Features.QueryInfo = &zplusContext.QueryInfo{}
	}
	bizContext.Features.QueryInfo.DomainType = domain
	return nil
}

func (r *QueryDomainLogic) parseDomains(domains string) map[string]struct{} {
	domainList := strings.Split(domains, ",")
	domainMap := make(map[string]struct{}, len(domainList))
	for _, domain := range domainList {
		domainMap[domain] = struct{}{}
	}
	return domainMap
}
