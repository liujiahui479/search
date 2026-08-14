package forwarddb

import (
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/duke-git/lancet/v2/slice"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"

	"github.com/mitchellh/mapstructure"
)

type MapCast struct{}

func NewMapCast() *MapCast {
	return &MapCast{}
}

func (m *MapCast) Cast(dst interface{}, fields []string, fieldVals []interface{}) (interface{}, error) {
	if reflect.TypeOf(dst).Kind() == reflect.Ptr {
		dst = m.safeDst(dst)
	}

	structFieldValMap := make(map[string]interface{}, len(fieldVals))
	structElems := reflect.TypeOf(dst).Elem()
	structValues := reflect.ValueOf(dst).Elem()
	for i := 0; i < structElems.NumField(); i++ {
		redisField := m.parseFieldTag(structElems.Field(i))
		index := slices.Index(fields, redisField)
		if index == -1 || index >= len(fieldVals) {
			continue
		}

		parsedVal, err := m.parseFieldValue(fieldVals[index], structValues.Field(i).Interface())
		if err != nil {
			continue
		}
		structFieldValMap[structElems.Field(i).Name] = parsedVal
	}

	for i := 0; i < structElems.NumField(); i++ {
		redisByTagField := m.parseHandleByTag(structElems.Field(i))
		index := slices.Index(fields, redisByTagField)
		if index == -1 || index >= len(fieldVals) {
			continue
		}

		fieldVal := m.handleFieldByOther(fieldVals[index], structElems.Field(i).Name)
		structFieldValMap[structElems.Field(i).Name] = fieldVal
	}

	err := mapstructure.Decode(structFieldValMap, dst)
	return dst, err
}

func (m *MapCast) safeDst(dst interface{}) interface{} {
	typ := reflect.TypeOf(dst)
	val := reflect.ValueOf(dst)
	if val.IsNil() {
		return reflect.New(typ.Elem()).Interface()
	}

	return dst
}

func (m *MapCast) parseFieldTag(structField reflect.StructField) string {
	return structField.Tag.Get("redis")
}

func (m *MapCast) parseHandleByTag(structField reflect.StructField) string {
	return structField.Tag.Get("handleby")
}

func (m *MapCast) parseFieldValue(originVal interface{}, valType interface{}) (interface{}, error) {
	val, ok := originVal.(string)
	if !ok {
		return reflect.New(reflect.TypeOf(valType)).Elem().Interface(), nil
	}

	switch valType.(type) {
	case bool:
		return strconv.ParseBool(val)
	case string:
		return val, nil
	case int:
		return strconv.Atoi(val)
	case int8:
		return strconv.ParseInt(val, 10, 8)
	case int16:
		return strconv.ParseInt(val, 10, 16)
	case int32:
		return strconv.ParseInt(val, 10, 32)
	case int64:
		return strconv.ParseInt(val, 10, 64)
	case uint:
		newVal, err := strconv.Atoi(val)
		return uint(newVal), err
	case uint8:
		return strconv.ParseUint(val, 10, 8)
	case uint16:
		return strconv.ParseUint(val, 10, 16)
	case uint32:
		return strconv.ParseUint(val, 10, 32)
	case uint64:
		return strconv.ParseUint(val, 10, 64)
	case float32:
		return strconv.ParseFloat(val, 32)
	case float64:
		return strconv.ParseFloat(val, 64)
	case []string:
		var r []string
		if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
			return nil, err
		}
		return r, nil
	case []int32:
		var r []int32
		if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
			return nil, err
		}
		return r, nil
	case []int64:
		var r []int64
		if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
			return nil, err
		}
		return r, nil
	case map[string]int:
		var r map[string]int
		if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
			return nil, err
		}
		return r, nil
	case map[int64]struct{}:
		ss, err := m.splitStrToSliceInt64(val, ",")
		if err != nil {
			return nil, err
		}

		r := make(map[int64]struct{}, len(ss))
		for _, s := range ss {
			r[s] = struct{}{}
		}
		return r, nil
	case map[int64]promotion.ZoneBidFactor:
		var bidFactors []promotion.ZoneBidFactor
		if err := json.Unmarshal(byteconv.StringToBytes(val), &bidFactors); err != nil {
			return nil, err
		}

		r := make(map[int64]promotion.ZoneBidFactor, len(bidFactors))
		for _, b := range bidFactors {
			r[b.ZoneID] = b
		}
		return r, nil
	case map[string]map[string][]promotion.AiTitle:
		var r map[string]map[string][]promotion.AiTitle
		if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
			return nil, err
		}
		return r, nil
	case promotion.AreaTarget:
		return m.stringToAreaTarget(val)
	case promotion.Targeting:
		return m.stringToTargeting(val)
	case map[int64]promotion.SearchDynamicTitle:
		return m.stringToSearchDynamicTitle(val)
	case map[int64]promotion.FeedDynamicTitle:
		return m.stringToFeedDynamicTitle(val)
	case []*promotion.MaskKeyword:
		var r []*promotion.MaskKeyword
		if err := json.Unmarshal(byteconv.StringToBytes(val), &r); err != nil {
			return nil, err
		}
		return r, nil
	default:
		return nil, fmt.Errorf("%s", "Type not handled")
	}
}

func (m *MapCast) splitStrToSliceInt64(s, sep string) ([]int64, error) {
	ss := strings.Split(s, sep)
	vals := make([]int64, 0, len(ss))
	for _, tmpStr := range ss {
		val, err := strconv.ParseInt(tmpStr, 10, 64)
		if err != nil {
			return vals, err
		}

		vals = append(vals, val)
	}
	return vals, nil
}

