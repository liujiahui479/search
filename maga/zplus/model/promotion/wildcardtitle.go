package promotion

type WildcardPositionInfo struct {
	WordPackID int64 `json:"word_pack_id"`
	Index      int   `json:"index"`
}

type WildcardWordPackInfo struct {
	ID          int64
	DefaultWord string
	Typ         int8
	Index       int
	Words       []string
}

type WildcardWordPackInfos []*WildcardWordPackInfo

func (p WildcardWordPackInfos) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

func (p WildcardWordPackInfos) Len() int {
	return len(p)
}

func (p WildcardWordPackInfos) Less(i, j int) bool {
	return p[i].Index > p[j].Index
}

type CreativeWildcardTitleConf struct {
	GlobalID      int64
	Title         string
	WordPackInfos WildcardWordPackInfos
}

type MatchedWildcardTitle struct {
	Key           string
	Title         string
	GlobalID      int64
	SelectedWords []string
}
