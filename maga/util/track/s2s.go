package track

import (
	"context"
	"encoding/json"
	tr "net/url"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type URLParameter struct {
	Key   string
	Value string
}

type S2STrackConfig struct {
	DefaultParm []URLParameter
	HostParm    map[string][]URLParameter
}

var s2sTrackConf *S2STrackConfig

func IsS2S(ctx context.Context, url string) bool {
	urlIns, e := tr.Parse(url)
	if e != nil {
		log.Errorf(ctx, "parse url %s fail: %v", url, e)
		return false
	}
	query := urlIns.Query()

	if s2sParameterInQuery(query, s2sTrackConf.DefaultParm) {
		return true
	}

	if parm, ok := s2sTrackConf.HostParm[urlIns.Host]; ok && parm != nil && s2sParameterInQuery(query, parm) {
		return true
	}
	return false
}

func s2sParameterInQuery(query tr.Values, parms []URLParameter) bool {
	parmsInclude := 0
	for _, parm := range parms {
		for _, v := range query[parm.Key] {
			if v == parm.Value {
				parmsInclude++
			}
		}
	}
	return parmsInclude == len(parms)
}

func init() {
	conf := "{\"DefaultParm\":[{\"Key\":\"zhs2s\",\"Value\":\"1\"}],\"HostParm\":{\"app.aflink.com\":[{\"Key\":\"redirect\",\"Value\":\"false\"},{\"Key\":\"af_ip\",\"Value\":\"__IP__\"},{\"Key\":\"af_ua\",\"Value\":\"__UA__\"}],\"at.umtrack.com\":[{\"Key\":\"s2s\",\"Value\":\"1\"},{\"Key\":\"ip\",\"Value\":\"__IP__\"},{\"Key\":\"ua\",\"Value\":\"__UA__\"}],\"lnk0.com\":[{\"Key\":\"action\",\"Value\":\"none\"},{\"Key\":\"ip\",\"Value\":\"__IP__\"},{\"Key\":\"useragent\",\"Value\":\"__UA__\"}]}}"
	tkConf := S2STrackConfig{}
	if e := json.Unmarshal([]byte(conf), &tkConf); e != nil {
		log.Fatalf(context.Background(), "parse s2s config error %s", e.Error())
	}

	if s2sTrackConf = &tkConf; s2sTrackConf == nil {
		log.Fatal(context.Background(), "parse s2s config return nil")
	}
}