func (m *MapCast) stringToAreaTarget(val string) (promotion.AreaTarget, error) {
	var target promotion.TargetInfo
	var areaTarget promotion.AreaTarget

	if err := json.Unmarshal(byteconv.StringToBytes(val), &target); err != nil {
		return promotion.AreaTarget{}, err
	}
	areaTarget.Area = make(map[string]struct{})
	for _, item := range strings.Split(target.Area, ",") {
		if item != "" {
			areaTarget.Area[item] = struct{}{}
		}
	}
	areaTarget.LiveArea = make(map[string]struct{})
	for _, item := range strings.Split(target.LiveArea, ",") {
		if item != "" {
			areaTarget.LiveArea[item] = struct{}{}
		}
	}
	return areaTarget, nil
}

func (m *MapCast) stringToTargeting(val string) (promotion.Targeting, error) {
	var t promotion.Targeting
	if err := json.Unmarshal(byteconv.StringToBytes(val), &t); err != nil {
		return promotion.Targeting{}, err
	}

	if len(t.Gender) > 0 {
		genderMap := make(map[int64]struct{}, len(t.Gender))
		for _, item := range t.Gender {
			genderMap[item] = struct{}{}
		}
		t.GenderMap = genderMap
	}

	if len(t.Age) > 0 {
		ageMap := make(map[int64]struct{}, len(t.Age))
		for _, item := range t.Age {
			ageMap[item] = struct{}{}
		}
		t.AgeMap = ageMap
	}

	if len(t.OS) > 0 {
		osMap := make(map[int64]struct{}, len(t.OS))
		for _, item := range t.OS {
			osMap[item] = struct{}{}
		}
		t.OSMap = osMap
	}

	if len(t.Interest) > 0 {
		interestMap := make(map[string]struct{}, len(t.Interest))
		for _, item := range t.Interest {
			interestMap[strconv.FormatInt(item, 10)] = struct{}{}
		}
		t.InterestMap = interestMap
	}

	if len(t.Time) > 0 {
		timeMap := make(map[int64]struct{}, len(t.Time)*hourNumPerDay)
		for weekDay, hours := range t.Time {
			for _, hour := range hours {
				timeMap[weekDay*weekDayCoefficient+hour] = struct{}{}
			}
		}
		t.TimeMap = timeMap
	}

	if len(t.OrientationCrowd) > 0 {
		orientationCrowdMap := make(map[string]struct{}, len(t.OrientationCrowd))
		for _, crowd := range t.OrientationCrowd {
			orientationCrowdMap[crowd] = struct{}{}
		}
		t.OrientationCrowdMap = orientationCrowdMap
	}

	if len(t.ExcludeCrowd) > 0 {
		excludeCrowdMap := make(map[string]struct{}, len(t.ExcludeCrowd))
		for _, crowd := range t.ExcludeCrowd {
			excludeCrowdMap[crowd] = struct{}{}
		}
		t.ExcludeCrowdMap = excludeCrowdMap
	}
	return t, nil
}

func (m *MapCast) stringToSearchDynamicTitle(val string) (map[int64]promotion.SearchDynamicTitle, error) {
	if val == "" {
		return map[int64]promotion.SearchDynamicTitle{}, nil
	}

	searchDynamicTitles := make([]promotion.SearchDynamicTitle, 0, maxDynamicTitleCount)
	err := json.Unmarshal([]byte(val), &searchDynamicTitles)
	if err != nil {
		return map[int64]promotion.SearchDynamicTitle{}, err
	}

	searchDts := make(map[int64]promotion.SearchDynamicTitle, maxDynamicTitleCount)
	for _, dt := range searchDynamicTitles {
		searchDts[dt.TitleID] = dt
	}
	return searchDts, nil
}

func (m *MapCast) stringToFeedDynamicTitle(val string) (map[int64]promotion.FeedDynamicTitle, error) {
	if val == "" {
		return map[int64]promotion.FeedDynamicTitle{}, nil
	}

	feedDynamicTitles := make([]promotion.FeedDynamicTitle, 0, maxDynamicTitleCount)
	if err := json.Unmarshal([]byte(val), &feedDynamicTitles); err != nil {
		return map[int64]promotion.FeedDynamicTitle{}, err
	}

	feedDts := make(map[int64]promotion.FeedDynamicTitle, maxDynamicTitleCount)
	for _, fdt := range feedDynamicTitles {
		feedDts[fdt.TitleID] = fdt
	}
	return feedDts, nil
}

func (m *MapCast) handleFieldByOther(needFieldVal interface{}, currentFieldName string) interface{} {
	switch currentFieldName {
	case "ContentPluginType":
		currentPluginDomains, _ := needFieldVal.(string)
		return m.parseContentPluginType(currentPluginDomains)
	case "ContentType":
		oriContentType, _ := needFieldVal.(string)
		return m.convertContentType(oriContentType)
	default:
		return nil
	}
}

func (m *MapCast) parseContentPluginType(contentPluginDomains string) int8 {
	var pluginType int8
	domains := strings.Split(contentPluginDomains, ",")
	if slices.Contains(domains, wechatPDomain) {
		pluginType = promotion.PluginDomainWechat
	} else if insDomains := slice.Intersection(domains, busPDomains); len(insDomains) > 0 {
		pluginType = promotion.PluginDomainBus
	}

	return pluginType
}

func (m *MapCast) convertContentType(oriContentType string) string {
	return contentTypeMap[oriContentType]
}
