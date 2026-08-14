package adv2

import (
	"testing"

	"git.in.zhihu.com/one-rpc-go/thrift-assigner_engine_thrift/assigner_engine_thrift/ad_v2"
	"github.com/apache/thrift/lib/go/thrift"
	"github.com/stretchr/testify/assert"

	modelContext "git.in.zhihu.com/ad-engine/tower/maga/model/context"
)

func makeAnimateCfg(styleType int64) *ad_v2.AnimateStyleConfig {
	cfg := ad_v2.NewAnimateStyleConfig()
	cfg.Type = thrift.Int64Ptr(styleType)
	cfg.SwitchTag = thrift.Int64Ptr(1)
	return cfg
}

const (
	animateRubbing    = int64(1)
	animateRightSlide = int64(3)
)

func TestApplyAnimateStyleMulti_NilConfig2_NoOp(t *testing.T) {
	asset := ad_v2.NewAsset()
	c1 := makeAnimateCfg(animateRubbing)
	asset.AnimateStyleConfig = c1

	applyAnimateStyleMulti(asset, c1, nil, modelContext.PlatformTypeIOS)

	assert.Equal(t, c1, asset.AnimateStyleConfig, "config2=nil 时 asset 不应被修改")
}

func TestApplyAnimateStyleMulti_BothZeroShare_Disabled(t *testing.T) {
	asset := ad_v2.NewAsset()
	c1 := makeAnimateCfg(animateRubbing)
	c2 := makeAnimateCfg(animateRightSlide)

	applyAnimateStyleMulti(asset, c1, c2, modelContext.PlatformTypeIOS)

	assert.Nil(t, asset.AnimateStyleConfig, "Thrift 发包前 platform_share=0，动效应关闭")
}

func TestApplyAnimateStyleMulti_Config2Remains_AfterThrift(t *testing.T) {
	asset := ad_v2.NewAsset()
	c1 := makeAnimateCfg(animateRubbing)
	c2 := makeAnimateCfg(animateRightSlide)

	assert.NotPanics(t, func() {
		applyAnimateStyleMulti(asset, c1, c2, modelContext.PlatformTypeAndroid)
	})
}

func TestGetAnimatePlatformShare_NilConfig_ReturnsZero(t *testing.T) {
	assert.Equal(t, int32(0), getAnimatePlatformShare(nil, modelContext.PlatformTypeIOS))
	assert.Equal(t, int32(0), getAnimatePlatformShare(nil, modelContext.PlatformTypeAndroid))
	assert.Equal(t, int32(0), getAnimatePlatformShare(nil, modelContext.PlatformHarmonyApp))
}

func TestGetAnimatePlatformShare_NoPlatformShare_ReturnsZero(t *testing.T) {
	cfg := makeAnimateCfg(animateRubbing)
	assert.Equal(t, int32(0), getAnimatePlatformShare(cfg, modelContext.PlatformTypeIOS))
	assert.Equal(t, int32(0), getAnimatePlatformShare(cfg, modelContext.PlatformTypeAndroid))
	assert.Equal(t, int32(0), getAnimatePlatformShare(cfg, modelContext.PlatformHarmonyApp))
}
