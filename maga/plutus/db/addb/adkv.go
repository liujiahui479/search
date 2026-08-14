package addb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/chenyanchen/db"
	"golang.org/x/sync/singleflight"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"git.in.zhihu.com/ad-engine/tower/maga/util/cache"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const redisKeyFormat = "ad_cache:%d"

type AdKV struct {
	Redis     redis.Client `inject:"Redis"`
	SQLDB     *sql.DB      `inject:"db"`
	CacheConf cache.Cache  `inject:"cache"`
	sf        singleflight.Group

	db    *gorm.DB
	Cache db.KV[int64, *Ad]
}

func (r *AdKV) InitKV(config map[string]string) (any, error) {
	var err error
	if r.CacheConf.Capacity <= 0 {
		return nil, errors.New("cache capacity must be 0")
	}

	r.Cache, err = cache.NewCache[int64, *Ad](r.CacheConf, nil)
	if err != nil {
		return nil, err
	}

	gormDB, err := gorm.Open(mysql.New(mysql.Config{Conn: r.SQLDB}), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	r.db = gormDB
	if err = r.load(context.Background()); err != nil {
		return nil, err
	}

	go func() {
		for {
			time.Sleep(time.Hour)
			ctx := context.Background()
			if err = r.load(ctx); err != nil {
				log.Errorf(ctx, "async update adInfof fail %v", err)
			}
		}
	}()

	return r, nil
}

func redisKey(adID int64) string {
	return fmt.Sprintf(redisKeyFormat, adID)
}

func (r *AdKV) Get(ctx context.Context, adID int64) (*Ad, error) {
	ad, err := r.Cache.Get(ctx, adID)
	if err == nil && ad != nil {
		return ad, nil
	}
	sfKey := redisKey(adID)
	v, err, _ := r.sf.Do(sfKey, func() (interface{}, error) {
		if cacheAD, err := r.Cache.Get(ctx, adID); err == nil && cacheAD != nil {
			return cacheAD, nil
		}
		return r.getAdFromRedis(ctx, adID)
	})
	if err != nil || v == nil {
		return nil, err
	}
	return v.(*Ad), nil
}

func (r *AdKV) Set(ctx context.Context, adID int64, ad *Ad) error {
	panic("implement me")
}

func (r *AdKV) Del(ctx context.Context, adID int64) error {
	panic("implement me")
}

func (r *AdKV) getAdFromRedis(ctx context.Context, adID int64) (*Ad, error) {
	key := redisKey(adID)
	str, e := r.Redis.Get(ctx, key).Result()
	if e != nil {
		r.Cache.Set(ctx, adID, nil)
		return nil, e
	}

	ad := &Ad{}
	if e = json.Unmarshal([]byte(str), ad); e != nil {
		log.Errorf(ctx, "[AdKV] adID: %d unmarshal adinfo: %s fail err: %v", adID, str, e)
		r.Cache.Set(ctx, adID, nil)
		return nil, e
	}
	ad.IsParseValid = ad.Parse(ctx)
	if !ad.IsParseValid {
		r.Cache.Set(ctx, adID, nil)
		log.Errorf(ctx, "[AdKV] adID: %d IsParseValid", adID)
		return nil, errors.New("ad is invalid")
	}
	_ = r.Cache.Set(ctx, adID, ad)
	return ad, nil
}

func (r *AdKV) load(ctx context.Context) error {
	if err := r.getFromTable(ctx, fullTable); err != nil {
		return err
	}
	if err := r.getFromTable(ctx, incrTable); err != nil {
		return err
	}
	return nil
}

func (r *AdKV) getFromTable(ctx context.Context, table string) error {

	var lines int64
	result := r.db.Table(table).Select("COUNT(1)").Count(&lines)
	if result.Error != nil {
		return result.Error
	}

	maxPrimary := r.getMaxPrimary(table)

	pageResult := r.readPage(table, maxPrimary, pageSize)

	for _, ad := range pageResult {
		r.SetLine(ctx, ad)
	}
	return nil
}

func (r *AdKV) SetLine(ctx context.Context, ad *Ad) {

	fullAd, err := r.Cache.Get(ctx, ad.AdID)
	if err == nil && fullAd != nil && fullAd.MsgVersion >= ad.MsgVersion {
		return
	}

	ad.IsParseValid = ad.Parse(ctx)
	_ = r.Cache.Set(ctx, ad.AdID, ad)
}

func (r *AdKV) getMaxPrimary(table string) int64 {

	var maxPrimary int64
	_ = r.db.Table(table).Select(fmt.Sprintf("max(%s)", "ad_id")).Find(&maxPrimary)
	return maxPrimary
}

func (r *AdKV) readPage(table string, maxPrimary, pageSize int64) []*Ad {
	res := make([]*Ad, 0, pageReadLastCount)

	end := maxPrimary - pageReadLastCount
	for end < maxPrimary {

		start := end + 1
		ads := make([]*Ad, 0, pageSize)
		result := r.db.Table(table).Where("ad_id >= ?", start).Order("ad_id").Limit(int(pageSize)).Find(&ads)
		if result.Error == nil {
			res = append(res, ads...)

			end = ads[len(ads)-1].AdID
		}
		if end < start {
			break
		}
	}
	return res
}
