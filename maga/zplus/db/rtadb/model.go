package rtadb

import (
	"strconv"
	"strings"
)

type row struct {
	Token         string
	QpsRate       int64
	BidURL        string
	AdvertiserIDs string
	BlockRule     string
	RequestFields string
	State         int8
}

func (r *row) toRtaInfo(protocolMap map[string]ProtocolTyp) *RTAInfo {
	info := &RTAInfo{
		Token:         r.Token,
		QpsRate:       r.QpsRate,
		BidURL:        r.BidURL,
		AdvertiserIDs: r.AdvertiserIDs,
		BlockRule:     r.BlockRule,
		RequestFields: r.RequestFields,
		Status:        int(r.State),
	}
	if p, ok := protocolMap[r.Token]; ok {
		info.RTAProtocol = p
	}
	info.ParseBlockConfig()
	info.ParseRequestFields()

	return info
}

func (r *row) parseAdvertiserIDs(advertiserIDs string) []int64 {
	parts := strings.Split(advertiserIDs, ",")
	ids := make([]int64, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			continue
		}
		ids = append(ids, id)
	}
	return ids
}
