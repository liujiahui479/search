package parse

import (
	"context"
	"encoding/base64"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/go/base/telemetry/log"
)

var (
	IDFAMatchPattern = regexp.MustCompile("^[a-z0-9A-Z]{8}-([a-z0-9A-Z]{4}-){3}[a-z0-9A-Z]{12}$")
	IMEIMatchPattern = regexp.MustCompile("^[a-z0-9A-Z]{14,20}$")
	OAIDMatchPattern = regexp.MustCompile("^[a-z0-9A-Z]{8}-([a-z0-9A-Z]{4}-){3}[a-z0-9A-Z]{12}$")
)

var invalidDevice = []string{
	"00000000-0000-0000-0000-000000000000",
	"00000000000000000000000000000000",
	"0000000000000000000000000000000000000000000000000000000000000000",
	"0000000000000000",
	"000000000000000",
	"KsZ",
	"NA",
}

type LBS struct {
	CityCode  string `json:"cityCode"`
	POIName   string `json:"poiName"`
	Timestamp int64
}

func validDevice(deviceID string) string {
	for _, device := range invalidDevice {
		if device == deviceID {
			return ""
		}
	}
	return deviceID
}

func Suger(ctx context.Context, sugar, errLogMsg, sessionID string) (map[string]string, *modelUser.DeviceInfo) {
	deviceInfo := &modelUser.DeviceInfo{
		Geo: &modelUser.GeoInfo{},
	}
	header := map[string]string{}

	safeSugar := strings.ReplaceAll(sugar, " ", "+")
	kvstr, err := base64.StdEncoding.DecodeString(safeSugar)
	if err != nil {
		return header, deviceInfo
	}
	otherString, lbsString := preProcessLBS(string(kvstr))
	kvslice := strings.Split(otherString, ";")
	for _, kv := range kvslice {
		index := strings.Index(kv, "=")
		if index == -1 {
			continue
		}
		tmpk := strings.ToUpper(strings.TrimSpace(kv[0:index]))
		tmpv := strings.TrimSpace(kv[index+1:])
		if len(tmpv) == 0 {
			continue
		}
		switch tmpk {
		case "IDFA":
			if match := IDFAMatchPattern.Match([]byte(tmpv)); !match {
				log.Errorf(ctx, "[%s] ParseSuger.IDFA error %s", sessionID, errLogMsg)
			} else {
				if tmpv = validDevice(tmpv); tmpv != "" {
					deviceInfo.IDFA = tmpv
				}
			}
		case "IMEI":
			if match := IMEIMatchPattern.Match([]byte(tmpv)); !match {
				log.Errorf(ctx, "[%s] ParseSuger.IMEI error %s", sessionID, errLogMsg)
			} else {
				if tmpv = validDevice(tmpv); tmpv != "" {
					deviceInfo.IMEI = tmpv
				}
			}
		case "AAID":
			deviceInfo.AAID = tmpv
		case "ANDROID_ID":
			if tmpv = validDevice(tmpv); tmpv != "" {
				deviceInfo.AndroidID = tmpv
			}
		case "UDID":
			deviceInfo.UDID = tmpv
		case "MAC":
			deviceInfo.MAC = tmpv
		case "OAID":
			if tmpv = validDevice(tmpv); tmpv != "" {
				deviceInfo.OAID = tmpv
			}
		case "OAID_MSA":
			if tmpv = validDevice(tmpv); tmpv != "" {
				deviceInfo.OAIDMSA = tmpv
			}
		case "COORD_TIMESTAMP":
			if deviceInfo.Geo.Timestamp, err = strconv.ParseInt(tmpv, 10, 64); err != nil {
				log.Errorf(ctx, "[%s] ParseSuger.COORD_TIMESTAMP error %s %s", sessionID, err, errLogMsg)
			}
		case "COORD_LAT":
			if deviceInfo.Geo.Latitude, err = strconv.ParseFloat(tmpv, 64); err != nil {
				log.Errorf(ctx, "[%s] ParseSuger.COORD_LAT error %s err:%s", sessionID, errLogMsg, err)
			}
		case "COORD_LNG":
			if deviceInfo.Geo.Longitude, err = strconv.ParseFloat(tmpv, 64); err != nil {
				log.Errorf(ctx, "[%s] ParseSuger.COORD_LNG error %s err:%s", sessionID, errLogMsg, err)
			}
		case "DISK":
			deviceInfo.Disk = tmpv
		case "MEMO":
			deviceInfo.Memory = tmpv
		case "MODEL":
			deviceInfo.HardwareModel = tmpv
		case "SBTS":
			deviceInfo.BootTime = tmpv
		case "SUTS":
			deviceInfo.SysFileTime = tmpv
		case "DN":
			deviceInfo.DeviceNameMd5 = strings.ToLower(tmpv)
		case "OP":
			deviceInfo.Carrier = tmpv
		case "COUNTRY":
			deviceInfo.CountryCode = tmpv
		case "LANG":
			deviceInfo.Language = tmpv
		case "TZ":
			deviceInfo.TimeZone = tmpv
		case "MACHINE":
			deviceInfo.Machine = tmpv
		case "CAID":
			deviceInfo.CAIDs = parseCaid(tmpv)
		case "VERCODEOFHMS":
			deviceInfo.VerCodeOfHMS = tmpv
		case "VERCODEOFAG":
			deviceInfo.VerCodeOfAG = tmpv
		case "ALISBTS":
			deviceInfo.BootMark = tmpv
		case "ALISUTS":
			deviceInfo.UpdateMark = tmpv
		case "IDFA_MD5":
			deviceInfo.IDFAMd5 = tmpv
		case "IMEI_MD5":
			deviceInfo.IMEIMd5 = tmpv
		case "OAID_MD5":
			deviceInfo.OAIDMd5 = tmpv
		case "ANDROID_ID_MD5":
			deviceInfo.AndroidIDMd5 = tmpv
		case "MAC_MD5":
			deviceInfo.MACMd5 = tmpv
		case "INITTIME":
			deviceInfo.DeviceInitTime = tmpv
		}
		header[tmpk] = tmpv
	}

	if len(lbsString) > 0 {
		lbs := &LBS{}
		if err = json.Unmarshal(byteconv.StringToBytes(lbsString), &lbs); err == nil {
			header["LBS_CITY_CODE"] = lbs.CityCode
			header["LBS_POI_NAME"] = lbs.POIName
			header["LBS_RAW"] = lbsString
		}
	}

	if len(deviceInfo.CAIDs) > 0 {
		for i, item := range deviceInfo.CAIDs {
			if i == 0 {
				header["CAID1"] = item.Caid
				header["CAID_VERSION1"] = item.Version
				header["CAID"] = item.Caid
				header["CAID_VERSION"] = item.Version
			} else if i == 1 {
				header["CAID2"] = item.Caid
				header["CAID_VERSION2"] = item.Version
			}
		}
	}
	return header, deviceInfo
}

