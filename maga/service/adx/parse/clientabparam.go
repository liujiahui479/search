package parse

import (
	"reflect"
	"strings"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

var clientABKey = []string{"ios_ad_cta", "adr_cta", "top_adpar", "top_root_ac", "top_slot_ad_pos", "top_raf", "top_ac_merge"}

func ClientABParamExtension(request *assigner_thrift.Request) string {
	if len(request.GetInfo()) == 0 {
		return request.GetExtension()
	}
	var abParam string
	var ok bool
	if abParam, ok = request.Info["X-Ab-Param"]; !ok {
		abParam, ok = request.Info["x-ab-param"]
	}
	if !ok {
		return request.GetExtension()
	}
	abStrategy := make([]string, 0)
	splits := strings.Split(abParam, ";")
	for _, split := range splits {
		split = strings.TrimSpace(split)
		parts := strings.Split(split, "=")
		if len(parts) == 2 && contain(clientABKey, parts[0]) {
			abStrategy = append(abStrategy, strings.Join(parts, "_"))
		}
	}
	if len(abStrategy) > 0 {
		if extension, err := mergeABStrategy(request.GetExtension(), abStrategy); err == nil {
			return extension
		}
	}
	return request.GetExtension()
}

func mergeABStrategy(extension string, abStrategy []string) (string, error) {
	result := map[string]string{}
	if extension != "" {
		if err := json.Unmarshal(byteconv.StringToBytes(extension), &result); err != nil {
			return "", err
		}
		if v, ok := result["ab_strategy"]; ok {
			abStrategy = append(abStrategy, v)
		}
	}
	result["ab_strategy"] = strings.Join(abStrategy, ",")
	if bytes, err := json.Marshal(result); err == nil {
		return byteconv.BytesToString(bytes), nil
	} else {
		return "", err
	}
}

func contain(target interface{}, obj interface{}) bool {
	targetValue := reflect.ValueOf(target)
	switch reflect.TypeOf(target).Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < targetValue.Len(); i++ {
			if targetValue.Index(i).Interface() == obj {
				return true
			}
		}
	case reflect.Map:
		if targetValue.MapIndex(reflect.ValueOf(obj)).IsValid() {
			return true
		}
	}
	return false
}
