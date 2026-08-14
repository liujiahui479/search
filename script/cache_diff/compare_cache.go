package diff

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/contentcpdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/go/base/telemetry/log"
)

type DiffResult struct {
	ContentKey     model.FrameUniqueID
	CreativeID     string
	FieldName      string
	ContentCPValue interface{}
	IndexValue     interface{}
}

type CacheDiffer struct {
	contentCPKV *contentcpdb.ContentCPKV
	indexLoader *indexdb.IndexLoader
}

func NewCacheDiffer(contentCPKV *contentcpdb.ContentCPKV, indexLoader *indexdb.IndexLoader) *CacheDiffer {
	return &CacheDiffer{
		contentCPKV: contentCPKV,
		indexLoader: indexLoader,
	}
}

func (cd *CacheDiffer) CompareCreativePromotion(contentKey model.FrameUniqueID, cp1, cp2 *promotion.CreativePromotion) []DiffResult {
	var diffs []DiffResult

	if cp1 == nil && cp2 == nil {
		return diffs
	}

	if cp1 == nil || cp2 == nil {
		diffs = append(diffs, DiffResult{
			ContentKey:     contentKey,
			CreativeID:     fmt.Sprintf("%d", getCreativeID(cp1, cp2)),
			FieldName:      "CreativePromotion",
			ContentCPValue: cp1,
			IndexValue:     cp2,
		})
		return diffs
	}

	creativeDiffs := cd.compareCreative(contentKey, cp1.Creative(), cp2.Creative())
	diffs = append(diffs, creativeDiffs...)

	promotionDiffs := cd.comparePromotion(contentKey, cp1.Promotion(), cp2.Promotion())
	diffs = append(diffs, promotionDiffs...)

	return diffs
}

func (cd *CacheDiffer) compareCreative(contentKey model.FrameUniqueID, c1, c2 *promotion.Creative) []DiffResult {
	var diffs []DiffResult

	if c1 == nil && c2 == nil {
		return diffs
	}

	if c1 == nil || c2 == nil {
		diffs = append(diffs, DiffResult{
			ContentKey:     contentKey,
			CreativeID:     fmt.Sprintf("%d", getCreativeIDFromCreative(c1, c2)),
			FieldName:      "Creative",
			ContentCPValue: c1,
			IndexValue:     c2,
		})
		return diffs
	}

	creativeID := c1.CreativeID
	if creativeID == 0 {
		creativeID = c2.CreativeID
	}

	v1 := reflect.ValueOf(*c1)
	v2 := reflect.ValueOf(*c2)
	t := reflect.TypeOf(*c1)

	for i := 0; i < v1.NumField(); i++ {
		field := t.Field(i)
		if field.Name == "ID" || field.Name == "PID" || field.Name == "SimHashID" || field.Name == "TagoreSecondLevels" {
			continue
		}
		val1 := v1.Field(i)
		val2 := v2.Field(i)

		if !reflect.DeepEqual(val1.Interface(), val2.Interface()) {
			diffs = append(diffs, DiffResult{
				ContentKey:     contentKey,
				CreativeID:     fmt.Sprintf("%d", creativeID),
				FieldName:      fmt.Sprintf("Creative.%s", field.Name),
				ContentCPValue: val1.Interface(),
				IndexValue:     val2.Interface(),
			})
		}
	}

	return diffs
}

