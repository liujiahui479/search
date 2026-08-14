package param

import (
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
)

func GetBaseParamByResourceType(resourceType style.Resource) *MixParams {
	v, _ := templates[resourceType]
	return v
}

func GetBaseParamByLogicType(resourceType style.Logic) *MixParams {
	v, _ := logicTemplate[resourceType]
	return v
}

func MergeParam(base *MixParams, templateParam *MixParams) *MixParams {
	if base == nil {
		return templateParam
	}
	if templateParam == nil {
		return base
	}
	if len(templateParam.RequiredParams) > 0 {
		base.RequiredParams = append(base.RequiredParams, templateParam.RequiredParams...)
	}
	if len(templateParam.Options) > 0 {
		base.Options = append(base.Options, templateParam.Options...)
	}
	return base

}

var templates = map[style.Resource]*MixParams{
	style.RPCThrift: &MixParams{
		RequiredParams: []*Param{
			{
				Name:  "target",
				Style: style.String,
			},
		},
		Options: []*Param{
			{
				Name:  "timeout",
				Style: style.Duration,
			},
			{
				Name:  "service",
				Style: style.String,
			},
			{
				Name:  "address",
				Style: style.String,
			},
		},
	},
	style.RPCGRPC: &MixParams{
		RequiredParams: []*Param{
			{
				Name:  "target",
				Style: style.String,
			},
			{
				Name:  "service",
				Style: style.String,
			},
		},
		Options: []*Param{
			{
				Name:  "timeout",
				Style: style.Duration,
			},
			{
				Name:  "address",
				Style: style.String,
			},
		},
	},
	style.HTTP: &MixParams{
		Options: []*Param{
			{
				Name:  "timeout",
				Style: style.Duration,
			},
		},
	},
	style.Redis: &MixParams{
		RequiredParams: []*Param{
			{
				Name:  "discovery_app",
				Style: style.OneTypeAPP,
			},
			{
				Name:  "discovery_name",
				Style: style.OneTypeName,
			},
		},
		Options: []*Param{
			{
				Name:  "read_timeout",
				Style: style.Duration,
			},
			{
				Name:  "write_timeout",
				Style: style.Duration,
			},
		},
	},
	style.Database: &MixParams{
		RequiredParams: []*Param{
			{
				Name:  "discovery_app",
				Style: style.OneTypeAPP,
			},
			{
				Name:  "discovery_name",
				Style: style.OneTypeName,
			},
			{
				Name:  "use_master",
				Style: style.Boolean,
			},
		},
		Options: []*Param{
			{
				Name:        "max_conn",
				Style:       style.Int,
				Description: "最大连接数，默认为CPU核心数的30倍",
			},
			{
				Name:        "max_idle_conn",
				Style:       style.Int,
				Description: "最大空闲连接数，默认为CPU核心数",
			},
			{
				Name:        "conn_lifetime",
				Style:       style.Duration,
				Description: "连接最大存活时间，默认5分钟",
			},
		},
	},
	style.Kafka: &MixParams{
		RequiredParams: []*Param{
			{
				Name:  "topic",
				Style: style.String,
			},
			{
				Name:  "group_id_use_default",
				Style: style.Boolean,
			},
			{
				Name:  "group_id",
				Style: style.String,
			},
		},
	},
	style.KafkaConsumer: &MixParams{
		RequiredParams: []*Param{
			{
				Name:  "topic",
				Style: style.String,
			},
			{
				Name:  "group_id_use_default",
				Style: style.Boolean,
			},
			{
				Name:  "group_id",
				Style: style.String,
			},
		},
	},

	style.KafkaProducer: &MixParams{
		RequiredParams: []*Param{
			{
				Name:  "topic",
				Style: style.String,
			},
		},
	},

	style.KV: &MixParams{
		Options: []*Param{
			{
				Name:  "pageSize",
				Style: style.Int,
			},
		},
	},
}

var logicTemplate = map[style.Logic]*MixParams{
	style.BaseLogic: &MixParams{
		Options: []*Param{
			{
				Name:  "pageSize",
				Style: style.Int,
			},
		},
	},
}
