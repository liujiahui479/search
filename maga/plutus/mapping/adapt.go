package mapping

import (
	"math"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
)

type Adaptor struct {
	fullSize    string
	nonFullSize string
}

func NewAdaptor(fullSize string, nonFullSize string) *Adaptor {
	return &Adaptor{
		fullSize:    fullSize,
		nonFullSize: nonFullSize,
	}
}

func (a *Adaptor) Adapt(asset *creativedb.AssetInfo, templateName string) (int64, *creativedb.LogoInfo) {
	if asset == nil || len(asset.ImageVideos) == 0 {
		return 0, nil
	}
	return a.multiLaunchImageChoose(asset.ImageVideos, templateName)
}

func (a *Adaptor) adaptRate(size string) float64 {
	width, height := a.size(size)
	if width > 0 && height > 0 {
		return float64(width) / float64(height)
	}
	return 0
}

const launchWidth = 1080

func (a *Adaptor) widthKind(width int64) bool {
	return width > launchWidth
}

const imageSizeCnt = 2

func (a *Adaptor) size(size string) (int64, int64) {
	imageSizes := strings.FieldsFunc(size, a.splitImageSize)
	if len(imageSizes) != imageSizeCnt {
		return 0, 0
	}

	width, _ := strconv.ParseInt(imageSizes[0], 10, 64)
	height, _ := strconv.ParseInt(imageSizes[1], 10, 64)
	return width, height
}

func (a *Adaptor) defaultAdapt(imageVideos []*creativedb.ImageVideo, widthKind bool) (int64, *creativedb.LogoInfo) {

	idx := 0
	for i, imageVideo := range imageVideos {
		if (widthKind && imageVideo.Render.W == 1440 && imageVideo.Render.H == 2928) ||
			(!widthKind && imageVideo.Render.W == 1080 && imageVideo.Render.H == 2148) {
			idx = i
			break
		}
	}

	info := imageVideos[idx]
	videoID, _ := strconv.ParseInt(info.Video.ID, 10, 64)
	return videoID, &info.Render
}

func (a *Adaptor) multiLaunchImageChoose(imageVideos []*creativedb.ImageVideo, templateName string) (int64, *creativedb.LogoInfo) {
	width, _ := a.size(a.fullSize)
	nonFullSize := a.nonFullSize

	widthKind := a.widthKind(width)
	var adaptRate float64

	switch {
	case creativedb.IsFullScreenLaunch(templateName):

		adaptRate = a.adaptRate(a.fullSize)
	case nonFullSize != "":

		adaptRate = a.adaptRate(nonFullSize)
	default:
		return a.defaultAdapt(imageVideos, widthKind)
	}

	idx := 0
	minDiff := float64(1)
	for i, imageVideo := range imageVideos {
		if imageVideo.Render.W == 0 || imageVideo.Render.H == 0 {
			continue
		}
		if widthKind != a.widthKind(imageVideo.Render.W) {
			continue
		}
		tmpDiff := math.Abs(float64(imageVideo.Render.W)/float64(imageVideo.Render.H) - adaptRate)
		if tmpDiff < minDiff {
			minDiff = tmpDiff
			idx = i
		}
	}

	info := imageVideos[idx]
	videoID, _ := strconv.ParseInt(info.Video.ID, 10, 64)
	return videoID, &info.Render
}

func (a *Adaptor) splitImageSize(s rune) bool {
	if s == '*' || s == 'x' || s == 'X' {
		return true
	}
	return false
}
