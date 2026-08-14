package syncmapindex

import (
	"sync"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	md "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type SyncMapIndexData struct {
	data sync.Map
}

var _ indexmodel.IndexDataChanger = (*SyncMapIndexData)(nil)

func NewSyncMapIndexData() *SyncMapIndexData {
	return &SyncMapIndexData{
		data: sync.Map{},
	}
}

func (i *SyncMapIndexData) Get(id model.FrameUniqueID) []*md.CreativePromotion {

	value, ok := i.data.Load(id)
	if !ok || value == nil {
		return nil
	}

	data, ok := value.([]*indexmodel.CPData)
	if !ok || len(data) == 0 {

		return nil
	}

	result := make([]*md.CreativePromotion, 0, len(data))
	for _, d := range data {
		if d.IndexStatus == indexmodel.MsgTypeUpd {
			result = append(result, d.CreativePromotion)
		}
	}
	return result
}

func (i *SyncMapIndexData) GetCP(contentKey model.FrameUniqueID) []*indexmodel.CPData {

	if value, ok := i.data.Load(contentKey); ok {
		datas, ok := value.([]*indexmodel.CPData)
		if !ok {

			return nil
		}

		result := make([]*indexmodel.CPData, 0, len(datas))
		for _, data := range datas {
			if data.IndexStatus == indexmodel.MsgTypeUpd {
				result = append(result, data)
			}
		}
		return result
	}
	return nil
}

func (i *SyncMapIndexData) ApplyCPData(data *indexmodel.CPData) bool {

	contentKey := data.UniqueID
	oldValue, _ := i.data.LoadOrStore(contentKey, []*indexmodel.CPData{})

	cpSlice, ok := oldValue.([]*indexmodel.CPData)
	if !ok {
		return false
	}

	for idx, cpData := range cpSlice {
		if cpData.CreativeID == data.CreativeID {

			if data.Version > cpData.Version {
				cpSlice[idx] = data
				i.data.Store(contentKey, cpSlice)
				return true
			}
			return false
		}
	}

	cpSlice = append(cpSlice, data)
	i.data.Store(contentKey, cpSlice)
	return true
}

func (i *SyncMapIndexData) ApplyAllCPData(data []*indexmodel.CPData) bool {
	i.data = sync.Map{}

	for _, cp := range data {
		contentKey := cp.UniqueID

		oldValue, _ := i.data.LoadOrStore(contentKey, []*indexmodel.CPData{})
		if cpSlice, ok := oldValue.([]*indexmodel.CPData); ok {

			cpSlice = append(cpSlice, cp)
			i.data.Store(contentKey, cpSlice)
		}
	}

	return true
}

func (i *SyncMapIndexData) GetContentKeys() []string {
	keys := make([]string, 0, 100000)
	i.data.Range(func(key, value any) bool {
		if value == nil {
			return true
		}
		data, ok := value.([]*indexmodel.CPData)
		if !ok {
			return false
		}
		if len(data) == 0 {
			return true
		}
		for _, d := range data {
			if d.IndexStatus == indexmodel.MsgTypeUpd {
				keys = append(keys, d.ContentKey)
				break
			}
		}
		return true
	})
	return keys
}

func (i *SyncMapIndexData) GetAllCPs() map[model.FrameUniqueID][]*md.CreativePromotion {
	result := make(map[model.FrameUniqueID][]*md.CreativePromotion, 100000)
	i.data.Range(func(key, value any) bool {
		if value == nil {
			return true
		}
		data, ok := value.([]*indexmodel.CPData)
		if !ok {
			return true
		}
		for _, d := range data {
			if d.IndexStatus == indexmodel.MsgTypeUpd {
				result[key.(model.FrameUniqueID)] = append(result[key.(model.FrameUniqueID)], d.CreativePromotion)
			}
		}
		return true
	})
	return result
}

func (i *SyncMapIndexData) GetAllCreativeIds() []int64 {
	result := make([]int64, 0, 100000)
	i.data.Range(func(key, value any) bool {
		if value == nil {
			return true
		}
		data, ok := value.([]*indexmodel.CPData)
		if !ok {
			return true
		}
		for _, d := range data {
			if d.IndexStatus == indexmodel.MsgTypeUpd {
				result = append(result, d.CreativeID)
			}
		}
		return true
	})
	return result
}
