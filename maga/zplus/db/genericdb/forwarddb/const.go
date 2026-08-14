package forwarddb

const (
	sscanCount   = 1000
	pageSize     = 1000
	maxDataCount = 50000
)

const (
	indexForwardPrefix = "index:forward:"
)

const (
	weekDayCoefficient   = 100
	hourNumPerDay        = 24
	syncIntervalSeconds  = 180
	syncRandSeconds      = 120
	maxProcessingCount   = 50000
	maxDynamicTitleCount = 50
)

//nolint:gochecknoglobals
var busPDomains = []string{"taobao.com", "jd.com", "yangkeduo.com", "pinduoduo.com", "smallfighter.com"}

const (
	wechatPDomain = "qq.com"
)

const (
	answerType   string = "answer"
	postType     string = "post"
	questionType string = "question"
	zVideoType   string = "zvideo"
	pinType      string = "pin"
)

//nolint:gochecknoglobals
var contentTypeMap = map[string]string{
	"1": answerType,
	"2": postType,
	"3": zVideoType,
	"4": pinType,
}
