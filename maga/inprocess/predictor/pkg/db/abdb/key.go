package abdb

type Key struct {
	ClientID string
	MemberID uint64
}

type AbParam struct {
	Domain  string `yaml:"domain"`
	ID      string `yaml:"id"`
	Default string `yaml:"default"`
}
