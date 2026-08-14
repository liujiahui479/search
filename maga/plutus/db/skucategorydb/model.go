package skucategorydb

type dbSkuCategory struct {
	ID       int64 `DB:"id,primary"`
	ParentID int64 `DB:"parent_id"`
}

type Key struct {
	CommodityLibrary int64
	CategoryID       int64
}
