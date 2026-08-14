package deliverfrequencydb

import (
	"context"
)

const (
	freqTypeFeed = 2
	freqType26Q2 = 7
	freqTypePC   = 8
)

func (m *MysqlKV) ProductGroupKey(freqType int64) string {
	switch freqType {
	case freqTypeFeed:
		return GroupUnion
	case freqType26Q2:
		return GroupMobile
	case freqTypePC:
		return GroupPC
	}
	return ""
}

func (m *MysqlKV) ProductStrategy(ctx context.Context, productUUID int64, freqType int64) *Strategy {
	groupKey := m.ProductGroupKey(freqType)
	if m == nil || groupKey == "" {
		return nil
	}
	df, err := m.Get(ctx, Key{DeliverFrequencyType: DeliverFrequencyTypeProduct, UID: productUUID})
	if err != nil || df == nil || len(df.Product) == 0 {
		return nil
	}
	return df.Product[groupKey]
}

func (m *MysqlKV) CreativeStrategy(ctx context.Context, creativeID int64) *Strategy {
	if m == nil {
		return nil
	}
	df, err := m.Get(ctx, Key{DeliverFrequencyType: DeliverFrequencyTypeCreative, UID: creativeID})
	if err != nil || df == nil || df.Creative == nil {
		return nil
	}
	return df.Creative
}
