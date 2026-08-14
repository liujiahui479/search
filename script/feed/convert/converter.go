package convert

import (
	"encoding/json"
	"fmt"
)

type ThriftToGrpcConverter struct {
	enumMappings map[string]map[string]int
}

func NewThriftToGrpcConverter() *ThriftToGrpcConverter {
	converter := &ThriftToGrpcConverter{
		enumMappings: make(map[string]map[string]int),
	}

	converter.initEnumMappings()
	return converter
}

func (c *ThriftToGrpcConverter) initEnumMappings() {

	c.enumMappings["platform"] = map[string]int{
		"Unknown":      0,
		"DesktopWeb":   1,
		"TabletWeb":    2,
		"MobileWeb":    3,
		"AndroidPhone": 4,
		"AndroidPad":   5,
		"iPhone":       6,
		"iPad":         7,
		"WechatApp":    8,
		"BaiduApp":     9,
		"DesktopWin":   10,
		"DesktopMac":   11,
		"HarmonyApp":   12,
	}

	c.enumMappings["zone"] = map[string]int{
		"TS6":                     1,
		"ANSWER2":                 2,
		"TS4":                     3,
		"ANSWERBOTTOM":            4,
		"SEARCH":                  5,
		"RELATEDRECOMMEND":        6,
		"QUESTION":                7,
		"ARTICLE":                 8,
		"ZOCA":                    9,
		"BRAND":                   10,
		"Video":                   11,
		"BILLBOARD3":              12,
		"BILLBOARD8":              13,
		"BILLBOARD20":             14,
		"BILLBOARD25":             15,
		"SEARCHFIXED":             16,
		"BILLBOARDHOT":            17,
		"BILLBOARDEVERYONESEEING": 18,
		"ADQUESTION":              19,
		"TSPC":                    20,
		"TSM":                     21,
		"PUSH":                    22,
	}

	c.enumMappings["source"] = map[string]int{
		"TopStory":                      1,
		"TopStorySource":                1,
		"ANSWER":                        2,
		"ANSWERSource":                  2,
		"Ad":                            3,
		"AdSource":                      3,
		"SEARCH":                        4,
		"SearchSource":                  4,
		"ZREC":                          5,
		"ZrecSource":                    5,
		"ZOCA":                          6,
		"ZocaSource":                    6,
		"Question":                      7,
		"QuestionSource":                7,
		"BRAND":                         8,
		"BrandSource":                   8,
		"Billboard":                     9,
		"BillboardSource":               9,
		"BillboardHot":                  10,
		"BillboardHotSource":            10,
		"BillboardEveryoneSeeing":       11,
		"BillboardEveryoneSeeingSource": 11,
		"AdQuestion":                    12,
		"AdQuestionSource":              12,
		"TopStoryPC":                    13,
		"TopStoryPCSource":              13,
		"TopStoryM":                     14,
		"TopStoryMSource":               14,
		"PushSource":                    15,
	}

	c.enumMappings["content_type"] = map[string]int{
		"ANSWER":   1,
		"POST":     2,
		"QUESTION": 3,
		"ZVIDEO":   4,
		"PIN":      5,
	}

	c.enumMappings["next_page_source"] = map[string]int{
		"UNKNOWN":   0,
		"RECOMMEND": 1,
		"FOLLOW":    2,
		"BILLBOARD": 3,
		"VIDEO_TAB": 4,
		"PUSH_LINK": 5,
		"SEARCH":    6,
		"PROFILE":   7,
		"QUESTION":  8,
		"APPLET":    9,
	}

	c.enumMappings["gender"] = map[string]int{
		"Female":        0,
		"Man":           1,
		"UnKnownGender": 2,
	}

	c.enumMappings["msg_code"] = map[string]int{
		"Success": 0,
	}

	c.enumMappings["strategy_name"] = map[string]int{
		"Strategy_0": 0,
		"Strategy_1": 1,
		"Strategy_2": 2,
		"Strategy_3": 3,
		"Strategy_4": 4,
		"Strategy_5": 5,
		"Strategy_6": 6,
		"Strategy_7": 7,
		"Strategy_8": 8,
		"Strategy_9": 9,
	}

	c.enumMappings["search_level"] = map[string]int{
		"FIRST":  1,
		"SECOND": 2,
		"THIRD":  3,
		"FOURTH": 4,
		"FIFTH":  5,
	}

	c.enumMappings["search_recall_type"] = map[string]int{
		"HOT":       0,
		"EMBEDDING": 1,
		"TERM":      2,
		"FESTIVAL":  17,
		"NATURAL":   25,
	}

	c.enumMappings["ocpx_type"] = map[string]int{
		"NONE": 0,
		"OCPC": 1,
	}

	c.enumMappings["content_tag"] = map[string]int{
		"NONE":       0,
		"PRODUCT":    1,
		"EXPERIENCE": 2,
	}
}

func (c *ThriftToGrpcConverter) Convert(thriftJSON string) (string, error) {

	var data interface{}
	if err := json.Unmarshal([]byte(thriftJSON), &data); err != nil {
		return "", fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	converted := c.convertValue(data)

	result, err := json.Marshal(converted)
	if err != nil {
		return "", fmt.Errorf("failed to marshal converted JSON: %w", err)
	}

	return string(result), nil
}

func (c *ThriftToGrpcConverter) convertValue(value interface{}) interface{} {
	switch v := value.(type) {
	case map[string]interface{}:

		result := make(map[string]interface{})
		for key, val := range v {
			convertedKey := c.convertFieldName(key)
			convertedVal := c.convertValue(val)

			if enumMapping, exists := c.enumMappings[convertedKey]; exists {
				if strVal, ok := convertedVal.(string); ok {
					if enumVal, enumExists := enumMapping[strVal]; enumExists {
						convertedVal = enumVal
					}
				}
			}

			result[convertedKey] = convertedVal
		}
		return result

	case []interface{}:

		result := make([]interface{}, len(v))
		for i, item := range v {
			result[i] = c.convertValue(item)
		}
		return result

	default:

		return value
	}
}

func (c *ThriftToGrpcConverter) convertFieldName(fieldName string) string {

	return fieldName
}

func (c *ThriftToGrpcConverter) getEnumFieldNames() []string {
	var fieldNames []string
	for fieldName := range c.enumMappings {
		fieldNames = append(fieldNames, fieldName)
	}
	return fieldNames
}

func (c *ThriftToGrpcConverter) ConvertSpecificFields(data map[string]interface{}, fieldNames ...string) {
	for _, fieldName := range fieldNames {
		if enumMapping, exists := c.enumMappings[fieldName]; exists {
			if val, ok := data[fieldName]; ok {
				if strVal, isString := val.(string); isString {
					if enumVal, enumExists := enumMapping[strVal]; enumExists {
						data[fieldName] = enumVal
					}
				}
			}
		}
	}
}
