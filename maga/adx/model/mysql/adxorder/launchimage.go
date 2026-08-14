package adxorder

type LaunchImagePos int64

const (
	LaunchImagePosAlignMiddle LaunchImagePos = 0
	LaunchImagePosAlignTop    LaunchImagePos = 1
	LaunchImagePosAlignBottom LaunchImagePos = 2
)

type LaunchImageMatch int64

const (
	LaunchImageMatchShort LaunchImageMatch = 0
	LaunchImageMatchWidth LaunchImageMatch = 1
)
