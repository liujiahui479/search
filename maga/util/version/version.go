package version

import (
	"strconv"
	"strings"
)

func Compare(currentVersion, standardVeriosn string) bool {
	current := strings.Split(currentVersion, ".")
	standard := strings.Split(standardVeriosn, ".")
	cLen := len(current)
	sLen := len(standard)
	for i := 0; i < cLen && i < sLen; i++ {
		c, ec := strconv.Atoi(current[i])
		s, es := strconv.Atoi(standard[i])
		if ec != nil || es != nil {
			if current[i] != standard[i] {
				return current[i] > standard[i]
			}
		} else if c != s {
			return c > s
		}
	}
	if cLen == sLen {
		return true
	}
	for i := cLen; i < sLen; i++ {
		if value, e := strconv.Atoi(standard[i]); e != nil || value != 0 {
			return false
		}
	}
	return true
}
