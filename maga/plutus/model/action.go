package model

type ActionData struct {
	Views  int `redis:"views"`
	Clicks int `redis:"clicks"`
}

func (a *ActionData) Ctr() float64 {
	if a.Views == 0 {
		return 0
	}
	return float64(a.Clicks) / float64(a.Views)
}
