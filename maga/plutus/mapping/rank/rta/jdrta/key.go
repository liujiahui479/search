package jdrta

const (
	JDCommodityLibrary = 1
	randCategoryMax    = 1
	JDRtaToken         = "50a757fb331a5f4d"
	JDRtaAppID         = "e5eb7e25f67266258a41fad23de4bfdf"
	JDRtaSecretKey     = "4db3fbafdbc40bcbdb51183e843ac6da"
)

const (
	JDHeaderContentType      = "Content-Type"
	JDHeaderContentTypeValue = "application/x-www-form-urlencoded"
	JDHeaderSignature        = "x-nsem-signature"
)

const (
	JDResponseCodeOK = 1
)

const (
	JDResponseStatusBid    = "0"
	JDResponseStatusNotBid = "1"
)

const skuCategoryLoopExitNum = 10

type JDRTAResponse struct {
	Code    int           `json:"code"`
	Msg     string        `json:"msg,omitempty"`
	Content *JDRTAContent `json:"content,omitempty"`
}

type JDRTAContent struct {
	Status    string       `json:"status"`
	RequestID string       `json:"reqId"`
	Infos     []*JDRTAInfo `json:"rtaInfos,omitempty"`
}

type JDRTAInfo struct {
	SkuIDs []string `json:"skuIds,omitempty"`
	RTAIDs []string `json:"rtaIds,omitempty"`
	Bid    float64  `json:"rtaBid,omitempty"`
}
