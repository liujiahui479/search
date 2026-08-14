package creativewildcardtitledb

import (
	"context"
	"math/rand"
	"sort"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
	"github.com/duke-git/lancet/v2/maputil"

	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

const (
	pageSize        = 200
	syncTimeDefault = 180
	syncTimeRand    = 120
)

type CreativeWildcardTitleKV struct {
	CtIdsKV                    db.KV[struct{}, []string]                                                          `inject:"ctIdsKV"`
	CreativeKV                 db.KV[string, *promotion.Creative]                                                 `inject:"creativeKV"`
	PromotionKV                db.KV[string, *promotion.Promotion]                                                `inject:"promotionKV"`
	CreativeWildcardTitleDaoKV db.KV[*CreativeWildcardTitleDaoKey, []*WildcardCreativeRelationModel]              `inject:"creativeWildcardTitleDaoKV"`
	TitleWordPackRelationDaoKV db.KV[*WildcardTitleWordPackRelationDaoKey, []*WildcardTitleWordPackRelationModel] `inject:"titleWordPackRelationDaoKV"`
	WordPackDaoKV              db.KV[*WordPackDaoKey, []*WordPackModel]                                           `inject:"WordPackDaoKV"`

	data map[int64]*promotion.CreativeWildcardTitleConf
}

func (kv *CreativeWildcardTitleKV) InitKV(config map[string]string) (any, error) {
	kv.data = make(map[int64]*promotion.CreativeWildcardTitleConf)
	kv.syncData()
	go func() {
		for {
			time.Sleep(syncTimeDefault*time.Second + time.Duration(rand.Intn(syncTimeRand))*time.Second)
			kv.syncData()
		}
	}()
	return kv, nil
}

func NewCreativeWildcardTitleKV(
	ctIdsKV db.KV[struct{}, []string],
	creativeKV db.KV[string, *promotion.Creative],
	promotionKV db.KV[string, *promotion.Promotion],
	creativeWildcardTitleDaoKV db.KV[*CreativeWildcardTitleDaoKey, []*WildcardCreativeRelationModel],
	titleWordPackRelationDaoKV db.KV[*WildcardTitleWordPackRelationDaoKey, []*WildcardTitleWordPackRelationModel],
	wordPackDaoKV db.KV[*WordPackDaoKey, []*WordPackModel],
) *CreativeWildcardTitleKV {
	kv := &CreativeWildcardTitleKV{
		CtIdsKV:                    ctIdsKV,
		CreativeKV:                 creativeKV,
		PromotionKV:                promotionKV,
		CreativeWildcardTitleDaoKV: creativeWildcardTitleDaoKV,
		TitleWordPackRelationDaoKV: titleWordPackRelationDaoKV,
		WordPackDaoKV:              wordPackDaoKV,
		data:                       make(map[int64]*promotion.CreativeWildcardTitleConf),
	}

	kv.syncData()
	go func() {
		for {
			time.Sleep(syncTimeDefault*time.Second + time.Duration(rand.Intn(syncTimeRand))*time.Second)
			kv.syncData()
		}
	}()
	return kv
}

func (kv *CreativeWildcardTitleKV) syncData() {
	ctx := context.Background()

	data := make(map[int64]*promotion.CreativeWildcardTitleConf)
	ids := kv.getAllCreativeIDs(ctx)
	pageIDs := slices.Paginate(ids, pageSize)
	for _, subIDs := range pageIDs {
		subData, err := kv.getCreativeWildcardTitle(ctx, subIDs)
		if err != nil {
			log.Errorf(ctx, "[creativeWildcardTitleKVErr] err: %+v", err)
			continue
		}

		data = maputil.Merge(data, subData)
	}

	if len(data) > 0 {
		kv.data = data
	}
}

func (kv *CreativeWildcardTitleKV) getAllCreativeIDs(ctx context.Context) []int64 {

	ctIds, _ := kv.CtIdsKV.Get(ctx, struct{}{})
	ids := make([]int64, 0, len(ctIds))
	for _, ctID := range ctIds {
		creative, _ := kv.CreativeKV.Get(ctx, ctID)
		if creative == nil {
			continue
		}

		promotion, _ := kv.PromotionKV.Get(ctx, creative.PID)
		if promotion == nil {
			continue
		}

		ids = append(ids, creative.CreativeID)
	}

	return ids
}

func (kv *CreativeWildcardTitleKV) getCreativeWildcardTitle(ctx context.Context, creativeIDs []int64) (map[int64]*promotion.CreativeWildcardTitleConf, error) {

	creativeTitleItems, err := kv.CreativeWildcardTitleDaoKV.Get(ctx, &CreativeWildcardTitleDaoKey{creativeIDs: creativeIDs})
	if err != nil {
		return nil, err
	}
	creativeTitles, wildcardTitleIDs := kv.parseCreativeTitles(creativeTitleItems)

	titleWordPackRelationItems, wordPackIDs, err := kv.getWordPackRelationByTitleIDs(ctx, wildcardTitleIDs)
	if err != nil {
		return nil, err
	}

	wordPacks, err := kv.getWordPacksByIDs(ctx, wordPackIDs)
	if err != nil {
		return nil, err
	}

	return kv.formatData(ctx, creativeTitles, titleWordPackRelationItems, wordPacks), nil
}

func (kv *CreativeWildcardTitleKV) parseCreativeTitles(items []*WildcardCreativeRelationModel) (map[int64]*WildcardCreativeRelationModel, []int64) {
	titleIDs := make([]int64, 0, len(items))
	creativeTitles := make(map[int64]*WildcardCreativeRelationModel, len(items))
	for _, item := range items {
		creativeTitles[item.CreativeID] = item
		titleIDs = append(titleIDs, item.WildcardTitleID)
	}
	return creativeTitles, titleIDs
}

func (kv *CreativeWildcardTitleKV) getWordPackRelationByTitleIDs(ctx context.Context, titleIDs []int64) (map[int64][]*WildcardTitleWordPackRelationModel, []int64, error) {
	items, err := kv.TitleWordPackRelationDaoKV.Get(ctx, &WildcardTitleWordPackRelationDaoKey{titleIDs: titleIDs})
	if err != nil {
		return nil, nil, err
	}

	relationModels := make(map[int64][]*WildcardTitleWordPackRelationModel)
	wordPackIDs := make([]int64, 0, len(items))
	for _, item := range items {
		relationModels[item.WildcardTitleID] = append(relationModels[item.WildcardTitleID], item)
		wordPackIDs = append(wordPackIDs, item.WordPackID)
	}
	return relationModels, wordPackIDs, nil
}

func (kv *CreativeWildcardTitleKV) getWordPacksByIDs(ctx context.Context, ids []int64) (map[int64]*WordPackModel, error) {
	items, err := kv.WordPackDaoKV.Get(ctx, &WordPackDaoKey{ids: ids})
	if err != nil {
		return nil, err
	}

	wordPacks := make(map[int64]*WordPackModel, len(items))
	for _, item := range items {
		wordPacks[item.WordPackID] = item
	}
	return wordPacks, nil
}

func (kv *CreativeWildcardTitleKV) formatData(
	ctx context.Context,
	creativeTitles map[int64]*WildcardCreativeRelationModel,
	relationItems map[int64][]*WildcardTitleWordPackRelationModel,
	wordPacks map[int64]*WordPackModel,
) map[int64]*promotion.CreativeWildcardTitleConf {
	data := make(map[int64]*promotion.CreativeWildcardTitleConf)
	for creativeID, title := range creativeTitles {
		titlePositionInfos := kv.parseWildcardPositionInfo(ctx, title.WordPackInfo)
		wordPackItems, ok := relationItems[title.WildcardTitleID]
		if !ok {
			continue
		}

		wordPackInfos := make(promotion.WildcardWordPackInfos, 0, len(wordPackItems))
		for _, positionInfo := range titlePositionInfos {
			wordPack, ok := wordPacks[positionInfo.WordPackID]
			if !ok {
				continue
			}

			words := make([]string, 0)
			err := json.Unmarshal([]byte(wordPack.WordPack), &words)
			if err != nil {
				continue
			}
			wordPackInfos = append(wordPackInfos, &promotion.WildcardWordPackInfo{
				ID:          wordPack.WordPackID,
				DefaultWord: wordPack.DefaultWord,
				Index:       positionInfo.Index,
				Words:       append(words, wordPack.DefaultWord),
				Typ:         wordPack.WordPackType,
			})
		}

		sort.Sort(wordPackInfos)
		data[creativeID] = &promotion.CreativeWildcardTitleConf{
			GlobalID:      title.WildcardTitleGlobalID,
			Title:         title.WildcardTitle,
			WordPackInfos: wordPackInfos,
		}
	}

	return data
}

func (kv *CreativeWildcardTitleKV) parseWildcardPositionInfo(ctx context.Context, positionInfo string) []*promotion.WildcardPositionInfo {
	arrPositionInfoLen := 2
	arrPositionInfo := make([]*promotion.WildcardPositionInfo, arrPositionInfoLen)
	err := json.Unmarshal([]byte(positionInfo), &arrPositionInfo)
	if err != nil {
		log.Errorf(ctx, "[creativeWildcardTitleKVErr] json unmarshal position info err: %+v", err)
		return nil
	}

	return arrPositionInfo
}

func (kv *CreativeWildcardTitleKV) Get(_ context.Context, creativeID int64) (*promotion.CreativeWildcardTitleConf, error) {
	return kv.data[creativeID], nil
}

func (kv *CreativeWildcardTitleKV) Set(ctx context.Context, creativeID int64, v *promotion.CreativeWildcardTitleConf) error {
	panic("implement me")
}

func (kv *CreativeWildcardTitleKV) Del(ctx context.Context, creativeID int64) error {
	panic("implement me")
}
