package mysql

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/mysql"
)

type Mysql struct{}

func (m *Mysql) GenerateResource(name string, config map[string]string) (any, error) {
	var ok bool
	var discoverName, discoverApp string
	var useMaster string

	if useMaster, ok = config["use_master"]; !ok {
		return nil, fmt.Errorf("mysql: %v use_master is required", name)
	}

	if discoverName, ok = config["discovery_name"]; !ok {
		return nil, fmt.Errorf("mysql: %v discoverName is required", name)
	}
	if discoverApp, ok = config["discovery_app"]; !ok {
		return nil, fmt.Errorf("mysql: %v discoverApp is required", name)
	}

	opt := &mysql.Options{}
	if maxConn, ok := config["max_conn"]; ok {
		maxConn, err := strconv.ParseInt(maxConn, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("mysql: max_conn parse err %v", err)
		}
		opt.MaxOpenConns = int(maxConn)
	}

	if maxIdleConn, ok := config["max_idle_conn"]; ok {
		maxIdleConn, err := strconv.ParseInt(maxIdleConn, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("mysql: max_idle_conn parse err %v", err)
		}
		opt.MaxIdleConns = int(maxIdleConn)
	}

	if lifetime, ok := config["conn_lifetime"]; ok {
		cutSuffix, _ := strings.CutSuffix(lifetime, "ms")
		lifetimeMs, err := strconv.ParseInt(cutSuffix, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("mysql: conn_lifetime parse err %v", err)
		}
		opt.ConnMaxLifetime = time.Duration(lifetimeMs) * time.Millisecond
	}

	pool, err := mysql.DiscoveryDependentWithOptions(discoverApp, discoverName, opt)
	if err != nil {
		return nil, fmt.Errorf("discovery database: %w", err)
	}
	useMasterBool, err := strconv.ParseBool(useMaster)
	if err != nil {
		return nil, err
	}
	if useMasterBool {
		return pool.Master(), nil
	}
	return pool.Slave(), nil
}
