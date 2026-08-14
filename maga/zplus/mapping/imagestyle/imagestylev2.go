package imagestyle

import (
	"context"
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	utilSlices "git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/imagestyledb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/itemstatisticsdb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/one-rpc-go/grpc-promotion-deliver-grpc/promotion_deliver"
	featureContent "git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
	"github.com/chenyanchen/db"
	exprand "golang.org/x/exp/rand"
	"golang.org/x/exp/slices"
	"gonum.org/v1/gonum/stat/distuv"
)

type ImageStyleV2Logic struct {
	*mapping.Paginator
	OcpcStyleKV   db.KV[int64, imagestyledb.MixStyle] `inject:"OcpcImageStyleKV"`
	StyleKV       db.KV[int64, imagestyledb.MixStyle] `inject:"imageStyleKV"`
	RandomPercent int                                 `inject:"randomPercent"`
	BlackList     []int64                             `inject:"blackList"`
	WhiteList     []int64                             `inject:"whiteList"`
	BatchSize     int                                 `inject:"batchSize"`
}

func (l *ImageStyleV2Logic) InitLogic(name string, config map[string]string) (any, error) {
	l.Paginator = mapping.NewPaginator(name, config)
	l.Func = l.getImageStyle
	return l, nil
}

func (l *ImageStyleV2Logic) getImageStyle(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	fn := func(items []*model.FrameItem) []*model.FrameItem {
		for _, item := range items {
			bizItem := zplusItem.ZplusItem3(item)

			var style imagestyledb.MixStyle

			if slices.Contains(l.BlackList, item.GetBizItem().UserID) {
				statsd.Increment(fmt.Sprintf(statsdBestStyleAderidCnt, item.GetBizItem().UserID, 0))
				style = imagestyledb.MixStyle{
					Style: featureContent.ImageShowMode_SINGLE_SMALL_MODE,
				}
			} else if requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_imagese"] == "1" {
				style = imagestyledb.MixStyle{
					Style: l.selectStyle(ctx, item),
				}
			} else {
				style = l.getStyle(ctx, item)
			}

			images := l.getImages(ctx, item, style.Style)

			if len(images) == 0 {
				style = imagestyledb.MixStyle{
					Style: featureContent.ImageShowMode_NO_IMAGE_MODE,
				}
			}

			if (requestCtx.GetCommonContext().AbMap()["ad_algorithm_member:ve_imagese"] == "1") && len(images) > 0 {

				imageCandidates := l.selectImage(ctx, images, item)

				if len(imageCandidates) > 0 {
					imageCandidatesList := make([]*promotion_deliver.ImageInfo, 0, len(imageCandidates))
					for _, image := range imageCandidates {
						imageCandidatesList = append(imageCandidatesList, &promotion_deliver.ImageInfo{
							Token:  image.token,
							Width:  image.width,
							Height: image.height,
						})
					}

					bizItem.GetBusiness().OptimalStyle.ImageStyle = &zplusItem.ImageStyle{
						Mode: style.Style,
						List: imageCandidatesList,
					}

					bizItem.GetBusiness().AlgNeedStyle.Image = bizItem.GetBusiness().OptimalStyle.ImageStyle.List[0].Token
				}
			} else if len(images) > 0 {

				bizItem.GetBusiness().OptimalStyle.ImageStyle = &zplusItem.ImageStyle{
					Mode: style.Style,
					List: images,
				}

				bizItem.GetBusiness().AlgNeedStyle.Image = images[0].Token
			}

			bizItem.GetBusiness().AlgNeedStyle.Style = strconv.Itoa(int(style.Style))

			bizItem.GetBusiness().ImageStyle = int64(style.Style)

			if slices.Contains(l.WhiteList, item.GetBizItem().UserID) {
				statsd.Increment(fmt.Sprintf(statsdBestStyleAderidCnt, item.GetBizItem().UserID, bizItem.GetBusiness().ImageStyle))
			}

			statsd.Increment(fmt.Sprintf(statsdBestStyleCnt, "v2", bizItem.GetBusiness().ImageStyle))

		}
		return items
	}

	results := utilSlices.PaginateWithRet(items, l.BatchSize, fn)

	return results, nil
}

func (l *ImageStyleV2Logic) getStyle(ctx context.Context, item *model.FrameItem) imagestyledb.MixStyle {
	var style imagestyledb.MixStyle

	base := 100
	if rand.Intn(base) < l.RandomPercent {
		style = imagestyledb.MixStyle{
			Style: l.randStyle(),
		}
	} else {
		bizItem := zplusItem.ZplusItem3(item)
		if bizItem.Promotion.CostType == promotion.CostTypeOCPX {
			style, _ = l.OcpcStyleKV.Get(ctx, item.GetBizItem().CreativeID)
		} else {
			style, _ = l.StyleKV.Get(ctx, item.GetBizItem().CreativeID)
		}
	}

	return style
}

func GetDefaultStyle() []featureContent.ImageShowMode {
	return []featureContent.ImageShowMode{featureContent.ImageShowMode_NO_IMAGE_MODE, featureContent.ImageShowMode_SINGLE_SMALL_MODE}
}

func (l *ImageStyleV2Logic) randStyle() featureContent.ImageShowMode {

	styleList := GetDefaultStyle()

	randStyle := styleList[rand.Intn(len(styleList))]

	statsd.Increment(fmt.Sprintf(statsdBestStyleCnt, "random", randStyle))
	return randStyle
}

