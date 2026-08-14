package launch

import (
	"fmt"
	"math"
	"strconv"
)

const (
	DefaultLaunchWidth  = 1080
	DefaultLaunchHeight = 1920
	DefaultFeedWidth    = 1200
	DefaultFeedHeight   = 500
	DefaultNextWidth    = 1280
	DefaultNextHeight   = 720
)

type Size struct {
	Width  int64
	Height int64
}

type SizeWrapper struct {
	Value interface{}
	Size  *Size
}

func (s *Size) WHRatio() float64 {
	if s.Height == 0 {
		return 0
	}
	return float64(s.Width) / float64(s.Height)
}

type SizeSelector interface {
	Get(size *Size) interface{}
	GetSize(size *Size) *SizeWrapper
}

type selectorImpl struct {
	objects []*SizeWrapper
}

func NewSizeSelector(objects []*SizeWrapper) SizeSelector {
	return &selectorImpl{objects: objects}
}

func (i *selectorImpl) GetSize(size *Size) *SizeWrapper {
	if len(i.objects) == 0 {
		return nil
	}

	if size == nil {
		size = &Size{}
	}

	if size.Height == 0 {

		if size.Width <= 1080 {
			size = &Size{Width: 1080, Height: 2148}
		} else {
			size = &Size{Width: 1440, Height: 2928}
		}
		for _, obj := range i.objects {
			if obj.Size.Width == size.Width && obj.Size.Height == size.Height {
				return obj
			}
		}
	}

	ratio := size.WHRatio()

	minDiff := float64(1)
	minIndex := 0

	for index, obj := range i.objects {
		if size.Width <= 1080 && obj.Size.Width > 1080 {
			continue
		}

		if size.Width > 1080 && obj.Size.Width <= 1080 {
			continue
		}

		if obj.Size.Height != 0 {
			tmpRatio := obj.Size.WHRatio()
			if math.Abs(tmpRatio-ratio) < minDiff {
				minDiff = math.Abs(tmpRatio - ratio)
				minIndex = index
			}
		}
	}

	return i.objects[minIndex]
}

func (i *selectorImpl) Get(size *Size) interface{} {
	return i.GetSize(size).Value
}

func SizeSelectString(objects []*SizeWrapper, size *Size) (string, error) {
	s := NewSizeSelector(objects)

	return toString(s.Get(size))
}

func SizeSelectInt64(objects []*SizeWrapper, size *Size) (int64, error) {
	s := NewSizeSelector(objects)
	return toInt64(s.Get(size))
}

func toString(value interface{}) (string, error) {
	switch reply := value.(type) {
	case []byte:
		return string(reply), nil
	case string:
		return reply, nil
	case nil:
		return "", nil
	}
	return "", fmt.Errorf("util.cast: unexpected type for String, got type %T", value)
}

func toInt64(value interface{}) (int64, error) {
	switch reply := value.(type) {
	case int64:
		return reply, nil
	case []byte:
		n, err := strconv.ParseInt(string(reply), 10, 64)
		return n, err
	case nil:
		return 0, nil
	}
	return 0, fmt.Errorf("util.cast: unexpected type for Int64, got type %T", value)
}
