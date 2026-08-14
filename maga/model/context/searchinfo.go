package context

type SearchInfo struct {
	SearchWords   []string
	Query         string
	QueryBertD64  []float64
	QueryBertD128 []float64
	QueryProfile  string
	QueryTerm     string
	MainQueryTerm string
	SearchHashID  string
}
