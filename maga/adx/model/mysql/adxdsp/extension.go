package adxdsp

type Extension struct {
	SourceStatus int8 `json:"source_status"`
}

func (e *Extension) isSourceStatus() bool {
	if e == nil {
		return false
	}
	return e.SourceStatus == SourceStatusEffective
}
