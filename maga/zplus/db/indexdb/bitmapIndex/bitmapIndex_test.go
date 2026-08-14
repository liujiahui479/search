package bitmapindex

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBitmapIndexData_Add_Conditional(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)

	bitmap, exists := b.GetCondition(100)
	assert.True(t, exists)
	assert.True(t, bitmap.Contains(1))
	assert.Equal(t, uint64(1), bitmap.GetCardinality())

	assert.False(t, b.GetUnconditional().Contains(1))
}

func TestBitmapIndexData_Add_Unconditional(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1)

	assert.True(t, b.GetUnconditional().Contains(1))
	assert.Equal(t, uint64(1), b.GetUnconditional().GetCardinality())
}

func TestBitmapIndexData_Add_MultipleConditions(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100, 200, 300)

	for _, cond := range []int{100, 200, 300} {
		bitmap, exists := b.GetCondition(cond)
		assert.True(t, exists, "condition %d should exist", cond)
		assert.True(t, bitmap.Contains(1), "condition %d should contain id 1", cond)
	}
}

func TestBitmapIndexData_Add_MultipleIDs(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)
	b.Add(2, 100)
	b.Add(3, 100)

	bitmap, exists := b.GetCondition(100)
	assert.True(t, exists)
	assert.True(t, bitmap.Contains(1))
	assert.True(t, bitmap.Contains(2))
	assert.True(t, bitmap.Contains(3))
	assert.Equal(t, uint64(3), bitmap.GetCardinality())
}

func TestBitmapIndexData_Add_DuplicateID(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)
	b.Add(1, 100)

	bitmap, exists := b.GetCondition(100)
	assert.True(t, exists)
	assert.True(t, bitmap.Contains(1))
	assert.Equal(t, uint64(1), bitmap.GetCardinality())
}

func TestBitmapIndexData_Add_DuplicateUnconditional(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1)
	b.Add(1)

	assert.True(t, b.GetUnconditional().Contains(1))
	assert.Equal(t, uint64(1), b.GetUnconditional().GetCardinality())
}

func TestBitmapIndexData_Add_StringCondition(t *testing.T) {
	b := NewBitmapIndexData[string]()

	b.Add(1, "beijing", "shanghai")
	b.Add(2, "beijing")

	beijingBitmap, exists := b.GetCondition("beijing")
	assert.True(t, exists)
	assert.True(t, beijingBitmap.Contains(1))
	assert.True(t, beijingBitmap.Contains(2))
	assert.Equal(t, uint64(2), beijingBitmap.GetCardinality())

	shanghaiBitmap, exists := b.GetCondition("shanghai")
	assert.True(t, exists)
	assert.True(t, shanghaiBitmap.Contains(1))
	assert.Equal(t, uint64(1), shanghaiBitmap.GetCardinality())
}

func TestBitmapIndexData_Remove_FromConditional(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)
	b.Add(2, 100)

	b.Remove(1)

	bitmap, exists := b.GetCondition(100)
	assert.True(t, exists)
	assert.False(t, bitmap.Contains(1))
	assert.True(t, bitmap.Contains(2))
	assert.Equal(t, uint64(1), bitmap.GetCardinality())
}

func TestBitmapIndexData_Remove_FromUnconditional(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1)
	b.Add(2)

	b.Remove(1)

	assert.False(t, b.GetUnconditional().Contains(1))
	assert.True(t, b.GetUnconditional().Contains(2))
	assert.Equal(t, uint64(1), b.GetUnconditional().GetCardinality())
}

func TestBitmapIndexData_Remove_FromMultipleConditions(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)
	b.Add(1, 200)
	b.Add(1, 300)

	b.Remove(1)

	for _, cond := range []int{100, 200, 300} {
		bitmap, exists := b.GetCondition(cond)
		if exists {
			assert.False(t, bitmap.Contains(1), "condition %d should not contain id 1", cond)
		}
	}
}

func TestBitmapIndexData_Remove_NonExistentID(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)

	b.Remove(999)

	bitmap, exists := b.GetCondition(100)
	assert.True(t, exists)
	assert.True(t, bitmap.Contains(1))
}

