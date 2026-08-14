package zonedb

type Zone struct {
	ID              int64
	Status          int64
	CPCBidFloor     float64
	FollowBidFloor  float64
	VoteUpBidFloor  float64
	CommentBidFloor float64
}
