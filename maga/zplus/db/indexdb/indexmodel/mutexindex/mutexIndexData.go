package mutexindex

import (
	"sync"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	md "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

type MutexIndexData struct {
	data  map[model.FrameUniqueID][]*indexmodel.CPData
	mutex sync.RWMutex
}

var _ indexmodel.IndexDataChanger = (*MutexIndexData)(nil)

func NewMutexIndexData() *MutexIndexData {
	return &MutexIndexData{
		data: make(map[model.FrameUniqueID][]*indexmodel.CPData),
	}
}

func (i *MutexIndexData) Get(id model.FrameUniqueID) []*md.CreativePromotion {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	values := i.data[id]
	if len(values) == 0 {
		return nil
	}

	result := make([]*md.CreativePromotion, 0, len(values))
	for _, data := range values {
		if data.IndexStatus == indexmodel.MsgTypeUpd {
			result = append(result, data.CreativePromotion)
		}
	}
	return result
}

func (i *MutexIndexData) GetCP(id model.FrameUniqueID) []*indexmodel.CPData {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	result := make([]*indexmodel.CPData, 0, len(i.data[id]))

	for _, data := range i.data[id] {
		if data.IndexStatus == indexmodel.MsgTypeUpd {
			result = append(result, data)
		}
	}

	return result
}

func (i *MutexIndexData) ApplyCPData(data *indexmodel.CPData) bool {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	contentKey := data.UniqueID
	cpSlice, exists := i.data[contentKey]
	if !exists {

		i.data[contentKey] = []*indexmodel.CPData{data}
		return true
	}

	for idx, cpData := range cpSlice {
		if cpData.CreativeID == data.CreativeID {

			if data.Version > cpData.Version {

				cpSlice[idx] = data
				return true
			}

			return false
		}
	}

	i.data[contentKey] = append(cpSlice, data)
	return true
}

func (i *MutexIndexData) ApplyAllCPData(data []*indexmodel.CPData) bool {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	newData := make(map[model.FrameUniqueID][]*indexmodel.CPData, len(data))

	for _, cp := range data {
		newData[cp.UniqueID] = append(newData[cp.UniqueID], cp)
	}

	i.data = newData
	return true
}

func (i *MutexIndexData) GetContentKeys() []string {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	activeKeys := make([]string, 0, len(i.data))

	for _, cpSlice := range i.data {

		for _, cpData := range cpSlice {
			if cpData.IndexStatus == indexmodel.MsgTypeUpd {

				activeKeys = append(activeKeys, cpData.ContentKey)
				break
			}
		}
	}

	return activeKeys
}

func (i *MutexIndexData) GetAllCPs() map[model.FrameUniqueID][]*md.CreativePromotion {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	result := make(map[model.FrameUniqueID][]*md.CreativePromotion, len(i.data))
	for contentKey, cpSlice := range i.data {
		for _, cpData := range cpSlice {
			if cpData.IndexStatus == indexmodel.MsgTypeUpd {
				result[contentKey] = append(result[contentKey], cpData.CreativePromotion)
			}
		}
	}

	return result
}

func (i *MutexIndexData) GetAllCreativeIds() []int64 {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	result := make([]int64, 0, len(i.data))
	for _, cpSlice := range i.data {
		for _, cpData := range cpSlice {
			if cpData.IndexStatus == indexmodel.MsgTypeUpd {
				result = append(result, cpData.CreativeID)
			}
		}
	}
	return result
}
