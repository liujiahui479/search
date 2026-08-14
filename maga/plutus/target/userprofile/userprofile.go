package userprofile

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
)

const (
	redisKeyFmt  = "oneid_user_profile:%d"
	bucketPrefix = "plutus-adserver.userprofile"
)

// @TYPE: user
type ZmUserProfileLogic struct {
	Redis      redis.Client `inject:"userProfileRedis"`
	RedisCache redis.Client `inject:"userCacheRedis"`
}

func (l *ZmUserProfileLogic) ProcessUser(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
) error {
	oneID := plutusUser.PlutusUser(user.GetBizUser().Pandora).OneID
	if oneID == 0 {
		return nil
	}

	pandora := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora)

	key := fmt.Sprintf(redisKeyFmt, oneID)
	vals, err := l.Redis.HMGet(ctx, key, "game", "gender", "package", "package_7d", "package_ratio").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		statsd.Increment(bucketPrefix + ".error")
		return nil
	}

	if len(vals) > 0 && vals[0] != nil {
		gameStr, _ := vals[0].(string)
		var gameMap map[string]interface{}
		if json.Unmarshal([]byte(gameStr), &gameMap) == nil {
			tags := make([]string, 0, len(gameMap))
			for tag := range gameMap {
				tags = append(tags, tag)
			}
			pandora.GameTags = tags
			statsd.Increment(bucketPrefix + ".gametag.hit")
		} else {
			statsd.Increment(bucketPrefix + ".gametag.miss")
		}
	} else {
		statsd.Increment(bucketPrefix + ".gametag.miss")
	}

	if len(vals) > 1 && vals[1] != nil {
		genderStr, ok := vals[1].(string)
		if !ok {
			log.Warnf(ctx, "userprofile: gender is not string")
		}
		statsd.Increment(bucketPrefix + ".gender.hit" + "." + genderStr)
		if g, err := strconv.ParseInt(genderStr, 10, 64); err == nil {
			if gender := modelUser.Gender(g); gender != modelUser.GenderDefault {
				user.GetBizUser().Gender = gender
			}
		}
	} else {
		statsd.Increment(bucketPrefix + ".gender.miss")
	}

	if len(vals) > 2 && vals[2] != nil {
		pkgStr, _ := vals[2].(string)
		if pkgStr != "" {
			pandora.PackageTags = strings.Split(pkgStr, ",")
			statsd.Increment(bucketPrefix + ".package.hit")
		} else {
			statsd.Increment(bucketPrefix + ".package.miss")
		}
	} else {
		statsd.Increment(bucketPrefix + ".package.miss")
	}

	if len(vals) > 3 && vals[3] != nil {
		pkg7dStr, _ := vals[3].(string)
		if pkg7dStr != "" {
			pandora.Package7dTags = strings.Split(pkg7dStr, ",")
			statsd.Increment(bucketPrefix + ".package_7d.hit")
		} else {
			statsd.Increment(bucketPrefix + ".package_7d.miss")
		}
	} else {
		statsd.Increment(bucketPrefix + ".package_7d.miss")
	}

	if len(vals) > 4 && vals[4] != nil {
		ratioStr, _ := vals[4].(string)
		if ratioStr != "" {
			parts := strings.Split(ratioStr, ":")
			ratios := make([]float64, 0, len(parts))
			for _, p := range parts {
				if v, err := strconv.ParseFloat(p, 64); err == nil {
					ratios = append(ratios, v)
				} else {
					log.Warnf(ctx, "userprofile: parse package_ratio value=%s err=%v key=%s", p, err, key)
				}
			}
			pandora.PackageRatio = ratios
			statsd.Increment(bucketPrefix + ".package_ratio.hit")
		} else {
			statsd.Increment(bucketPrefix + ".package_ratio.miss")
		}
	} else {
		statsd.Increment(bucketPrefix + ".package_ratio.miss")
	}

	l.processUserCache(ctx, key, user, pandora)

	return nil
}

func (l *ZmUserProfileLogic) processUserCache(
	ctx context.Context,
	key string,
	user *model.FrameUser,
	pandora *plutusContext.Context,
) {
	cacheVals, err := l.RedisCache.HMGet(ctx, key, "age", "oppo_gender", "first_industry", "second_industry").Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		statsd.Increment(bucketPrefix + ".cache.error")
		return
	}

	if len(cacheVals) > 0 && cacheVals[0] != nil {
		ageStr, _ := cacheVals[0].(string)
		if age, parseErr := strconv.ParseInt(ageStr, 10, 64); parseErr == nil && age != 0 {
			user.GetBizUser().Age = age
			pandora.OppoAgeBucket = ageStr
			statsd.Increment(bucketPrefix + ".cache.age.hit")
		} else {
			statsd.Increment(bucketPrefix + ".cache.age.miss")
		}
	} else {
		statsd.Increment(bucketPrefix + ".cache.age.miss")
	}

	if len(cacheVals) > 1 && cacheVals[1] != nil {
		genderStr, ok := cacheVals[1].(string)
		if ok {
			pandora.OppoGender = genderStr
			statsd.Increment(bucketPrefix + ".cache.oppo_gender.hit." + genderStr)
			if g, parseErr := strconv.ParseInt(genderStr, 10, 64); parseErr == nil {
				if gender := modelUser.Gender(g); gender != modelUser.GenderDefault {
					user.GetBizUser().Gender = gender
				}
			}
		}
	} else {
		statsd.Increment(bucketPrefix + ".cache.oppo_gender.miss")
	}

	if len(cacheVals) > 2 && cacheVals[2] != nil {
		firstStr, _ := cacheVals[2].(string)
		if firstStr != "" {
			pandora.FirstIndustryTags = strings.Split(firstStr, ",")
			statsd.Increment(bucketPrefix + ".cache.first_industry.hit")
		} else {
			statsd.Increment(bucketPrefix + ".cache.first_industry.miss")
		}
	} else {
		statsd.Increment(bucketPrefix + ".cache.first_industry.miss")
	}

	if len(cacheVals) > 3 && cacheVals[3] != nil {
		secondStr, _ := cacheVals[3].(string)
		if secondStr != "" {
			pandora.SecondIndustryTags = strings.Split(secondStr, ",")
			statsd.Increment(bucketPrefix + ".cache.second_industry.hit")
		} else {
			statsd.Increment(bucketPrefix + ".cache.second_industry.miss")
		}
	} else {
		statsd.Increment(bucketPrefix + ".cache.second_industry.miss")
	}
}
