package tokendb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseCrowdRule(t *testing.T) {
	tests := []struct {
		name    string
		expand  string
		want    *CrowdRule
		wantErr bool
	}{
		{name: "include", expand: `{"mode":"include","crowd_ids":[1,3,5]}`, want: &CrowdRule{Mode: CrowdModeInclude, CrowdIDs: []int64{1, 3, 5}}},
		{name: "exclude", expand: `{"mode":"exclude","crowd_ids":[7]}`, want: &CrowdRule{Mode: CrowdModeExclude, CrowdIDs: []int64{7}}},
		{name: "invalid json", expand: `bad json`, wantErr: true},
		{name: "invalid mode", expand: `{"mode":"unknown","crowd_ids":[1]}`, wantErr: true},
		{name: "empty crowd", expand: `{"mode":"include","crowd_ids":[]}`, wantErr: true},
		{name: "invalid crowd id", expand: `{"mode":"include","crowd_ids":[0]}`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCrowdRule(tt.expand)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMysqlKVCrowdRule(t *testing.T) {
	want := &CrowdRule{Mode: CrowdModeInclude, CrowdIDs: []int64{1}}
	kv := &MysqlKV{crowdRules: map[int64]*CrowdRule{
		10: want,
	}}

	assert.Equal(t, want, kv.CrowdRule(10))
	assert.Nil(t, kv.CrowdRule(11))
}
