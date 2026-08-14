package context

import (
	"fmt"
	"net/url"
	"reflect"
	"strconv"
)

const (
	AdPreviewGlory     int64 = 1
	AdPreviewPlutus    int64 = 2
	AdPreviewLeague    int64 = 3
	AdPreviewDSP       int64 = 4
	AdPreviewZPlus     int64 = 5
	AdPreviewMockTrial int64 = 6
)

const (
	TagOptional = "optional"
	TagDefault  = "url"
	PreviewTag  = "preview"
)

type Preview struct {
	Sign             string `preview:"sign"`
	AdZoneID         int64  `preview:"zone_id"`
	Adid             int64  `preview:"ad_id"`
	CreativeID       int64  `preview:"creative_id"`
	TemplateName     string `preview:"template"`
	ProductID        int64  `preview:"product_id"`
	TargetType       string `preview:"target_type"`
	NewTemplateName  string `preview:"new_template"`
	PreHost          string `preview:"pre_host"`
	SkuID            string `preview:"sku_id"`
	CommodityLibrary int64  `preview:"commodity_library"`
	AdPreview        int64  `preview:"ad_preview"`
	ThPID            int64  `preview:"th_pid"`
	ThZid            string `preview:"th_zid"`
	DealID           int64  `preview:"deal_id"`
	DspID            int64  `preview:"dsp_id"`
	CacheCreativeID  string `preview:"cache_creative_key"`
	QueryDate        string `preview:"query_date"`
	Expired          int64  `preview:"expired"`
	AdxCreativeID    string `preview:"adx_creative_id"`
	Query            string `preview:"q"`
}

type URL struct {
	url string
}

func NewURL(url string) *URL {
	return &URL{
		url: url,
	}
}

func (u *URL) Unmarshal(ptr interface{}, tag string) error {
	if tag == "" {
		tag = PreviewTag
	}
	urlRes, err := url.Parse(u.url)
	if err != nil {
		return err
	}
	queryRes, err := url.ParseQuery(urlRes.RawQuery)
	if err != nil {
		return err
	}
	return u.parse(queryRes, ptr, tag)
}

func (u *URL) parse(req map[string][]string, ptr interface{}, tag string) error {
	v := reflect.ValueOf(ptr).Elem()
	for i := 0; i < v.NumField(); i++ {
		fieldInfo := v.Type().Field(i)
		name := fieldInfo.Tag.Get(tag)
		if value, ok := req[name]; ok {
			if err := u.populate(v.Field(i), value[0]); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
	}
	return nil
}

func (u *URL) populate(v reflect.Value, value string) error {
	switch v.Kind() {
	case reflect.String:
		v.SetString(value)
	case reflect.Int, reflect.Int64:
		i, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return err
		}
		v.SetInt(i)
	case reflect.Bool:
		b, err := strconv.ParseBool(value)
		if err != nil {
			return err
		}
		v.SetBool(b)
	default:
		return fmt.Errorf("unsupported kind %s", v.Type())
	}
	return nil
}