func parseCaid(s string) []*modelUser.CaidInfo {
	if s == "" {
		return nil
	}
	pairs := strings.Split(s, "|")
	ret := make([]*modelUser.CaidInfo, 0, len(pairs))
	for _, pair := range pairs {
		if item := toCaidItem(pair); item != nil {
			ret = append(ret, item)
		}
	}
	return ret
}

func toCaidItem(s string) *modelUser.CaidInfo {
	v := strings.Split(s, "_")
	if len(v) == 2 {
		return &modelUser.CaidInfo{
			Caid:    v[0],
			Version: v[1],
		}
	}
	return nil
}

func preProcessLBS(kvString string) (string, string) {
	lbsLengthIndex := strings.Index(kvString, "LBS_LENGTH=")
	if lbsLengthIndex == -1 {
		return kvString, ""
	}
	lbsIndex := strings.Index(kvString, "LBS=")
	if lbsIndex == -1 {
		return kvString, ""
	}
	total := len(kvString)
	lbsLengthEndIndex := total
	for i := lbsLengthIndex + len("LBS_LENGTH="); i < total; i++ {
		if kvString[i:i+1] == ";" {
			lbsLengthEndIndex = i
			break
		}
	}
	var lbsLength int
	if lbsLengthIndex+len("LBS_LENGTH=") < lbsLengthEndIndex {
		var err error
		if lbsLength, err = strconv.Atoi(kvString[lbsLengthIndex+len("LBS_LENGTH=") : lbsLengthEndIndex]); err != nil {
			log.Errorf(context.Background(), "ParseSuger Atoi LBS_LENGTH error: %v", err)
		}
	}
	if lbsLength > 0 {
		var lbsByteLength = lbsLength
		kvstringBytes := byteconv.StringToBytes(kvString)
		for i := lbsIndex + len("LBS="); i < total; i++ {
			if utf8.RuneStart(kvstringBytes[i]) {
				lbsLength--
			} else {
				lbsByteLength++
			}
			if lbsLength == 0 {
				break
			}
		}
		if len(kvString) < lbsIndex+len("LBS=")+lbsByteLength+1 {
			log.Errorf(context.Background(), "ParseSuger Atoi LBS_LENGTH  kv:%s", kvString)
		} else {
			return kvString[:lbsIndex] + kvString[lbsIndex+len("LBS=")+lbsByteLength+1:],
				kvString[lbsIndex+len("LBS=") : lbsIndex+len("LBS=")+lbsByteLength]
		}
	}
	return kvString, ""
}
