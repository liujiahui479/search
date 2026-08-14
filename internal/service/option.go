package service

import (
	"git.in.zhihu.com/ad-engine/tower/internal/resource"
	"time"
)

type Option struct {
	Name   string
	Driver string

	LogLevel uint

	Service  Service
	Graphs   []Graph
	Resource resource.PoolOption
}

type Service struct {
	Name       string
	Target     string
	Port       Port
	SentryPath string
	Timeout    time.Duration `yaml:"Timeout,omitempty"`
}

type Port struct {
	Grpc   int64
	Thrift int64
	HTTP   int64
	Pprof  int64
}

type Graph struct {
	Scene         string
	Path          string
	ResponseLogic string
	TimeOut       time.Duration
}
