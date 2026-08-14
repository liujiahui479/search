package userdatadb

type ChannelData struct {
	RealView float64
	View     float64
	Click    float64
	Cost     float64
	Install  float64
}

type UserData struct {
	View           float64
	Click          float64
	Cost           float64
	Install        float64
	View5311       float64
	View5208       float64
	View5209       float64
	ViewCPA        float64
	NextRetainCost float64
	Install5209    float64
}

type Key struct {
	UserID int64
	Conv   string
}
