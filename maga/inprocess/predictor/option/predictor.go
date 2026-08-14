package option

type Predictor struct {
	DefaultZagDriver string `yaml:"defaultZagDriver"`

	ZagDriverMapByZoneID map[int32]string `yaml:"zagDriverMapByZoneID"`
}
