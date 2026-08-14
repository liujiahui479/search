package item

type CvrPcocStat struct {
	ThirdZoneIDBundleIDAdIDDayView          int64
	ThirdZoneIDBundleIDAdIDDayClick         int64
	ThirdZoneIDBundleIDAdIDDayConversion    int64
	ThirdZoneIDBundleIDAdIDDayConversionGmv float32
	ThirdZoneIDBundleIDAdIDDayModelPcvrSum  float32
	ThirdZoneIDBundleIDAdIDDayPcvrSum       float32
	ThirdZoneIDBundleIDAdIDDayCost          float32
	ThirdZoneIDBundleIDAdIDDayHopeCost      float32
	ThirdZoneIDBundleIDAdIDDayRequest       int64

	ThirdZoneIDBundleIDAdIDDayModelPctcvrSum float32
	ThirdZoneIDBundleIDAdIDDayPctcvrSum      float32

	ThirdZoneIDBundleIDAdIDHourConversion     int64
	ThirdZoneIDBundleIDAdIDHourModelPcvrSum   float32
	ThirdZoneIDBundleIDAdIDHourPcvrSum        float32
	ThirdZoneIDBundleIDAdIDHourModelPctcvrSum float32
	ThirdZoneIDBundleIDAdIDHourPctcvrSum      float32
}

type CtrPcocStat struct {
	DayView          int64
	DayClick         int64
	DayPctrSum       float32
	DayModelPctrSum  float32
	HourView         int64
	HourClick        int64
	HourPctrSum      float32
	HourModelPctrSum float32
}
