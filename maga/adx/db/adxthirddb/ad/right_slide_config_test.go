package ad

import (
	"testing"

	"git.in.zhihu.com/ad-engine/tower/maga/db/rightslideconfig"
)

func TestAdxRightSlideAnimateStyleConfigKeepsGlobalPolicy(t *testing.T) {
	got := adxRightSlideAnimateStyleConfig(rightslideconfig.Value{
		Rate:             80,
		PlatformZoneRate: map[int64]map[int64]int{2: {100: 60}},
		ZoneIDs:          []int64{100},
		Params: rightslideconfig.ClientParams{
			SwitchTag: 1,
			Type:      3,
			ImageFile: "image",
			VideoFile: "video",
			Duration:  3,
			Tips:      "tips",
			Distance:  50,
			Delay:     1,
		},
	})

	if got.Rate != 80 || got.PlatformZoneRate[2][100] != 60 || len(got.ZoneIDs) != 1 || got.ZoneIDs[0] != 100 {
		t.Fatalf("global policy = %+v", got)
	}
	if got.SwitchTag != 1 || got.Type != 3 || got.ImageFile != "image" || got.VideoFile != "video" || got.Duration != 3 || got.Tips != "tips" || got.Distance != 50 || got.Delay != 1 {
		t.Fatalf("client params = %+v", got)
	}
}
