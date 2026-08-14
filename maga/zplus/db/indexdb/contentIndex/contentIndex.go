package contentindex

import (
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/mutexMap"
	snapshotindex "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/snapshotIndex"
	md "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

const defaultSnapshotInterval = 30 * time.Second

type ContentIndexData struct {
	data mapIndex.SafeMap[model.FrameUniqueID, []*indexmodel.CPData]

	useSnapshot bool

	snapshotIndex *snapshotindex.SnapshotIndexData[model.FrameUniqueID, []*md.CreativePromotion]
}

var _ indexmodel.IndexDataChanger = (*ContentIndexData)(nil)

func NewContentIndex(useSnapshot bool, snapshotInterval time.Duration) *ContentIndexData {
	c := &ContentIndexData{
		data: mutexMap.New[model.FrameUniqueID, []*indexmodel.CPData](),
	}

	if useSnapshot {
		c.useSnapshot = useSnapshot

		if snapshotInterval <= 0 {
			snapshotInterval = defaultSnapshotInterval
		}
		c.snapshotIndex = snapshotindex.NewSnapshotIndexData(
			func() map[model.FrameUniqueID][]*md.CreativePromotion {
				result := make(map[model.FrameUniqueID][]*md.CreativePromotion, c.data.Size())
				c.data.Range(func(key model.FrameUniqueID, value []*indexmodel.CPData) bool {
					for _, cpData := range value {
						if cpData.IndexStatus == indexmodel.MsgTypeUpd {
							result[key] = append(result[key], cpData.CreativePromotion)
						}
					}
					return true
				})
				return result
			},
			defaultSnapshotInterval,
		)
	} else {
		c.snapshotIndex = nil
	}

	return c
}

func (c *ContentIndexData) getSnapshot() map[model.FrameUniqueID][]*md.CreativePromotion {
	return c.snapshotIndex.Get()
}

func (c *ContentIndexData) Get(id model.FrameUniqueID) []*md.CreativePromotion {
	if c.useSnapshot {
		snapshot := c.getSnapshot()
		return snapshot[id]
	} else {
		var cpDatas []*indexmodel.CPData
		cpDatas = c.data.Get(id)
		if len(cpDatas) == 0 {
			return nil
		}
		result := make([]*md.CreativePromotion, 0, len(cpDatas))
		for _, cpData := range cpDatas {
			if cpData.IndexStatus == indexmodel.MsgTypeUpd {
				result = append(result, cpData.CreativePromotion)
			}
		}
		return result
	}

}

// Deprecated:废弃 请使用 Get 方法

func (c *ContentIndexData) GetCP(id model.FrameUniqueID) []*indexmodel.CPData {
	var cpDatas []*indexmodel.CPData
	cpDatas = c.data.Get(id)

	if len(cpDatas) == 0 {
		return nil
	}
	result := make([]*indexmodel.CPData, 0, len(cpDatas))
	for _, cpData := range cpDatas {
		if cpData.IndexStatus == indexmodel.MsgTypeUpd {
			result = append(result, cpData)
		}
	}
	return result
}

func (c *ContentIndexData) GetContentKeys() []string {
	var activeKeys []string
	if c.useSnapshot {
		snapshot := c.getSnapshot()
		activeKeys = make([]string, 0, len(snapshot))
		for _, cpSlice := range snapshot {
			if len(cpSlice) > 0 {
				activeKeys = append(activeKeys, cpSlice[0].Creative().Content)
			}
		}
	} else {
		activeKeys = make([]string, 0, c.data.Size())
		c.data.Range(func(key model.FrameUniqueID, value []*indexmodel.CPData) bool {
			for _, cpData := range value {
				if cpData.IndexStatus == indexmodel.MsgTypeUpd {
					activeKeys = append(activeKeys, cpData.ContentKey)
					break
				}
			}
			return true
		})
	}

	return activeKeys
}

func (c *ContentIndexData) GetAllCPs() map[model.FrameUniqueID][]*md.CreativePromotion {
	var result map[model.FrameUniqueID][]*md.CreativePromotion

	if c.useSnapshot {
		return c.getSnapshot()
	} else {
		result = make(map[model.FrameUniqueID][]*md.CreativePromotion, c.data.Size())
		c.data.Range(func(key model.FrameUniqueID, value []*indexmodel.CPData) bool {
			for _, cpData := range value {
				if cpData.IndexStatus == indexmodel.MsgTypeUpd {
					result[key] = append(result[key], cpData.CreativePromotion)
				}
			}
			return true
		})
	}

	return result
}

// Deprecated:废弃
func (c *ContentIndexData) GetAllCreativeIds() []int64 {
	var result []int64

	if c.useSnapshot {
		snapshot := c.getSnapshot()
		for _, cpSlice := range snapshot {
			for _, cpData := range cpSlice {
				result = append(result, cpData.Creative().CreativeID)
			}
		}
	} else {
		result = make([]int64, 0, c.data.Size())
		c.data.Range(func(key model.FrameUniqueID, value []*indexmodel.CPData) bool {
			for _, cpData := range value {
				if cpData.IndexStatus == indexmodel.MsgTypeUpd {
					result = append(result, cpData.CreativeID)
				}
			}
			return true
		})
	}

	return result
}

func (c *ContentIndexData) ApplyCPData(cp *indexmodel.CPData) bool {
	if cp == nil {
		return false
	}

	contentKey := cp.UniqueID
	cpSlice, exists := c.data.GetWithExists(contentKey)
	if !exists {

		c.data.Set(contentKey, []*indexmodel.CPData{cp})
		if c.useSnapshot {
			c.snapshotIndex.MarkDirty()
		}
		return true
	}

	newSlice := make([]*indexmodel.CPData, len(cpSlice))
	copy(newSlice, cpSlice)

	for idx, cpData := range newSlice {
		if cpData.CreativeID == cp.CreativeID {

			if cp.Version > cpData.Version {

				newSlice[idx] = cp
				c.data.Set(contentKey, newSlice)
				if c.useSnapshot {
					c.snapshotIndex.MarkDirty()
				}
				return true
			}

			return false
		}
	}

	c.data.Set(contentKey, append(newSlice, cp))
	if c.useSnapshot {
		c.snapshotIndex.MarkDirty()
	}

	return true
}

func (c *ContentIndexData) ApplyAllCPData(cps []*indexmodel.CPData) bool {

	newData := make(map[model.FrameUniqueID][]*indexmodel.CPData, len(cps))
	for _, cp := range cps {
		newData[cp.UniqueID] = append(newData[cp.UniqueID], cp)
	}
	c.data.UpdateAll(newData)
	if c.useSnapshot {
		c.snapshotIndex.MarkDirty()
	}

	return true
}
