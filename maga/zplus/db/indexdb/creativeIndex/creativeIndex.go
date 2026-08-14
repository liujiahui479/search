package creativeindex

import (
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/mapIndex/shardedMap"
	snapshotindex "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/snapshotIndex"
)

const defaultSnapshotInterval = 30 * time.Second

type CreativeIndexData struct {
	data mapIndex.SafeMap[int64, *indexmodel.CPData]

	useSnapshot bool

	snapshotIndex *snapshotindex.SnapshotIndexData[int64, *indexmodel.CPData]
}

func NewCreativeIndex(useSnapshot bool, snapshotInterval time.Duration) *CreativeIndexData {
	c := &CreativeIndexData{
		data: shardedMap.New[int64, *indexmodel.CPData](64),
	}

	if useSnapshot {
		c.useSnapshot = useSnapshot

		if snapshotInterval <= 0 {
			snapshotInterval = defaultSnapshotInterval
		}
		c.snapshotIndex = snapshotindex.NewSnapshotIndexData(
			func() map[int64]*indexmodel.CPData {
				return c.data.GetAll()
			},
			snapshotInterval,
		)
	} else {
		c.snapshotIndex = nil
	}

	return c
}

func (c *CreativeIndexData) getSnapshot() map[int64]*indexmodel.CPData {
	return c.snapshotIndex.Get()
}

func (c *CreativeIndexData) Get(creativeID int64) *indexmodel.CPData {
	if c.useSnapshot {
		snapshot := c.getSnapshot()
		return snapshot[creativeID]
	}
	return c.data.Get(creativeID)
}

func (c *CreativeIndexData) Set(creativeID int64, cpData *indexmodel.CPData) {
	c.data.Set(creativeID, cpData)
	if c.useSnapshot {
		c.snapshotIndex.MarkDirty()
	}
}

func (c *CreativeIndexData) GetAll() map[int64]*indexmodel.CPData {
	if c.useSnapshot {
		return c.getSnapshot()
	}
	return c.data.GetAll()
}

func (c *CreativeIndexData) UpdateAll(data map[int64]*indexmodel.CPData) {
	c.data.UpdateAll(data)
	if c.useSnapshot {
		c.snapshotIndex.MarkDirty()
	}
}

func (c *CreativeIndexData) Del(creativeID int64) {
	c.data.Delete(creativeID)
	if c.useSnapshot {
		c.snapshotIndex.MarkDirty()
	}
}
