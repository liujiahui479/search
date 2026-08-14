package quickappdb

type CVRKey struct {
	Key      string
	Priority int
	Type     int
}

type CVRData struct {
	View     int64
	Click    int64
	Activate int64
	Priority int
}
