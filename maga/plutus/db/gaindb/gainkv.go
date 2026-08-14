package gaindb

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/go/base/telemetry/log"
)

const (
	cityCount          = 512
	cityLineFieldCount = 4
	cityCodeFieldIndex = 0
	cityNameFieldIndex = 3
)

const (
	provinceCount          = 64
	provinceLineFieldCount = 3
	provinceCodeFieldIndex = 0
	provinceNameFieldIndex = 2
)

const (
	cityCodeOffset = 10000
)

type GainKV struct {
	CodePath     string `inject:"code"`
	CityPath     string `inject:"city"`
	ProvincePath string `inject:"province"`
	citys        map[int64]string
	provinces    map[int64]string
}

func NewFileKV(codePath, cityPath, provincePath string) *GainKV {
	ret := &GainKV{
		citys:     make(map[int64]string, cityCount),
		provinces: make(map[int64]string, provinceCount),
	}
	ret.initGeo(codePath, cityPath, provincePath)
	return ret
}

func (f *GainKV) InitKV(config map[string]string) (any, error) {
	f.citys = make(map[int64]string, cityCount)
	f.provinces = make(map[int64]string, provinceCount)
	f.initGeo(f.CodePath, f.CityPath, f.ProvincePath)
	return f, nil
}

func (f *GainKV) Get(ctx context.Context, key Key) (string, error) {
	switch key.WordPackageName {
	case CityName:
		return f.city(key.WordPackageKey), nil
	case ProvinceName:
		return f.province(key.WordPackageKey), nil
	case DateName:
		return f.date(key.WordPackageKey), nil
	case MonthName:
		return f.month(key.WordPackageKey), nil
	case WeekName:
		return f.week(key.WordPackageKey), nil
	case GenderName:
		return f.gender(key.WordPackageKey), nil
	case OSName:
		return f.os(key.WordPackageKey), nil
	default:
		return "", fmt.Errorf("does not exist the word package: %s", key.WordPackageName)
	}
}

func (f *GainKV) Set(ctx context.Context, key Key, value string) error {
	panic("implement me")
}

func (f *GainKV) Del(ctx context.Context, key Key) error {
	panic("implement me")
}

func (f *GainKV) initGeo(codePath, cityPath, provincePath string) {
	ctx := context.Background()

	codes, e := f.readCityCodes(codePath)
	if e != nil {
		log.Fatalf(ctx, "read city codes fail, error: %v", e)
	}

	citys, e := f.readCityNames(cityPath)
	if e != nil {
		log.Fatalf(ctx, "read all city names fail, error: %v", e)
	}

	provinces, e := f.readProvinceNames(provincePath)
	if e != nil {
		log.Fatalf(ctx, "read all province names fail, error: %v", e)
	}

	for i := range codes {
		fields := strings.Fields(codes[i])
		switch len(fields) {
		case provinceLineFieldCount:
			f.addProvince(fields[provinceCodeFieldIndex], fields[provinceNameFieldIndex], provinces)
		case cityLineFieldCount:
			f.addCity(fields[cityCodeFieldIndex], fields[cityNameFieldIndex], citys)
		default:
			log.Errorf(ctx, "init geo unknown code info: %s", codes[i])
		}
	}
}

func (f *GainKV) readCityCodes(codePath string) ([]string, error) {

	bytes, e := os.ReadFile(codePath)
	if e != nil {
		return nil, e
	}

	lines := strings.Split(string(bytes), "\n")

	ret := make([]string, 0, len(lines))
	for i := range lines {
		if str := strings.TrimSpace(lines[i]); len(str) > 0 {
			ret = append(ret, str)
		}
	}
	return ret, nil
}

func (f *GainKV) readCityNames(cityPath string) (map[string]struct{}, error) {
	return f.readMap(cityPath)
}

func (f *GainKV) readProvinceNames(provincePath string) (map[string]struct{}, error) {
	return f.readMap(provincePath)
}

