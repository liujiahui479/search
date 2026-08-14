package table

import (
	"git.in.zhihu.com/ad-engine/tower/internal/service"
	"time"
)

type Service struct {
	ID                   int64     `gorm:"primaryKey;not null;comment:'主键ID'" json:"id"`
	ConfigID             int64     `gorm:"type:bigint;index:idx_config;not null;default:0;comment:'配置ID'" json:"config_id"`
	Name                 string    `gorm:"type:varchar(50);column:service_name;not null;comment:'服务名称';default:''" json:"name"`
	Class                string    `gorm:"type:varchar(50);not null;comment:'class';default:''" json:"class"`
	TargetName           string    `gorm:"type:varchar(50);not null;comment:'target_name';default:''" json:"target_name"`
	Description          string    `gorm:"type:varchar(255);column:service_description;not null;comment:'描述';default:''" json:"description"`
	ServiceDiscoveryName string    `gorm:"type:varchar(50);not null;comment:'服务发现名称';default:''" json:"service_discovery_name"`
	Sentry               string    `gorm:"type:varchar(50);not null;comment:'Sentry地址';default:''" json:"sentry"`
	ThriftPort           int       `gorm:"type:int(11);not null;comment:'Thrift端口号';default:0" json:"thrift_port"`
	GrpcPort             int       `gorm:"type:int(11);not null;comment:'Grpc端口号';default:0" json:"grpc_port"`
	HTTPPort             int       `gorm:"type:int(11);not null;comment:'HTTP端口号';default:0" json:"http_port"`
	PprofPort            int       `gorm:"type:int(11);not null;column:pprof_port;comment:'Pprof端口号';default:0" json:"pprof_port"`
	LogLevel             int       `gorm:"type:int(11);not null;comment:'日志级别';default:0" json:"log_level"`
	GFLink               string    `gorm:"type:varchar(255);not null;comment:'Grafana链接';default:''" json:"gf_link"`
	CreatedAt            time.Time `gorm:"comment:'创建时间'" json:"-"`
	UpdatedAt            time.Time `gorm:"comment:'更新时间'" json:"-"`
}

func (*Service) TableName() string {
	return "service"
}

func (r *Service) GenerateServiceConfigFile(graphs []*Graph, appName string) (*service.Option, error) {

	serviceConfig := service.Option{
		Name:     r.Name,
		Driver:   r.Class,
		LogLevel: uint(r.LogLevel),
		Service: service.Service{
			Name:   r.ServiceDiscoveryName,
			Target: r.TargetName,
			Port: service.Port{
				Grpc:   int64(r.GrpcPort),
				Thrift: int64(r.ThriftPort),
				HTTP:   int64(r.HTTPPort),
				Pprof:  int64(r.PprofPort),
			},
			SentryPath: r.Sentry,
		},
	}

	var yamlGraphs []service.Graph
	for _, g := range graphs {
		to, err := time.ParseDuration(g.Graph.Timeout)
		if err != nil && g.Graph.Timeout != "" {
			return nil, err
		}
		yamlGraphs = append(yamlGraphs, service.Graph{
			Scene:         g.Graph.Name,
			Path:          "auto_config/" + appName + "/graphs/" + g.Graph.Name + "/" + g.Graph.Name + ".toml",
			ResponseLogic: g.Graph.EndLogic,
			TimeOut:       to,
		})
	}

	serviceConfig.Graphs = yamlGraphs
	return &serviceConfig, nil
}
