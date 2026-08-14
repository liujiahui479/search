package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/internal/register"
	"git.in.zhihu.com/ad-engine/tower/internal/scheduler"
	"git.in.zhihu.com/ad-engine/tower/internal/service"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/spf13/viper"
)

func main() {
	ctx := context.Background()

	config, err := getConfig()
	if err != nil {
		log.Fatalf(ctx, "read config file error : %v.", err)
		os.Exit(-1)
	}

	registryCentry := register.NewMetaRegistry()

	if err := registryCentry.RegistryResource(config); err != nil {
		log.Fatalf(ctx, "registry resource error : %v.", err)
		os.Exit(-1)
	}

	if err := registryCentry.RegistryLogic(); err != nil {
		log.Fatalf(ctx, "registry logic error : %v.", err)
		os.Exit(-1)
	}

	graphScheduler, err := scheduler.NewGraphScheduler(config)
	if err != nil {
		log.Fatalf(ctx, "new graph scheduler error : %v.", err)
		os.Exit(-1)
	}

	serviceMeta, err := registryCentry.GetService(config.Driver)
	if err != nil {
		log.Fatalf(ctx, "new graph scheduler error : %v.", err)
		os.Exit(-1)
	}

	app, err := service.InitService(config, serviceMeta, graphScheduler)
	if err != nil {
		log.Fatalf(ctx, "init service error : %v.", err)
		os.Exit(-1)
	}

	app.Run()
}

func getConfig() (*service.Option, error) {
	args, err := parseLaunchArgs(os.Args[1:])
	if err != nil {
		return nil, err
	}

	configPath, err := getConfigPath(args)
	if err != nil {
		return nil, err
	}

	config, err := parseConfigFile(configPath)
	if err != nil {
		return nil, err
	}

	if err := filterEnabledGraphs(config, args.EnabledGraphs); err != nil {
		return nil, err
	}

	if err := validConfig(*config); err != nil {
		return nil, err
	}

	if err := updatePortsFromArgs(config, args); err != nil {
		return nil, err
	}

	return config, nil
}

type launchArgs struct {
	Positionals   []string
	EnabledGraphs string
}

func parseLaunchArgs(args []string) (launchArgs, error) {
	parsed := launchArgs{
		Positionals: make([]string, 0, len(args)),
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-graph" || arg == "--graph":
			if i+1 >= len(args) {
				return launchArgs{}, fmt.Errorf("%s requires a value", arg)
			}
			i++
			parsed.EnabledGraphs = args[i]
		case strings.HasPrefix(arg, "-graph="):
			parsed.EnabledGraphs = strings.TrimPrefix(arg, "-graph=")
		case strings.HasPrefix(arg, "--graph="):
			parsed.EnabledGraphs = strings.TrimPrefix(arg, "--graph=")
		case strings.HasPrefix(arg, "-"):
			return launchArgs{}, fmt.Errorf("unknown launch option: %s", arg)
		default:
			parsed.Positionals = append(parsed.Positionals, arg)
		}
	}

	return parsed, nil
}

func filterEnabledGraphs(config *service.Option, enabledGraphs string) error {
	if enabledGraphs == "" {
		return nil
	}

	enabled := make(map[string]struct{})
	for _, graph := range strings.Split(enabledGraphs, ",") {
		graph = strings.TrimSpace(graph)
		if graph == "" {
			continue
		}
		enabled[graph] = struct{}{}
	}
	if len(enabled) == 0 {
		return nil
	}

	graphs := make([]service.Graph, 0, len(config.Graphs))
	for _, graph := range config.Graphs {
		if _, ok := enabled[graph.Scene]; ok {
			graphs = append(graphs, graph)
			delete(enabled, graph.Scene)
		}
	}
	if len(enabled) > 0 {
		missing := make([]string, 0, len(enabled))
		for graph := range enabled {
			missing = append(missing, graph)
		}
		sort.Strings(missing)
		return fmt.Errorf("-graph contains undefined graph scenes: %s", strings.Join(missing, ","))
	}

	config.Graphs = graphs
	return nil
}

func getConfigPath(args launchArgs) (string, error) {
	if len(args.Positionals) > 0 {
		return args.Positionals[0], nil
	}

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		return "", errors.New("未指定配置文件路径")
	}
	return configPath, nil
}

func parseConfigFile(configPath string) (*service.Option, error) {
	v := viper.New()
	v.SetConfigFile(configPath)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件失败 %s: %w", configPath, err)
	}

	config := &service.Option{}
	if err := v.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败 %s: %w", configPath, err)
	}

	return config, nil
}

func updatePortsFromArgs(config *service.Option, args launchArgs) error {
	if len(args.Positionals) < 3 {
		return nil
	}

	checkHealthPort, servicePort := args.Positionals[1], args.Positionals[2]

	checkHealthInt, err := strconv.ParseInt(checkHealthPort, 10, 64)
	if err != nil {
		return fmt.Errorf("解析健康检查端口失败: %w", err)
	}

	servicePortInt, err := strconv.ParseInt(servicePort, 10, 64)
	if err != nil {
		return fmt.Errorf("解析服务端口失败: %w", err)
	}

	config.Service.Port.HTTP = checkHealthInt
	config.Service.Port.Grpc = servicePortInt
	config.Service.Port.Thrift = servicePortInt

	return nil
}

func validConfig(config service.Option) error {
	var serviceErr = errors.New("service invalid config")

	if config.Name == "" {
		return errors.Join(serviceErr, fmt.Errorf("服务名不能为空"))
	}
	if config.Driver == "" {
		return errors.Join(serviceErr, fmt.Errorf("服务注册驱动不能为空"))
	}
	if config.Service.Port.Grpc == 0 && config.Service.Port.Thrift == 0 {
		return errors.Join(serviceErr, fmt.Errorf("grpc端口不能为空"))
	}
	if config.Service.Port.HTTP == 0 {
		return errors.Join(serviceErr, fmt.Errorf("http端口不能为空"))
	}
	if len(config.Graphs) == 0 {
		return errors.Join(serviceErr, fmt.Errorf("服务调度图配置不能为空"))
	}

	for _, graph := range config.Graphs {
		if graph.Scene == "" {
			return errors.Join(serviceErr, fmt.Errorf("服务调度图场景不能为空"))
		}
		if graph.Path == "" {
			return errors.Join(serviceErr, fmt.Errorf("服务调度图路径不能为空"))
		}
		if graph.ResponseLogic == "" {
			return errors.Join(serviceErr, fmt.Errorf("服务调度图响应逻辑不能为空"))
		}
	}

	return nil
}
