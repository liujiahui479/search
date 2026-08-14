package cvfilter

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

type CVFilterFunc func(*string) bool

func Compare(inter1, inter2 interface{}) (int64, error) {
	v1 := reflect.ValueOf(inter1)
	v2 := reflect.ValueOf(inter2)

	t1 := v1.Type()
	t2 := v2.Type()

	if t1.Kind() != t2.Kind() {
		return 0, fmt.Errorf("different type")
	}

	switch t1.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v1.Int() == v2.Int() {
			return 0, nil
		}

		if v1.Int() > v2.Int() {
			return 1, nil
		}

		return -1, nil
	case reflect.Float32, reflect.Float64:
		if v1.Float() == v2.Float() {
			return 0, nil
		}

		if v1.Float() > v2.Float() {
			return 1, nil
		}

		return -1, nil
	case reflect.String:
		if v1.String() == v2.String() {
			return 0, nil
		}

		if v1.String() > v2.String() {
			return 1, nil
		}

		return -1, nil
	}

	return 0, fmt.Errorf("unsupported type")
}

func CompareVersionNew(currver *string, needver *string) (int64, error) {
	if currver == nil || needver == nil {
		return 0, fmt.Errorf("nil version")
	}
	current := strings.Split(*currver, ".")
	standard := strings.Split(*needver, ".")
	cLen := len(current)
	sLen := len(standard)
	for i := 0; i < cLen && i < sLen; i++ {
		c, ec := strconv.Atoi(current[i])
		s, es := strconv.Atoi(standard[i])
		if ec != nil || es != nil {
			if current[i] != standard[i] {
				return Compare(current[i], standard[i])
			}
		} else if c != s {
			return Compare(c, s)
		}
	}
	if cLen == sLen {
		return 0, nil
	}
	return Compare(cLen, sLen)
}

func CVEqualFilter(requiredVersion string) CVFilterFunc {
	return CVFilterFunc(func(version *string) bool {
		if r, e := CompareVersionNew(version, &requiredVersion); e != nil {
			return false
		} else {
			return r == 0
		}
	})
}

func CVGreatThanFilter(requiredVersion string) CVFilterFunc {
	return CVFilterFunc(func(version *string) bool {
		if r, e := CompareVersionNew(version, &requiredVersion); e != nil {
			return false
		} else {
			return r == 1
		}
	})
}

func CVGreatEqualFilter(requiredVersion string) CVFilterFunc {
	return CVFilterFunc(func(version *string) bool {
		if r, e := CompareVersionNew(version, &requiredVersion); e != nil {
			return false
		} else {
			return r == 1 || r == 0
		}
	})
}

func CVLessThanFilter(requiredVersion string) CVFilterFunc {
	return CVFilterFunc(func(version *string) bool {
		if r, e := CompareVersionNew(version, &requiredVersion); e != nil {
			return false
		} else {
			return r == -1
		}
	})
}

func CVLessEqualFilter(requiredVersion string) CVFilterFunc {
	return CVFilterFunc(func(version *string) bool {
		if r, e := CompareVersionNew(version, &requiredVersion); e != nil {
			return false
		} else {
			return r == -1 || r == 0
		}
	})
}
