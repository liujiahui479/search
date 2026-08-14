package contentprod

import (
	"fmt"
	"time"

	"git.in.zhihu.com/one-rpc-go/thrift-content_prod/content_prod_thrift/content"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
	cprpc "git.in.zhihu.com/ad-engine/tower/maga/rpc/contentprod"
)

type ContentProdClient struct{}

func (c *ContentProdClient) GenerateResource(name string, config map[string]string) (any, error) {
	thriftClient, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}

	timeoutRow, ok := config["timeout"]
	if !ok {
		return nil, fmt.Errorf("%s timeout is required", name)
	}
	timeout, err := time.ParseDuration(timeoutRow)
	if err != nil {
		return nil, err
	}

	sceneCode := config["sceneCode"]
	if sceneCode == "" {
		sceneCode = cprpc.SceneCodeFeedRecommend
	}

	client := content.NewContentServiceClient(thriftClient)
	return cprpc.NewRPCClient(client, timeout, sceneCode), nil
}
