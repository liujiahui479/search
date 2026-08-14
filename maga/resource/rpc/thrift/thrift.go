package thrift

import (
	"context"
	"fmt"
	"git.in.zhihu.com/go/base/telemetry/log"
	"net"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/tzone"
)

func NewThriftClient(name string, config map[string]string) (*tzone.Client, error) {

	target, ok := config["target"]
	if !ok {
		return nil, fmt.Errorf("%v target is required", name)
	}

	opts := []tzone.Option{tzone.TargetName(target)}
	if timeOut, ok := config["timeout"]; ok {
		if !strings.HasSuffix(timeOut, "ms") {
			timeOut = fmt.Sprintf("%sms", timeOut)
		}
		to, err := time.ParseDuration(timeOut)
		if err != nil {
			return nil, err
		}
		opts = append(opts, tzone.Timeout(to))
	}

	if ip, ok := config["address"]; ok {
		split := strings.Split(ip, ":")
		if len(split) != 2 {
			return nil, fmt.Errorf("rpc:%v ip format error,it must be host:port", name)
		}
		opts = append(opts, tzone.HostPort(split[0], split[1]))
		connectionValidate(split[0], split[1])
	}

	return tzone.NewClient(config["service"], opts...), nil
}

func connectionValidate(ip, port string) {
	NetworkAddr := fmt.Sprintf("%s:%s", ip, port)

	conn, err := net.DialTimeout("tcp", NetworkAddr, 5*time.Second)
	if err != nil {
		log.Errorf(context.Background(), "Error resolving address: %v\n", err)
		log.Fatalf(context.Background(), "无法连接到Thrift服务器 %s。请检查:\n1. 服务器是否已启动?\n2. 主机名和端口 (%s) 是否正确?\n3. 防火墙是否阻止了连接?", NetworkAddr, NetworkAddr)
	}
	defer conn.Close()
}
