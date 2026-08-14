package mutexindex

import (
	"sync"

	im "git.in.zhihu.com/ad-engine/tower/maga/index/indexmodel"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
)

type MutexIndexData struct {
	data  map[string][]*indexmodel.CPData
	mutex sync.RWMutex
}

var _ im.IndexDataChanger = (*MutexIndexData)(nil)

func NewMutexIndexData() *MutexIndexData {
	return &MutexIndexData{
		data: make(map[string][]*indexmodel.CPData),
	}
}

func (i *MutexIndexData) GetCP(contentKey string) []*indexmodel.CPData {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	values := i.data[contentKey]

	if len(values) == 0 {
		return nil
	}

	result := make([]*indexmodel.CPData, 0, len(values))

	for _, data := range values {
		if data.IndexStatus == indexmodel.MsgTypeUpd {
			result = append(result, data)
		}
	}

	return result
}

func (i *MutexIndexData) ApplyCPData(data *indexmodel.CPData) bool {
	i.mutex.Lock()
	defer i.mutex.Unlock()

	contentKey := data.ContentKey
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

	i.data = make(map[string][]*indexmodel.CPData, len(data))

	for _, cp := range data {
		i.data[cp.ContentKey] = append(i.data[cp.ContentKey], cp)
	}

	return true
}

func (i *MutexIndexData) GetContentKeys() []string {
	i.mutex.RLock()
	defer i.mutex.RUnlock()

	activeKeys := make([]string, 0, len(i.data))

	for contentKey, cpSlice := range i.data {

		for _, cpData := range cpSlice {
			if cpData.IndexStatus == indexmodel.MsgTypeUpd {

				activeKeys = append(activeKeys, contentKey)
				break
			}
		}
	}

	return activeKeys
}