func (cd *CacheDiffer) comparePromotion(contentKey model.FrameUniqueID, p1, p2 *promotion.Promotion) []DiffResult {
	var diffs []DiffResult

	if p1 == nil && p2 == nil {
		return diffs
	}

	if p1 == nil || p2 == nil {
		diffs = append(diffs, DiffResult{
			ContentKey:     contentKey,
			CreativeID:     fmt.Sprintf("%d", getPromotionID(p1, p2)),
			FieldName:      "Promotion",
			ContentCPValue: p1,
			IndexValue:     p2,
		})
		return diffs
	}

	promotionID := p1.AdID
	if promotionID == 0 {
		promotionID = p2.AdID
	}

	v1 := reflect.ValueOf(*p1)
	v2 := reflect.ValueOf(*p2)
	t := reflect.TypeOf(*p1)

	for i := 0; i < v1.NumField(); i++ {
		field := t.Field(i)
		if field.Name == "ID" || field.Name == "PID" {
			continue
		}
		val1 := v1.Field(i)
		val2 := v2.Field(i)

		if !reflect.DeepEqual(val1.Interface(), val2.Interface()) {
			diffs = append(diffs, DiffResult{
				ContentKey:     contentKey,
				CreativeID:     fmt.Sprintf("%d", promotionID),
				FieldName:      fmt.Sprintf("Promotion.%s", field.Name),
				ContentCPValue: val1.Interface(),
				IndexValue:     val2.Interface(),
			})
		}
	}

	return diffs
}

func (cd *CacheDiffer) CompareCaches(ctx context.Context) ([]DiffResult, error) {
	var allDiffs []DiffResult

	contentCPData := cd.contentCPKV.GetAllCPs()

	for contentKey, contentCPs := range contentCPData {

		indexCPs := cd.indexLoader.Get(contentKey)

		diffs := cd.compareCreativePromotionLists(contentKey, contentCPs, indexCPs)
		allDiffs = append(allDiffs, diffs...)
	}

	return allDiffs, nil
}

func (cd *CacheDiffer) compareCreativePromotionLists(contentKey model.FrameUniqueID, list1, list2 []*promotion.CreativePromotion) []DiffResult {
	var diffs []DiffResult

	map1 := make(map[int64]*promotion.CreativePromotion)
	map2 := make(map[int64]*promotion.CreativePromotion)

	for _, cp := range list1 {
		if cp != nil && cp.Creative() != nil {
			map1[cp.Creative().CreativeID] = cp
		}
	}

	for _, cp := range list2 {
		if cp != nil && cp.Creative() != nil {
			map2[cp.Creative().CreativeID] = cp
		}
	}

	for creativeID, cp1 := range map1 {
		cp2, exists := map2[creativeID]
		if !exists {
			diffs = append(diffs, DiffResult{
				ContentKey:     contentKey,
				CreativeID:     fmt.Sprintf("%d", creativeID),
				FieldName:      "Missing in IndexLoader",
				ContentCPValue: cp1,
				IndexValue:     nil,
			})
		} else {

			cpDiffs := cd.CompareCreativePromotion(contentKey, cp1, cp2)
			diffs = append(diffs, cpDiffs...)
		}
	}

	for creativeID, cp2 := range map2 {
		if _, exists := map1[creativeID]; !exists {
			diffs = append(diffs, DiffResult{
				ContentKey:     contentKey,
				CreativeID:     fmt.Sprintf("%d", creativeID),
				FieldName:      "Missing in ContentCPKV",
				ContentCPValue: nil,
				IndexValue:     cp2,
			})
		}
	}

	return diffs
}

func (cd *CacheDiffer) PrintDiffs(diffs []DiffResult) {
	if len(diffs) == 0 {
		log.Errorf(context.Background(), "没有发现差异")
		return
	}

	log.Errorf(context.Background(), "发现 %d 个差异:\n", len(diffs))
	log.Error(context.Background(), strings.Repeat("-", 100))

	for _, diff := range diffs {
		log.Errorf(context.Background(), "内容Key: %v\n", diff.ContentKey)
		log.Errorf(context.Background(), "CreativeID: %s\n", diff.CreativeID)
		log.Errorf(context.Background(), "字段: %s\n", diff.FieldName)
		log.Errorf(context.Background(), "ContentCPKV值: %v\n", diff.ContentCPValue)
		log.Errorf(context.Background(), "IndexLoader值: %v\n", diff.IndexValue)
		log.Error(context.Background(), strings.Repeat("-", 100))
	}
}

func getCreativeID(cp1, cp2 *promotion.CreativePromotion) int64 {
	if cp1 != nil && cp1.Creative() != nil {
		return cp1.Creative().CreativeID
	}
	if cp2 != nil && cp2.Creative() != nil {
		return cp2.Creative().CreativeID
	}
	return 0
}

