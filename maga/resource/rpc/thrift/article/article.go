package article

import (
	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"

	"git.in.zhihu.com/one-rpc-go/thrift-zhuanlan/zhuanlan_thrift/article"
)

type Article struct{}

func (r *Article) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	return article.NewArticleServiceClient(thriftClient), nil
}
