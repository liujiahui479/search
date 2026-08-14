package promotion

type CreativePromotion struct {
	creative  *Creative
	promotion *Promotion
}

func NewCreativePromotion(ci *Creative, pi *Promotion) *CreativePromotion {
	return &CreativePromotion{
		creative:  ci,
		promotion: pi,
	}
}

func (cp *CreativePromotion) Creative() *Creative {
	return cp.creative
}

func (cp *CreativePromotion) SetCreative(ci *Creative) {
	cp.creative = ci
}

func (cp *CreativePromotion) Promotion() *Promotion {
	return cp.promotion
}

func (cp *CreativePromotion) SetPromotion(pi *Promotion) {
	cp.promotion = pi
}
