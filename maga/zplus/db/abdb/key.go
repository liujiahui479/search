package abdb

type Key struct {
	ClientID string
	MemberID uint64
}

type AbParam struct {
	Domain  string
	ID      string
	Default string
}

type HyperExpVal struct {
	ExpVal    string
	ValDetail string
}
