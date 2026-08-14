package office

const (
	debugIP  = "111.203.244.2"
	debugIP2 = "117.119.103.130"
)

func IsDebugIP(ip string) bool {
	switch ip {
	case debugIP, debugIP2:
		return true
	}
	return false
}

func IsOfficeNetwork(xTrafficSource string) bool {
	return xTrafficSource == "office"
}
