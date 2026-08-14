package option

type Options struct {
	Redis []Resource[Redis] `yaml:"redis"`

	FeatureService   []Resource[Service] `yaml:"featureService"`
	TagService       []Resource[Service] `yaml:"tagService"`
	PredictService   []Resource[Service] `yaml:"predictService"`
	UserCoreService  []Resource[Service] `yaml:"userCoreService"`
	EmbeddingService []Resource[Service] `yaml:"embeddingService"`
	FollowService    []Resource[Service] `yaml:"followService"`
	VideoService     []Resource[Service] `yaml:"videoService"`
	QaService        []Resource[Service] `yaml:"qaService"`

	UserFeatureKV         []Resource[KV] `yaml:"userFeatureKV"`
	ContentFeatureBatchKV []Resource[KV] `yaml:"contentFeatureBatchKV"`
	ContentTagBatchKV     []Resource[KV] `yaml:"contentTagBatchKV" validate:"dive"`
	UserTagKV             []Resource[KV] `yaml:"userTagKV" validate:"dive"`
	LogKV                 []Resource[KV] `yaml:"logKV" validate:"dive"`
	AbKV                  []Resource[KV] `yaml:"abKV"`
	VideoKV               []Resource[KV] `yaml:"videoKV"`

	ZagDriver []Resource[ZagDriver] `yaml:"zagDriver"`

	Predictor Resource[Predictor] `yaml:"predictor"`
}
