package imagestyledb

import (
	"context"
	"errors"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
)

type ImageStyleKV struct {
	Rdb    redis.Client `inject:"redis"`
	Prefix string       `inject:"imageStylePrefix"`

	imageBestStyle map[int64]MixStyle
}

func NewImageStyleKV(rdb redis.Client, prefix string) *ImageStyleKV {
	res := &ImageStyleKV{
		Rdb:            rdb,
		Prefix:         prefix,
		imageBestStyle: make(map[int64]MixStyle),
	}
	err := res.getData()
	if err != nil {
		log.Errorf(context.Background(), "ImageStyleKV update failed: %v", err)
	}
	go res.update()
	return res
}

func (r *ImageStyleKV) InitKV(config map[string]string) (any, error) {
	err := r.getData()
	if err != nil {
		log.Errorf(context.Background(), "ImageStyleKV update failed: %v", err)
	}
	go r.update()
	return r, nil
}

func (r *ImageStyleKV) Get(ctx context.Context, creativeID int64) (MixStyle, error) {
	if val, ok := r.imageBestStyle[creativeID]; ok {
		return val, nil
	}
	return MixStyle{ID: "", Style: content.ImageShowMode_UNKNOWN_MODE}, errors.New("image style not found")
}

func (r *ImageStyleKV) Set(ctx context.Context, k int64, v MixStyle) error {

	panic("implement me")
}

func (r *ImageStyleKV) Del(ctx context.Context, k int64) error {

	panic("implement me")
}

func (r *ImageStyleKV) update() {
	for {
		var baseDuration int64 = 50
		var rangeDuration int64 = 10
		time.Sleep(time.Second * time.Duration(baseDuration+rand.Int63n(rangeDuration)))
		err := r.getData()
		if err != nil {
			log.Errorf(context.Background(), "ImageStyleKV update failed: %v", err)
		}
	}
}

func (r *ImageStyleKV) getData() error {
	ctx := context.Background()

	styles := make(map[int64]MixStyle)
	var cur uint64 = 0
	errCount := 0
	maxErrCount := 5
	for errCount <= maxErrCount {
		var scanCount int64 = 2000
		tempStyles, newCur, err := r.Rdb.HScan(ctx, r.Prefix, cur, "*", scanCount).Result()
		if err != nil {
			log.Errorf(ctx, "best_style get_data fail, error:%v", err)
			errCount++
			continue
		}
		if len(tempStyles)%2 != 0 {
			log.Errorf(ctx, "invalid best_style data length: %d", len(tempStyles))
			errCount++
			continue
		}

		for i := 0; i < len(tempStyles); i += 2 {
			creativeID, err := strconv.ParseInt(tempStyles[i], 10, 64)
			if err != nil {
				log.Errorf(ctx, "failed to parse creative ID: %s", tempStyles[i])
				continue
			}

			splittedValue := strings.Split(tempStyles[i+1], ":")

			imageStyle, err := strconv.Atoi(splittedValue[0])
			if err != nil {
				log.Errorf(ctx, "failed to parse show mode: %s", tempStyles[i+1])
				continue
			}

			mixID := splittedValue[1]

			styles[creativeID] = MixStyle{
				Style: content.ImageShowMode(imageStyle),
				ID:    mixID,
			}
		}

		if newCur == 0 {
			r.imageBestStyle = styles
			break
		}
		cur = newCur
	}
	if errCount > maxErrCount {
		return errors.New("failed to get data")
	}
	return nil
}
