package androidappdb

type AndroidAppInfo struct {
	DownloadNum       *string  `json:"downloadNum,omitempty"`
	Score             *float64 `json:"score,omitempty"`
	ApkSize           *float64 `json:"apk_size,omitempty"`
	AppPrivacyURL     *string  `json:"-"`
	AppPermissionsURL *string  `json:"-"`
	AppVersion        *string  `json:"-"`
	Developer         *string  `json:"-"`
	AppName           *string  `json:"-"`
	Description       *string  `json:"-"`
}

func (aa *AndroidAppInfo) GetDeveloper() string {
	if aa.Developer == nil {
		return ""
	}
	return *aa.Developer
}

func (aa *AndroidAppInfo) GetAppName() string {
	if aa.AppName == nil {
		return ""
	}
	return *aa.AppName
}

func (aa *AndroidAppInfo) GetAppPrivacyURL() string {
	if aa.AppPrivacyURL == nil {
		return ""
	}
	return *aa.AppPrivacyURL
}

func (aa *AndroidAppInfo) GetAppPermissionsURL() string {
	if aa.AppPermissionsURL == nil {
		return ""
	}
	return *aa.AppPermissionsURL
}

func (aa *AndroidAppInfo) GetAppVersion() string {
	if aa.AppVersion == nil {
		return ""
	}
	return *aa.AppVersion
}
