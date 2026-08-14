package user

type User struct {
	Pandora any

	DeviceInfo           *DeviceInfo
	PrivacySettings      *UserPrivacySettings
	VIPType              *VIPType
	IsNewUser            bool
	UserTrackID          string
	OneID                int64
	IsTest               bool
	Gender               Gender
	Age                  int64
	Area                 string
	LiveArea             string
	Crowds               map[string]bool
	UserFrequency        string
	InstalledAPPList     []string
	NewInstalledAPPList  []string
	RealInstalledAPPList []string
	New0User             bool
}
