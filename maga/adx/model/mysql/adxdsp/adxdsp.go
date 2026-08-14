package adxdsp

import (
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
)

type AdxDsp struct {
	ID            int64             `json:"id"`
	Name          string            `json:"name"`
	DisplayName   string            `json:"display_name"`
	Logo          *string           `json:"logo"`
	QPSLimit      int64             `json:"qps_limit"`
	System        int64             `json:"system"`
	TransferClass string            `json:"transfer_class"`
	BidURL        string            `json:"bid_url"`
	APIMethod     string            `json:"api_method"`
	APIHeaders    map[string]string `json:"api_header"`
	EncryptKey    string            `json:"encrypt_key"`
	EncryptCRC    string            `json:"encrypt_crc"`
	Status        int8              `json:"status"`
	AuditType     int64             `json:"audit_type"`
	Extension     *Extension        `json:"extension"`
	Info          *Info             `json:"info"`
	Created       time.Time         `json:"created"`
	Updated       time.Time         `json:"updated"`
}

func (a *AdxDsp) IsTanxDSP() bool {
	return a.ID == DspIDTanxGlory || a.ID == DspIDTTanx
}

func (a *AdxDsp) IsTTDDSP() bool {
	return a.ID == DspIDTTD || a.ID == DspIDTTDBrand
}

func (a *AdxDsp) GetEncryptKeyAndCRC() ([]byte, []byte) {
	return byteconv.StringToBytes(a.EncryptKey), byteconv.StringToBytes(a.EncryptCRC)
}

func (a *AdxDsp) GetBrandName() *string {
	if a != nil && len(a.DisplayName) > 0 {
		return &a.DisplayName
	}
	return a.Info.brandName()
}

func (a *AdxDsp) GetAdSource() *string {
	if a.Extension.isSourceStatus() {
		return a.GetBrandName()
	}
	return nil
}

func (a *AdxDsp) GetBrandLogo() *string {
	if a != nil && a.Logo != nil {
		return a.Logo
	}
	return a.Info.brandLogo()
}

func (a *AdxDsp) IsBrand() bool {
	return a.System == SystemGlory
}
