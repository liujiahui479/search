package relationscore

import (
	"fmt"
	"testing"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
)

func TestNewDelDynTitleLogic(t *testing.T) {
	logic := &DelDynTitleLogic{}
	titles := []*zplusItem.Title{
		{
			ID: "5",
			Relation: &zplusItem.Relation{
				CosineRelationScore: 0.5,
			},
		},
		{
			ID: "4",
			Relation: &zplusItem.Relation{
				CosineRelationScore: 0.4,
			},
		},
		{
			ID: "3",
			Relation: &zplusItem.Relation{
				CosineRelationScore: 0.3,
			},
		},
		{
			ID: "2",
			Relation: &zplusItem.Relation{
				CosineRelationScore: 0.2,
			},
		},
		{
			ID: "1",
			Relation: &zplusItem.Relation{
				CosineRelationScore: 0.1,
			},
		},
	}
	result := logic.delTitle(titles, 3)
	jResult, _ := json.Marshal(result)
	fmt.Println(string(jResult))
}