func getCreativeIDFromCreative(c1, c2 *promotion.Creative) int64 {
	if c1 != nil {
		return c1.CreativeID
	}
	if c2 != nil {
		return c2.CreativeID
	}
	return 0
}

func getPromotionID(p1, p2 *promotion.Promotion) int64 {
	if p1 != nil {
		return p1.AdID
	}
	if p2 != nil {
		return p2.AdID
	}
	return 0
}

func printHTTPEndpointExample() {
	fmt.Println()
	fmt.Println("HTTP接口示例:")
	fmt.Println("```go")
	fmt.Println("// 在服务的HTTP路由中添加")
	fmt.Println("func (s *SearchService) CompareCacheHandler(c *gin.Context) {")
	fmt.Println("    // 从依赖注入获取实例")
	fmt.Println("    contentCPKV := s.getContentCPKV() // 根据实际获取方式调整")
	fmt.Println("    indexLoader := s.getIndexLoader() // 根据实际获取方式调整")
	fmt.Println("    ")
	fmt.Println("    differ := NewCacheDiffer(contentCPKV, indexLoader)")
	fmt.Println("    diffs, err := differ.CompareCaches(c.Request.Context())")
	fmt.Println("    if err != nil {")
	fmt.Println("        c.JSON(500, gin.H{\"error\": err.Error()})")
	fmt.Println("        return")
	fmt.Println("    }")
	fmt.Println("    ")
	fmt.Println("    // 返回差异统计")
	fmt.Println("    stats := calculateStats(diffs)")
	fmt.Println("    c.JSON(200, gin.H{")
	fmt.Println("        \"total_diffs\": len(diffs),")
	fmt.Println("        \"statistics\": stats,")
	fmt.Println("        \"diffs\": diffs, // 可选：返回详细差异")
	fmt.Println("    })")
	fmt.Println("}")
	fmt.Println("```")
	fmt.Println()
	fmt.Println("调用方式:")
	fmt.Println("GET /admin/compare-cache")
	fmt.Println()
}

func calculateStats(diffs []DiffResult) map[string]interface{} {
	if len(diffs) == 0 {
		return map[string]interface{}{
			"status":  "identical",
			"message": "两个缓存完全一致",
		}
	}

	fieldCounts := make(map[string]int)
	contentKeyCounts := make(map[string]int)
	creativeIDCounts := make(map[string]int)

	for _, diff := range diffs {
		fieldCounts[diff.FieldName]++
		contentKey := fmt.Sprintf("%v:%d", diff.ContentKey.DocType, diff.ContentKey.Id)
		contentKeyCounts[contentKey]++
		creativeIDCounts[diff.CreativeID]++
	}

	return map[string]interface{}{
		"status":                "different",
		"total_diffs":           len(diffs),
		"field_counts":          fieldCounts,
		"affected_content_keys": len(contentKeyCounts),
		"affected_creative_ids": len(creativeIDCounts),
		"top_different_fields":  getTopFields(fieldCounts, 10),
	}
}

func getTopFields(fieldCounts map[string]int, topN int) []map[string]interface{} {
	type fieldCount struct {
		field string
		count int
	}

	var sortedFields []fieldCount
	for field, count := range fieldCounts {
		sortedFields = append(sortedFields, fieldCount{field, count})
	}

	for i := 0; i < len(sortedFields)-1; i++ {
		for j := 0; j < len(sortedFields)-i-1; j++ {
			if sortedFields[j].count < sortedFields[j+1].count {
				sortedFields[j], sortedFields[j+1] = sortedFields[j+1], sortedFields[j]
			}
		}
	}

	displayCount := topN
	if len(sortedFields) < displayCount {
		displayCount = len(sortedFields)
	}

	result := make([]map[string]interface{}, displayCount)
	for i := 0; i < displayCount; i++ {
		result[i] = map[string]interface{}{
			"field": sortedFields[i].field,
			"count": sortedFields[i].count,
		}
	}

	return result
}
