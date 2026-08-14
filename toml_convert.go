package main

import (
	"encoding/json"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/internal/resource"
	"git.in.zhihu.com/ad-engine/tower/internal/service"
	"os"

	"github.com/spf13/viper"
	"gopkg.in/yaml.v2"
)

func main2() {
	v1 := viper.New()
	v1.SetConfigFile("business/plutus/config/system_bp.yaml")

	if err := v1.ReadInConfig(); err != nil {
		fmt.Println("读取 文件出错", err)
	}

	config := &service.Option{}
	if err := v1.Unmarshal(config); err != nil {
		fmt.Println("解析  文件出错", err)
	}

	var extraCommonResources []resource.Option

	for idx, kvConfig := range config.Resource.KVResource {
		sources := kvConfig.Source
		if kvConfig.BizConfig == nil {
			config.Resource.KVResource[idx].BizConfig = make(map[string]string, len(sources))
		}

		for _, sourceConfig := range sources {
			extraCommonResources = append(extraCommonResources, resource.Option{
				Name:   fmt.Sprintf("%s_%s", kvConfig.Name, sourceConfig.Name),
				Driver: sourceConfig.Driver,
				Config: sourceConfig.Config,
			})
			config.Resource.KVResource[idx].BizConfig[sourceConfig.Name] = fmt.Sprintf("%s_%s", kvConfig.Name, sourceConfig.Name)
		}
		config.Resource.KVResource[idx].Source = nil
	}
	config.Resource.CommonResource = append(config.Resource.CommonResource, extraCommonResources...)

	fmt.Println(config.Resource.KVResource)
	bytes, err := yaml.Marshal(config)
	if err != nil {
		return
	}
	err = os.WriteFile("test_a.yaml", bytes, 0644)
	if err != nil {
		return
	}
}

func main() {

	v1 := viper.New()
	v1.SetConfigFile("test_a.yaml")

	if err := v1.ReadInConfig(); err != nil {
		fmt.Println("读取 文件出错", err)
	}

	config := &service.Option{}
	if err := v1.Unmarshal(config); err != nil {
		fmt.Println("解析  文件出错", err)
	}

	var kvMap = make(map[string]string)
	var resourceMap = make(map[string]string)

	bytes, _ := os.ReadFile("resource.json")
	json.Unmarshal(bytes, &resourceMap)

	bytes, _ = os.ReadFile("kv.json")
	json.Unmarshal(bytes, &kvMap)

	for idx, kvConfig := range config.Resource.KVResource {

		newDriver, ok := kvMap[kvConfig.Driver]
		if !ok {
			fmt.Println("class not found", kvConfig.Driver)
			continue
		}

		config.Resource.KVResource[idx].Driver = newDriver
	}

	for idx, resConfig := range config.Resource.CommonResource {

		newDriver, ok := resourceMap[resConfig.Driver]
		if !ok {
			fmt.Println("class not found", resConfig.Driver)
			continue
		}

		config.Resource.CommonResource[idx].Driver = newDriver
	}
	bytes, err := yaml.Marshal(config)
	if err != nil {
		return
	}
	err = os.WriteFile("test3.yaml", bytes, 0644)
	if err != nil {
		return
	}
}
