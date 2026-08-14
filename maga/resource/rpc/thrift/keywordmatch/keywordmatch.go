package keywordmatch

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/thrift-go/content_deliver_index_thrift/ad_keyword_match"
)

type KeywordMatch struct{}

func (r *KeywordMatch) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return ad_keyword_match.NewAdKeywordMatchServiceClient(thriftClient), nil
}
