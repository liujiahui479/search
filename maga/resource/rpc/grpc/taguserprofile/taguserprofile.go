package taguserprofile

import (
	"fmt"
	"time"

	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/grpc"
	tcrpc "git.in.zhihu.com/ad-engine/tower/maga/rpc/tagcore"
)

type TagUserProfile struct {
}

func (r TagUserProfile) GenerateResource(name string, config map[string]string) (any, error) {
	grpcClient, err := grpc.NewGRPCClient(name, config)
	if err != nil {
		return nil, err
	}

	var timeout time.Duration
	var appGroupCode string
	var sceneCode string

	timeoutRow, ok := config["timeout"]
	if !ok {
		return nil, fmt.Errorf("timeout is required")
	}
	timeout, err = time.ParseDuration(timeoutRow)
	if err != nil {
		return nil, err
	}

	appGroupCode, ok = config["appgroupcode"]
	if !ok {
		return nil, fmt.Errorf("appgroupcode is required")
	}

	sceneCode, ok = config["scenecode"]
	if !ok {
		return nil, fmt.Errorf("scenecode is required")
	}

	serviceClient, err := tcrpc.NewRPCClient(
		tag_core.NewTagServiceClient(grpcClient),
		timeout,
		appGroupCode,
		sceneCode,
	)
	if err != nil {
		return nil, err
	}
	return serviceClient, nil
}
