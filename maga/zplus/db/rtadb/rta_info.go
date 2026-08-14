package rtadb

import (
	"context"
	"encoding/json"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type ProtocolTyp int

const (
	ProtocolZH  ProtocolTyp = 1
	ProtocolVPH ProtocolTyp = 2
)

type RTAInfo struct {
	Token         string
	RTAProtocol   ProtocolTyp
	QpsRate       int64
	BidURL        string
	AdvertiserIDs string
	BlockRule     string
	RequestFields string
	Status        int

	BlockZone   map[int64]struct{}
	BlockTime   map[int64]struct{}
	ExcludeZone map[int64]struct{}
	Frequency   int64
	Fields      []string

	InvalidRequestAvailable int
}

type blockConfig struct {
	ZoneID                  []int64 `json:"zoneIds"`
	Time                    []int64 `json:"time"`
	Frequency               int64   `json:"frequence"`
	InvalidRequestAvailable int     `json:"invalidRequestAvailable"`
	ExcludeZoneIDs          []int64 `json:"excludeZoneIds"`
}

func (i *RTAInfo) ParseBlockConfig() {
	if i == nil || i.BlockRule == "" {
		return
	}

	bc := &blockConfig{}
	if err := json.Unmarshal([]byte(i.BlockRule), bc); err != nil {
		log.Errorf(context.Background(), "[ParseBlockConfigErr] block rule: %s unmarshal err: %+v", i.BlockRule, err)
		return
	}

	i.Frequency = bc.Frequency
	i.InvalidRequestAvailable = bc.InvalidRequestAvailable

	blockZone := make(map[int64]struct{}, len(bc.ZoneID))
	for _, zoneID := range bc.ZoneID {
		blockZone[zoneID] = struct{}{}
	}
	i.BlockZone = blockZone

	blockTime := make(map[int64]struct{}, len(bc.Time))
	for _, h := range bc.Time {
		blockTime[h] = struct{}{}
	}
	i.BlockTime = blockTime

	excludeZone := make(map[int64]struct{}, len(bc.ExcludeZoneIDs))
	for _, zoneID := range bc.ExcludeZoneIDs {
		excludeZone[zoneID] = struct{}{}
	}
	i.ExcludeZone = excludeZone
}

func (i *RTAInfo) ParseRequestFields() {
	if i == nil || i.RequestFields == "" {
		return
	}

	fields := make([]string, 0)
	if err := json.Unmarshal([]byte(i.RequestFields), &fields); err != nil {
		log.Errorf(context.Background(), "[ParseRequestFieldsErr] req fields: %s unmarshal err: %+v", i.RequestFields, err)
		return
	}
	i.Fields = fields
}
