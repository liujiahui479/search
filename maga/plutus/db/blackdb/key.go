package blackdb

type Val struct {
	IsExist bool
	UserIDs []int64
}

type dbBlack struct {
	ItemID string `DB:"item_id"`
	Type   int64  `DB:"type"`
}

const (
	blackTypeUser   = 1
	blackTypeMember = 2
)
