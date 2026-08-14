package item

func (i *Item) SetRtaIsBidding(bidding bool) {
	if i == nil {
		return
	}
	v := bidding
	i.RtaIsBidding = &v
}

func (i *Item) ShouldDeliverByRta() bool {
	if i.RtaIsBidding == nil {
		return true
	}
	return *i.RtaIsBidding
}
