package contentprod

const (
	ContentProdServiceName = "ContentService"
	ContentProdTargetName  = "content-prod-rpc"

	ContentMediaDetailImageLimit  = 3
	ContentMediaDetailImageOffset = 0

	DefaultPageSize = 100

	SceneCodeFeedRecommend = "FEED_RECOMMEND"
)

const (
	statsdContentProdLess         = "zplus_engine.content.prod.%s.less.count"
	statsdContentProdWrapperNil   = "zplus_engine.content.prod.%s.wrapper_nil.count"
	statsdContentProdUnknownOutID = "zplus_engine.content.prod.%s.unknown_out_id.count"
)
