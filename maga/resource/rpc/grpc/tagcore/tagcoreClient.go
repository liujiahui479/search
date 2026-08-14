package tagcore

import (
	"fmt"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"

	"git.in.zhihu.com/ad-engine/tower/maga/rpc/tagcore"
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
)

type TagCoreClient struct{}

func (t *TagCoreClient) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}
	client := tag_core.NewTagServiceClient(grpcClient)

	var timeout time.Duration
	timeoutRow, ok := config["timeout"]
	if !ok {
		return nil, fmt.Errorf("timeout is required")
	}
	timeout, err = time.ParseDuration(timeoutRow)
	if err != nil {
		return nil, err
	}

	appGroupCode, ok := config["appgroupcode"]
	if !ok {
		return nil, fmt.Errorf("appgroupcode is required")
	}

	sceneCode, ok := config["scenecode"]
	if !ok {
		return nil, fmt.Errorf("sceneCode is required")
	}

	return tagcore.NewRPCClient(client, timeout, appGroupCode, sceneCode)
}
