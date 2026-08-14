package deliverproductactiondb

type DeliverActionData struct {
	View    float64 `redis:"view"`
	Click   float64 `redis:"click"`
	Cost    float64 `redis:"cost"`
	Install float64 `redis:"install"`
}

func (d *DeliverActionData) Ctr() float64 {
	if d.View == 0 {
		return 0
	}
	return d.Click / d.View
}

func (d *DeliverActionData) Price() float64 {
	if d.Install == 0 {
		return 0
	}
	return d.Cost / d.Install
}
