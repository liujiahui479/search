package queryrelation

import "git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
import "git.in.zhihu.com/thrift-go/search_rel_thrift"

type QueryRelation struct {
}

func (p *QueryRelation) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}

	client := search_rel_thrift.NewRelServiceClient(thriftClient)
	return client, nil
}
