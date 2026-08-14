package adxadzone

type Info struct {
	HTTPTimeout         int64  `json:"http_timeout"`
	SDKOnly             string `json:"sdk_only"`
	SDKBottom           bool   `json:"sdk_bottom"`
	DisableMachineAudit *bool  `json:"disable_machine_audit"`
}

func (i *Info) Timeout() int64 {
	if i == nil {
		return 0
	}
	return i.HTTPTimeout
}
