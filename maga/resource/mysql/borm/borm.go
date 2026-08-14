package borm

import (
	"fmt"
	"git.in.zhihu.com/go/borm"
	"strconv"
	"time"
)

type Borm struct{}

func (h *Borm) GenerateResource(name string, config map[string]string) (any, error) {
	app, ok := config["app"]
	if !ok {
		return nil, fmt.Errorf("app is required")
	}
	database, ok := config["database"]
	if !ok {
		return nil, fmt.Errorf("database is required")
	}

	var maxIdleInt int64
	maxIdle, ok := config["max_idle"]
	if ok {
		maxIdleInt, _ = strconv.ParseInt(maxIdle, 10, 64)
	}

	var maxLifeTimeInt int64
	maxLifeTime, ok := config["max_life_time"]
	if ok {
		maxLifeTimeInt, _ = strconv.ParseInt(maxLifeTime, 10, 64)
	}

	var maxOpenConnsInt int64
	maxOpenConns, ok := config["max_open_conns"]
	if ok {
		maxOpenConnsInt, _ = strconv.ParseInt(maxOpenConns, 10, 64)
	}

	mysqlConfig := borm.NewMySQLConfigWithName(
		app,
		database,
		borm.MaxIdle(int(maxIdleInt)),
		borm.MaxLifetime(time.Duration(maxLifeTimeInt)),
		borm.MaxOpen(int(maxOpenConnsInt)),
	)
	borm.Setup(mysqlConfig)
	return borm.New(), nil
}
