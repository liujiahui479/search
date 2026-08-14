package hashmapindex

import (
	im "git.in.zhihu.com/ad-engine/tower/maga/index/indexmodel"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"

	"github.com/cornelk/hashmap"
)

type HashMapIndexData struct {
	data *hashmap.Map[string, []*indexmodel.CPData]
}

var _ im.IndexDataChanger = (*HashMapIndexData)(nil)

func NewHashMapIndexData() *HashMapIndexData {
	return &HashMapIndexData{
		data: hashmap.New[string, []*indexmodel.CPData](),
	}
}

func (i *HashMapIndexData) GetCP(contentKey string) []*indexmodel.CPData {

	if value, ok := i.data.Get(contentKey); ok {
		datas := value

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

func (i *HashMapIndexData) ApplyCPData(data *indexmodel.CPData) bool {

	contentKey := data.ContentKey
	oldValue, _ := i.data.GetOrInsert(contentKey, []*indexmodel.CPData{})

	cpSlice := oldValue

	for idx, cpData := range cpSlice {
		if cpData.CreativeID == data.CreativeID {

			if data.Version > cpData.Version {
				cpSlice[idx] = data
				i.data.Set(contentKey, cpSlice)
				return true
			}
			return false
		}
	}

	cpSlice = append(cpSlice, data)
	i.data.Set(contentKey, cpSlice)
	return true
}

func (i *HashMapIndexData) ApplyAllCPData(data []*indexmodel.CPData) bool {

	for _, cp := range data {
		contentKey := cp.ContentKey

		oldValue, _ := i.data.GetOrInsert(contentKey, []*indexmodel.CPData{})
		cpSlice := oldValue

		cpSlice = append(cpSlice, cp)
		i.data.Set(contentKey, cpSlice)
	}

	return true
}

func (i *HashMapIndexData) GetContentKeys() []string {
	return nil
}
