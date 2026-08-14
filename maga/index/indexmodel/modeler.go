package indexmodel

import (
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
)

type IndexDataChanger interface {
	GetCP(contentKey string) []*indexmodel.CPData
	GetContentKeys() []string

	ApplyCPData(data *indexmodel.CPData) bool
	ApplyAllCPData(data []*indexmodel.CPData) bool
}
