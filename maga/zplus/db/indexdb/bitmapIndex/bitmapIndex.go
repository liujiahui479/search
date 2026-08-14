package bitmapindex

import (
	"github.com/RoaringBitmap/roaring"
)

func DumpMap[K comparable, V any](data *map[K]**roaring.Bitmap) *map[K]**roaring.Bitmap {
	var duplication map[K]**roaring.Bitmap
	if data == nil {
		duplication = make(map[K]**roaring.Bitmap)
	} else {
		duplication = make(map[K]**roaring.Bitmap, len(*data))
		for key, val := range *data {

			if val != nil && *val != nil && (*val).GetCardinality() != 0 {
				duplication[key] = val
			}
		}
	}
	return &duplication
}

func DumpBitmap(bitMap *roaring.Bitmap) *roaring.Bitmap {
	duplication := (*roaring.Bitmap)(nil)
	if bitMap == nil {
		duplication = roaring.NewBitmap()
	} else {
		duplication = bitMap.Clone()
	}
	return duplication
}

type BitmapIndexData[V comparable] struct {
	ConditionalIndex *map[V]**roaring.Bitmap

	UnconditionalData *roaring.Bitmap
}

func NewBitmapIndexData[V comparable]() *BitmapIndexData[V] {
	return &BitmapIndexData[V]{
		ConditionalIndex:  DumpMap[V, *roaring.Bitmap](nil),
		UnconditionalData: DumpBitmap(nil),
	}
}

func (b *BitmapIndexData[V]) addToCondition(id uint32, condition ...V) {
	for _, c := range condition {
		if !b.isValueExist(c) {
			data := DumpMap[V, *roaring.Bitmap](b.ConditionalIndex)
			bitMap := roaring.BitmapOf(id)
			(*data)[c] = &bitMap
			b.ConditionalIndex = data
		} else {
			bitMapPos := (*(b.ConditionalIndex))[c]
			if !(*bitMapPos).Contains(id) {
				bitMap := DumpBitmap(*bitMapPos)
				bitMap.Add(id)
				(*bitMapPos) = bitMap
			}
		}
	}
}

func (b *BitmapIndexData[V]) isValueExist(condition V) bool {
	pos, ok := (*(b.ConditionalIndex))[condition]

	return ok && pos != nil
}

func (b *BitmapIndexData[V]) addToUnconditional(id uint32) {
	if !b.UnconditionalData.Contains(id) {
		unconditional := DumpBitmap(b.UnconditionalData)
		unconditional.Add(id)
		b.UnconditionalData = unconditional
	}
}

func (b *BitmapIndexData[V]) Add(id uint32, condition ...V) {
	if len(condition) == 0 {
		b.addToUnconditional(id)
	} else {
		b.addToCondition(id, condition...)
	}
}

func (b *BitmapIndexData[V]) removeFromCondition(id uint32) {
	for _, bitMapPos := range *(b.ConditionalIndex) {
		if bitMapPos != nil && *bitMapPos != nil && (*bitMapPos).Contains(id) {
			bitMap := DumpBitmap(*bitMapPos)
			bitMap.Remove(id)
			(*bitMapPos) = bitMap
		}
	}
}

func (b *BitmapIndexData[V]) removeFromUnconditional(id uint32) {
	if b.UnconditionalData.Contains(id) {
		unconditional := DumpBitmap(b.UnconditionalData)
		unconditional.Remove(id)
		b.UnconditionalData = unconditional
	}
}

func (b *BitmapIndexData[V]) Remove(id uint32) {
	b.removeFromUnconditional(id)
	b.removeFromCondition(id)
}

func (b *BitmapIndexData[V]) Update(id uint32, newCondition ...V) {

	b.Remove(id)

	b.Add(id, newCondition...)
}

func (b *BitmapIndexData[V]) Search(condition ...V) *roaring.Bitmap {
	if len(condition) == 0 {
		return b.GetUnconditional().Clone()
	}
	res := b.SearchFromConditional(condition...)
	res.Or(b.GetUnconditional())
	return res
}

func (b *BitmapIndexData[V]) SearchFromConditional(condition ...V) *roaring.Bitmap {
	res := roaring.NewBitmap()
	for _, c := range condition {
		if r, exists := b.GetCondition(c); exists {
			res.Or(r)
		}
	}
	return res
}

func (b *BitmapIndexData[V]) GetCondition(condition V) (*roaring.Bitmap, bool) {
	if bitMapPos, ok := (*(b.ConditionalIndex))[condition]; ok && bitMapPos != nil && *bitMapPos != nil {
		return *bitMapPos, true
	}
	return nil, false
}

func (b *BitmapIndexData[V]) GetUnconditional() *roaring.Bitmap {
	return b.UnconditionalData
}
