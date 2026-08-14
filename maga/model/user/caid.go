package user

const CaidLen = 2

type CaidInfo struct {
	Version string `json:"version,omitempty"`
	Caid    string `json:"caid,omitempty"`
}

func (c *CaidInfo) String() string {
	if c.Caid == "" && c.Version == "" {
		return ""
	}
	if c != nil {
		if c.Version == "" {
			return c.Caid
		}
		return c.Caid + "_" + c.Version
	}
	return ""
}

func (c *CaidInfo) StringToVersion() string {
	if c != nil {
		return c.Version + "_" + c.Caid
	}
	return ""
}

func CaidsString(caids []*CaidInfo) (caid1, caid2 string) {
	if len(caids) > 0 {
		caid1 = caids[0].String()
	}
	if len(caids) > 1 {
		caid2 = caids[1].String()
	}
	return caid1, caid2
}
