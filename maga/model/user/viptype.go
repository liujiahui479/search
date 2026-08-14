package user

type VIPType int64

const (
	VIPTypeUnKnown VIPType = 0
	VIPTypeNormal  VIPType = 1
	VIPTypeVIP     VIPType = 2
	VIPTypeSVIP    VIPType = 3
)
