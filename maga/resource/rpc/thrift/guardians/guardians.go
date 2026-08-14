package guardians

import (
	"git.in.zhihu.com/Security-Platform/go-protos/guardians-go/gen-go/guardians_go_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/resource/rpc/thrift"
)

type Guardians struct{}

func (g *Guardians) GenerateResource(name string, config map[string]string) (any, error) {
	client, err := thrift.NewThriftClient(name, config)
	if err != nil {
		return nil, err
	}
	serviceClient := guardians_go_thrift.NewEventReceiveServiceClient(client)
	return serviceClient, nil
}