func TestBitmapIndexData_Remove_FromBothConditionalAndUnconditional(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)
	b.Add(2)

	b.Remove(1)

	bitmap, exists := b.GetCondition(100)
	if exists {
		assert.False(t, bitmap.Contains(1))
	}

	b.Remove(2)

	assert.False(t, b.GetUnconditional().Contains(2))
}

func TestBitmapIndexData_Update_ConditionToCondition(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)

	b.Update(1, 200)

	bitmap100, exists := b.GetCondition(100)
	if exists {
		assert.False(t, bitmap100.Contains(1))
	}

	bitmap200, exists := b.GetCondition(200)
	assert.True(t, exists)
	assert.True(t, bitmap200.Contains(1))
}

func TestBitmapIndexData_Update_ConditionToUnconditional(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)

	b.Update(1)

	bitmap, exists := b.GetCondition(100)
	if exists {
		assert.False(t, bitmap.Contains(1))
	}

	assert.True(t, b.GetUnconditional().Contains(1))
}

func TestBitmapIndexData_Update_UnconditionalToCondition(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1)

	b.Update(1, 100)

	assert.False(t, b.GetUnconditional().Contains(1))

	bitmap, exists := b.GetCondition(100)
	assert.True(t, exists)
	assert.True(t, bitmap.Contains(1))
}

func TestBitmapIndexData_Update_ToMultipleConditions(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)

	b.Update(1, 200, 300)

	bitmap100, exists := b.GetCondition(100)
	if exists {
		assert.False(t, bitmap100.Contains(1))
	}

	bitmap200, exists := b.GetCondition(200)
	assert.True(t, exists)
	assert.True(t, bitmap200.Contains(1))

	bitmap300, exists := b.GetCondition(300)
	assert.True(t, exists)
	assert.True(t, bitmap300.Contains(1))
}

func TestBitmapIndexData_Update_FromMultipleConditions(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100, 200)

	b.Update(1, 300)

	bitmap100, exists := b.GetCondition(100)
	if exists {
		assert.False(t, bitmap100.Contains(1))
	}
	bitmap200, exists := b.GetCondition(200)
	if exists {
		assert.False(t, bitmap200.Contains(1))
	}

	bitmap300, exists := b.GetCondition(300)
	assert.True(t, exists)
	assert.True(t, bitmap300.Contains(1))
}

func TestBitmapIndexData_Update_NonExistentID(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Update(1, 100)

	bitmap, exists := b.GetCondition(100)
	assert.True(t, exists)
	assert.True(t, bitmap.Contains(1))
}

func TestBitmapIndexData_Search(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)
	b.Add(2, 200)
	b.Add(3)

	result := b.Search(100)
	assert.True(t, result.Contains(1))
	assert.True(t, result.Contains(3))
	assert.False(t, result.Contains(2))

	result = b.Search()
	assert.True(t, result.Contains(3))
	assert.Equal(t, uint64(1), result.GetCardinality())
}

func TestBitmapIndexData_Search_MultipleConditions(t *testing.T) {
	b := NewBitmapIndexData[int]()

	b.Add(1, 100)
	b.Add(2, 200)
	b.Add(3, 100, 200)
	b.Add(4)

	result := b.Search(100, 200)
	assert.True(t, result.Contains(1))
	assert.True(t, result.Contains(2))
	assert.True(t, result.Contains(3))
	assert.True(t, result.Contains(4))
}

func TestBitmapIndexData_Integration(t *testing.T) {
	b := NewBitmapIndexData[string]()

	b.Add(1001, "beijing", "male", "age_20_30")
	b.Add(1002, "shanghai", "female")
	b.Add(1003)

	result := b.Search("beijing")
	assert.True(t, result.Contains(1001))
	assert.True(t, result.Contains(1003))
	assert.False(t, result.Contains(1002))

	b.Update(1001, "guangzhou", "female")

	result = b.Search("beijing")
	assert.False(t, result.Contains(1001))
	assert.True(t, result.Contains(1003))

	result = b.Search("guangzhou")
	assert.True(t, result.Contains(1001))
	assert.True(t, result.Contains(1003))

	b.Remove(1002)

	result = b.Search("shanghai")
	assert.False(t, result.Contains(1002))
	assert.True(t, result.Contains(1003))
}
