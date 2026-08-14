package search

import (
	"context"
	"regexp"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/one-rpc-go/thrift-assigner_thrift/assigner_thrift/adzone"

	adxItem "git.in.zhihu.com/ad-engine/tower/maga/adx/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type Highlight struct {
	searchWords []string
	zoneID      int64
	reg         *regexp.Regexp
}

func NewHighLight(ctx context.Context, searchWords []string, query string, zoneID int64) *Highlight {
	if len(searchWords) == 0 && len(query) == 0 {
		return &Highlight{
			searchWords: searchWords,
			zoneID:      zoneID,
		}
	}
	if query != "" {
		searchWords = append(searchWords, query)
	}
	reg, e := regexp.Compile("(?i:" + strings.Join(searchWords, "|") + ")")
	if e != nil {
		log.Errorf(ctx, "highlight error: %v searchWords %v", e, searchWords)
	}
	return &Highlight{
		reg:         reg,
		searchWords: searchWords,
		zoneID:      zoneID,
	}
}

func (r *Highlight) FillSearchWordRed(item *model.FrameItem) {
	if r.zoneID != int64(adzone.AdZoneID_ADZONE_APP_SEARCH_PAGE) || len(r.searchWords) == 0 || r.reg == nil {
		return
	}

	for _, c := range adxItem.AdxItem(item.GetBizItem().Pandora).Creatives {
		if c.Title != nil {
			c.TitleHighLight = &[]string{r.do(*c.Title)}[0]
		}
		if c.Description != nil {
			c.DescriptionHighLight = &[]string{r.do(*c.Description)}[0]
		}
	}
}

func (r *Highlight) do(str string) string {
	return string(r.reg.ReplaceAllFunc([]byte(str), r.replace))
}

func (r *Highlight) replace(src []byte) []byte {
	return []byte("<em>" + string(src) + "</em>")
}
