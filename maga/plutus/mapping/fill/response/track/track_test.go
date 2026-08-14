package track

import (
	"encoding/json"
	"testing"
)

func TestS2STrackConf(t *testing.T) {
	s2STrackConf := "{\"DefaultParm\":[{\"Key\":\"zhs2s\",\"Value\":\"1\"}],\"HostParm\":{\"app.aflink.com\":[{\"Key\":\"redirect\",\"Value\":\"false\"},{\"Key\":\"af_ip\",\"Value\":\"__IP__\"},{\"Key\":\"af_ua\",\"Value\":\"__UA__\"}],\"at.umtrack.com\":[{\"Key\":\"s2s\",\"Value\":\"1\"},{\"Key\":\"ip\",\"Value\":\"__IP__\"},{\"Key\":\"ua\",\"Value\":\"__UA__\"}],\"lnk0.com\":[{\"Key\":\"action\",\"Value\":\"none\"},{\"Key\":\"ip\",\"Value\":\"__IP__\"},{\"Key\":\"useragent\",\"Value\":\"__UA__\"}]}}"

	s2sTrackC := &S2STrackConfig{}
	err := json.Unmarshal([]byte(s2STrackConf), s2sTrackC)
	if err != nil {
		t.Error(err)
	}
}
