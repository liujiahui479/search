package option

type Logic struct {
	UserFeatureKV string

	ContentFeatureBatchKV string

	UserTagKV string

	ContentTagBatchKV string

	LogKV string

	AbKV string

	RecallNum int

	PredictService string

	UserCoreService string

	FollowService string

	VideoService string

	QaService string

	ModelName string

	PredictType int32

	Target map[string]string

	LogPercent int

	Redis string

	ActionType string

	VideoKV string

	OneHourThresh string

	ThreeHourThresh string

	SixHourThresh string

	CostTypeGroup string
}
