package promotion

func GetLocationProvinceCode(locationCode string) string {
	if len(locationCode) > 2 {
		return locationCode[:2] + "0000"
	}
	return ""
}

func ContainCity(location map[string]struct{}, city string) bool {
	if _, ok := location[city]; ok {
		return true
	}

	province := city[:2] + "0000"
	if _, ok := location[province]; ok {
		return true
	}

	return false
}
