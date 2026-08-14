package syncmapindex

import (
	"testing"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	md "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

func TestGetCP(t *testing.T) {
	index := NewSyncMapIndexData()

	index.ApplyCPData(&indexmodel.CPData{
		CreativePromotion: md.NewCreativePromotion(&md.Creative{
			Content:    "key1",
			CreativeID: 1,
		}, nil),
		Version:     1,
		IndexStatus: 1,
		ContentKey:  "key1",
		CreativeID:  1,
		UniqueID: model.FrameUniqueID{
			DocType: model.FrameDocTypeAnswer,
			Id:      1,
		},
	})

	result := index.GetCP(model.FrameUniqueID{DocType: model.FrameDocTypeAnswer, Id: 1})
	if len(result) != 1 {
		t.Fatalf("expected 1 result, got %d", len(result))
	}

	if result[0].Creative().CreativeID != 1 || result[0].Creative().Content != "key1" {
		t.Fatal("GetCP returned incorrect data")
	}
}

func TestApplyCPData(t *testing.T) {
	index := NewSyncMapIndexData()

	data := &indexmodel.CPData{
		CreativePromotion: md.NewCreativePromotion(&md.Creative{
			Content:    "key1",
			CreativeID: 1,
		}, nil),
		Version:     1,
		IndexStatus: 1,
		ContentKey:  "key1",
		CreativeID:  1,
		UniqueID: model.FrameUniqueID{
			DocType: model.FrameDocTypeAnswer,
			Id:      1,
		},
	}
	if !index.ApplyCPData(data) {
		t.Fatal("ApplyCPData failed to add new data")
	}

	result := index.GetCP(model.FrameUniqueID{DocType: model.FrameDocTypeAnswer, Id: 1})
	if len(result) != 1 || result[0].Version != 1 {
		t.Fatal("ApplyCPData did not add data correctly")
	}

	data1 := &indexmodel.CPData{
		CreativePromotion: md.NewCreativePromotion(&md.Creative{
			Content:    "key1",
			CreativeID: 1,
		}, nil),
		Version:     2,
		IndexStatus: 1,
		ContentKey:  "key1",
		CreativeID:  1,
		UniqueID: model.FrameUniqueID{
			DocType: model.FrameDocTypeAnswer,
			Id:      1,
		},
	}
	if !index.ApplyCPData(data1) {
		t.Fatal("ApplyCPData failed to update data with higher version")
	}
	result = index.GetCP(model.FrameUniqueID{DocType: model.FrameDocTypeAnswer, Id: 1})
	if len(result) != 1 || result[0].Version != 2 {
		t.Fatal("ApplyCPData did not update data correctly for higher version")
	}

	data2 := &indexmodel.CPData{
		CreativePromotion: md.NewCreativePromotion(&md.Creative{
			Content:    "key1",
			CreativeID: 1,
		}, nil),
		Version:     1,
		IndexStatus: 1,
		ContentKey:  "key1",
		CreativeID:  1,
		UniqueID: model.FrameUniqueID{
			DocType: model.FrameDocTypeAnswer,
			Id:      1,
		},
	}
	if index.ApplyCPData(data2) {
		t.Fatal("ApplyCPData should not update data with lower version")
	}
	result = index.GetCP(model.FrameUniqueID{DocType: model.FrameDocTypeAnswer, Id: 1})
	if len(result) != 1 || result[0].Version != 2 {
		t.Fatal("ApplyCPData incorrectly updated data for lower version")
	}
}

func TestApplyAllCPData(t *testing.T) {
	index := NewSyncMapIndexData()

	data := []*indexmodel.CPData{
		{
			CreativePromotion: md.NewCreativePromotion(&md.Creative{
				Content:    "key1",
				CreativeID: 1,
			}, nil),
			Version:     1,
			IndexStatus: 1,
			ContentKey:  "key1",
			CreativeID:  1,
			UniqueID: model.FrameUniqueID{
				DocType: model.FrameDocTypeAnswer,
				Id:      1,
			},
		},
		{
			CreativePromotion: md.NewCreativePromotion(&md.Creative{
				Content:    "key2",
				CreativeID: 2,
			}, nil),
			Version:     2,
			IndexStatus: 1,
			ContentKey:  "key2",
			CreativeID:  2,
			UniqueID: model.FrameUniqueID{
				DocType: model.FrameDocTypeAnswer,
				Id:      2,
			},
		},
	}

	if !index.ApplyAllCPData(data) {
		t.Fatal("ApplyAllCPData failed")
	}

	result1 := index.GetCP(model.FrameUniqueID{DocType: model.FrameDocTypeAnswer, Id: 1})
	if len(result1) != 1 || result1[0].Creative().CreativeID != 1 {
		t.Fatal("ApplyAllCPData did not correctly load data for key1")
	}

	result2 := index.GetCP(model.FrameUniqueID{DocType: model.FrameDocTypeAnswer, Id: 2})
	if len(result2) != 1 || result2[0].Creative().CreativeID != 2 {
		t.Fatal("ApplyAllCPData did not correctly load data for key2")
	}
}