func (f *GainKV) readMap(path string) (map[string]struct{}, error) {
	bytes, e := os.ReadFile(path)
	if e != nil {
		return nil, e
	}

	var lines []string
	e = json.Unmarshal(bytes, &lines)
	if e != nil {
		return nil, e
	}

	ret := make(map[string]struct{}, len(lines))
	for _, line := range lines {
		ret[line] = struct{}{}
	}
	return ret, nil
}

func (f *GainKV) addProvince(code string, name string, provinces map[string]struct{}) {
	if code == "" || name == "" {
		return
	}
	if _, ok := provinces[name]; !ok {
		return
	}
	province, _ := strconv.ParseInt(code, 10, 64)
	f.provinces[province] = name
}

func (f *GainKV) addCity(code string, name string, citys map[string]struct{}) {
	if code == "" || name == "" {
		return
	}
	if _, ok := citys[name]; !ok {
		return
	}
	city, _ := strconv.ParseInt(code, 10, 64)
	f.citys[city] = name

	directlyGovernedCity := map[int64]string{
		110000: "北京",
		120000: "天津",
		310000: "上海",
		500000: "重庆",
	}

	if _, ok := directlyGovernedCity[city]; ok {
		f.provinces[city] = name
	}
}

const (
	cityDefaultValue     = "本地"
	provinceDefaultValue = "本地"
	dateDefaultValue     = "今日"
	monthDefaultValue    = "本月"
	weekDefaultValue     = "周末"
	genderDefaultValue   = "本地人"
	osDefaultValue       = "手机用户"
)

const (
	timeZoneName = "beijing"
)

const (
	offset = 8 * 60 * 60
)

const (
	genderFemale = "女士"
	genderMale   = "男士"
)

const (
	osIOS     = "苹果用户"
	osAndroid = "安卓用户"
)

func (f *GainKV) city(code int64) string {
	if value, ok := f.citys[code]; ok && value != "" {
		return value
	}
	return cityDefaultValue
}

func (f *GainKV) province(code int64) string {
	code = code / cityCodeOffset * cityCodeOffset
	if value, ok := f.provinces[code]; ok && value != "" {
		return value
	}
	return provinceDefaultValue
}

func (f *GainKV) date(timestamp int64) string {
	months := []string{"", "1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"}
	days := []string{"", "1日", "2日", "3日", "4日", "5日", "6日", "7日", "8日", "9日", "10日", "11日", "12日", "13日", "14日", "15日", "16日", "17日", "18日", "19日", "20日", "21日", "22日", "23日", "24日", "25日", "26日", "27日", "28日", "29日", "30日", "31日"}

	_, m, day := time.Unix(timestamp, 0).In(time.FixedZone(timeZoneName, offset)).Date()
	month := int(m)
	if month >= 1 && month <= 12 && day >= 1 && day <= 31 {
		return months[month] + days[day]
	}
	return dateDefaultValue
}

func (f *GainKV) month(timestamp int64) string {
	months := []string{"", "1月", "2月", "3月", "4月", "5月", "6月", "7月", "8月", "9月", "10月", "11月", "12月"}
	month := int(time.Unix(timestamp, 0).In(time.FixedZone(timeZoneName, offset)).Month())
	if month >= 1 && month <= 12 {
		return months[month]
	}
	return monthDefaultValue
}

func (f *GainKV) week(timestamp int64) string {
	weeks := []string{"星期天", "星期一", "星期二", "星期三", "星期四", "星期五", "星期六"}
	week := int(time.Unix(timestamp, 0).In(time.FixedZone(timeZoneName, offset)).Weekday())
	if week >= 0 && week <= 6 {
		return weeks[week]
	}
	return weekDefaultValue
}

func (f *GainKV) gender(gender int64) string {
	if gender == modelUser.GenderFemale {
		return genderFemale
	}
	if gender == modelUser.GenderMale {
		return genderMale
	}
	return genderDefaultValue
}

func (f *GainKV) os(platform int64) string {
	if platform == modelContext.PlatformTypeIOS {
		return osIOS
	}
	if platform == modelContext.PlatformTypeAndroid {
		return osAndroid
	}
	return osDefaultValue
}
