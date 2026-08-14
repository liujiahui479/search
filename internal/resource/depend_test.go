package resource

import (
	"fmt"
	"testing"
)

func Test_pluginClickFilter_Filter(t *testing.T) {

	kvs := []KVOption{
		{
			Name:   "questionKV",
			Driver: "ad-engine/maga/adx/db/questiondb.RPCKV",
			BizConfig: map[string]string{
				"cc": "other_config3",
			},
		},
		{
			Name:   "answerKV",
			Driver: "ad-engine/maga/adx/db/answerdb.RPCKV",
			BizConfig: map[string]string{
				"aa": "adxAdZoneKV",
			},
		},
		{
			Name:   "adxAdZoneKV",
			Driver: "ad-engine/maga/adx/db/adxadzonedb.MysqlKV",
			BizConfig: map[string]string{
				"db": "zhihuAdZoneKV",
				"aa": "questionKV",
			},
		},
		{
			Name:   "zhihuAdZoneKV",
			Driver: "ad-engine/maga/adx/db/zhihuadzone.MysqlKV",
			BizConfig: map[string]string{
				"hh": "other_config",
			},
		},
		{
			Name:   "blackContentKV",
			Driver: "ad-engine/maga/adx/db/blackcontentdb.RedisKV",
			BizConfig: map[string]string{
				"bb": "questionKV",
				"kk": "other_config2",
			},
		},
	}

	sorted := SortByDepend(kvs)

	for _, kv := range sorted {
		fmt.Printf("Name: %s, Driver: %s\n", kv.Name, kv.Driver)
	}
}
