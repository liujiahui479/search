package inprocesspredictor

import (
	_ "embed"
	"fmt"

	api "git.in.zhihu.com/one-rpc-go/grpc-plutus-predictor/predictor"
	"gopkg.in/yaml.v3"

	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/option"
	"git.in.zhihu.com/ad-engine/tower/maga/inprocess/predictor/resource"
)

//go:embed config/predictor/server_config.yaml
var serverConfigYAML []byte

func Init() (api.PredictorServer, error) {
	opt := &option.Options{}
	if err := yaml.Unmarshal(serverConfigYAML, opt); err != nil {
		return nil, fmt.Errorf("unmarshal server_config.yaml: %w", err)
	}

	res, err := resource.New(opt)
	if err != nil {
		return nil, fmt.Errorf("init predictor resources: %w", err)
	}

	return res.GetPredictor(), nil
}
