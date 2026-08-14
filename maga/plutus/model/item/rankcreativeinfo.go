package item

type RankCreativeInfo struct {
	Type           int64
	Content        string
	HistoryCtr     float64
	MemberCoreTerm string
}

type RankFactors struct {
	SupportECPM       float64
	SupportCost       float64
	Bidcoefficient    float64
	ZMDiscount        float64
	Retention         float64
	MobileCoefficient float64
	NewInstallECPM    float64
	RankECPM          float64
}