func (l *ImageStyleV2Logic) getImages(_ context.Context, item *model.FrameItem, styleMode featureContent.ImageShowMode) []*promotion_deliver.ImageInfo {

	zpItem := zplusItem.ZplusItem3(item)
	images := make([]*featureContent.ContentImageDetail, 0, 10)
	if zpItem.GetContent().GetFeatureInfo().GetContentInfo().GetMeta().GetCoverImage() != nil {
		images = append(images, zpItem.GetContent().GetFeatureInfo().GetContentInfo().GetMeta().GetCoverImage())
	}
	images = append(images, zpItem.GetContent().GetFeatureInfo().GetContentInfo().GetMeta().GetMediaDetail().GetImages()...)
	if len(images) == 0 {
		return nil
	}

	if item.GetCommonItem().GetUniqueId().DocType == content.DocType_Answer || item.GetCommonItem().GetUniqueId().DocType == content.DocType_Article {
		if styleMode == featureContent.ImageShowMode_SINGLE_SMALL_MODE {
			return []*promotion_deliver.ImageInfo{
				{
					Token:  images[0].GetToken(),
					Width:  images[0].GetWidth(),
					Height: images[0].GetHeight(),
				},
			}
		}
		return nil
	}

	if item.GetCommonItem().GetUniqueId().DocType == content.DocType_Pin {
		selectResult := make([]*promotion_deliver.ImageInfo, 0, len(images))
		for _, image := range images {
			selectResult = append(selectResult, &promotion_deliver.ImageInfo{
				Token:  image.GetToken(),
				Width:  image.GetWidth(),
				Height: image.GetHeight(),
			})
		}
		return selectResult
	}

	return nil
}

type imageCandidate struct {
	token       string
	view        int64
	click       int64
	sampledRate float64
	width       int64
	height      int64
}

func SampleBetaCTR(views, clicks int64) float64 {
	alpha := float64(clicks + 1)
	beta := float64(views - clicks + 1)

	if views < clicks || beta <= 0 {
		beta = 1.0
	}

	seed := uint64(time.Now().UnixNano())
	betaDist := distuv.Beta{
		Alpha: alpha,
		Beta:  beta,
		Src:   exprand.NewSource(seed),
	}
	return betaDist.Rand()
}

func (l *ImageStyleV2Logic) buildImageCandidates(statisticsFeature map[string]int64, images []*promotion_deliver.ImageInfo) []imageCandidate {
	candidates := make([]imageCandidate, 0, len(images)+1)

	for _, image := range images {
		view := statisticsFeature[itemstatisticsdb.GenerateImageViewKey(image.Token)]
		click := statisticsFeature[itemstatisticsdb.GenerateImageClickKey(image.Token)]
		sampledRate := SampleBetaCTR(view, click)

		candidates = append(candidates, imageCandidate{
			token:       image.Token,
			view:        view,
			click:       click,
			sampledRate: sampledRate,
			width:       image.Width,
			height:      image.Height,
		})
	}

	defaultView := statisticsFeature[itemstatisticsdb.GenerateImageViewKey("")]
	defaultClick := statisticsFeature[itemstatisticsdb.GenerateImageClickKey("")]

	if defaultView > 0 || defaultClick > 0 {
		sampledRate := SampleBetaCTR(defaultView, defaultClick)

		candidates = append(candidates, imageCandidate{
			token:       "",
			view:        defaultView,
			click:       defaultClick,
			sampledRate: sampledRate,
		})
	}

	return candidates
}

func SortCandidates(candidates []imageCandidate) []imageCandidate {
	if len(candidates) == 0 {
		return candidates
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].sampledRate > candidates[j].sampledRate
	})

	return candidates
}

func (l *ImageStyleV2Logic) selectImage(ctx context.Context, images []*promotion_deliver.ImageInfo, item *model.FrameItem) []imageCandidate {

	statisticsFeature := itemstatisticsdb.GetStatisticsFeature(ctx, item)

	statsd.Increment("zplus.image.thompson_sampling.statistics.count")
	if statisticsFeature == nil {
		statsd.Increment("zplus.image.thompson_sampling.no_statistics.count")
		return nil
	}

	if len(images) == 0 {
		return nil
	}

	candidates := l.buildImageCandidates(statisticsFeature, images)

	candidates = SortCandidates(candidates)

	return candidates
}

func (l *ImageStyleV2Logic) buildStyleCandidates(statisticsFeature map[string]int64) []imageCandidate {
	defaultStyle := GetDefaultStyle()

	candidates := make([]imageCandidate, 0, len(defaultStyle))

	for _, style := range defaultStyle {
		view := statisticsFeature[itemstatisticsdb.GenerateStyleViewKey(strconv.Itoa(int(style)))]
		click := statisticsFeature[itemstatisticsdb.GenerateStyleClickKey(strconv.Itoa(int(style)))]
		sampledRate := SampleBetaCTR(view, click)

		candidates = append(candidates, imageCandidate{
			token:       strconv.Itoa(int(style)),
			view:        view,
			click:       click,
			sampledRate: sampledRate,
		})
	}

	return candidates
}

func (l *ImageStyleV2Logic) selectStyle(ctx context.Context, item *model.FrameItem) featureContent.ImageShowMode {
	statisticsFeature := itemstatisticsdb.GetStatisticsFeature(ctx, item)

	statsd.Increment("zplus.style.thompson_sampling.statistics.count")
	if statisticsFeature == nil {
		statsd.Increment("zplus.style.thompson_sampling.no_statistics.count")
		return featureContent.ImageShowMode_SINGLE_SMALL_MODE
	}

	candidates := l.buildStyleCandidates(statisticsFeature)

	candidates = SortCandidates(candidates)

	if len(candidates) == 0 {
		return featureContent.ImageShowMode_SINGLE_SMALL_MODE
	}

	mode, err := strconv.Atoi(candidates[0].token)
	if err != nil {
		return featureContent.ImageShowMode_SINGLE_SMALL_MODE
	}

	return featureContent.ImageShowMode(mode)
}
