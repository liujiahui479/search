package effectuserdb

import (
	"context"
	"fmt"

	"git.in.zhihu.com/go/base/redis"

	"github.com/chenyanchen/db"
	"github.com/spf13/cast"
)

const redisKeyFmt = "ad-effect:user:%d"

var userEffectRollingRedisFields = []string{
	"view_1d", "view_3d", "view_7d", "view_30d",
	"click_1d", "click_3d", "click_7d", "click_30d",
	"install_1d", "install_3d", "install_7d", "install_30d",
	"payment_1d", "payment_3d", "payment_7d", "payment_30d",
	"payment_amt_1d", "payment_amt_3d", "payment_amt_7d", "payment_amt_30d",
	"is_install_1d", "is_install_3d", "is_install_7d", "is_install_30d",
	"is_payment_1d", "is_payment_3d", "is_payment_7d", "is_payment_30d",
}

type UserEffectRollingStats struct {
	View1D, View3D, View7D, View30D                         int64
	Click1D, Click3D, Click7D, Click30D                     int64
	Install1D, Install3D, Install7D, Install30D             int64
	Payment1D, Payment3D, Payment7D, Payment30D             int64
	PaymentAmt1D, PaymentAmt3D, PaymentAmt7D, PaymentAmt30D float64
	IsInstall1D, IsInstall3D, IsInstall7D, IsInstall30D     int64
	IsPayment1D, IsPayment3D, IsPayment7D, IsPayment30D     int64
}

type UserEffectRollingKV struct {
	RedisClient redis.Client `inject:"Redis"`
}

func (k *UserEffectRollingKV) InitKV(config map[string]string) (any, error) {
	return k, nil
}

func (k *UserEffectRollingKV) Get(ctx context.Context, userID int64) (*UserEffectRollingStats, error) {
	key := fmt.Sprintf(redisKeyFmt, userID)
	m, err := k.RedisClient.HMGet(ctx, key, userEffectRollingRedisFields...).Result()
	if err != nil {
		return nil, err
	}
	if len(m) != len(userEffectRollingRedisFields) {
		return nil, db.ErrNotFound
	}
	return &UserEffectRollingStats{
		View1D:        cast.ToInt64(m[0]),
		View3D:        cast.ToInt64(m[1]),
		View7D:        cast.ToInt64(m[2]),
		View30D:       cast.ToInt64(m[3]),
		Click1D:       cast.ToInt64(m[4]),
		Click3D:       cast.ToInt64(m[5]),
		Click7D:       cast.ToInt64(m[6]),
		Click30D:      cast.ToInt64(m[7]),
		Install1D:     cast.ToInt64(m[8]),
		Install3D:     cast.ToInt64(m[9]),
		Install7D:     cast.ToInt64(m[10]),
		Install30D:    cast.ToInt64(m[11]),
		Payment1D:     cast.ToInt64(m[12]),
		Payment3D:     cast.ToInt64(m[13]),
		Payment7D:     cast.ToInt64(m[14]),
		Payment30D:    cast.ToInt64(m[15]),
		PaymentAmt1D:  cast.ToFloat64(m[16]),
		PaymentAmt3D:  cast.ToFloat64(m[17]),
		PaymentAmt7D:  cast.ToFloat64(m[18]),
		PaymentAmt30D: cast.ToFloat64(m[19]),
		IsInstall1D:   cast.ToInt64(m[20]),
		IsInstall3D:   cast.ToInt64(m[21]),
		IsInstall7D:   cast.ToInt64(m[22]),
		IsInstall30D:  cast.ToInt64(m[23]),
		IsPayment1D:   cast.ToInt64(m[24]),
		IsPayment3D:   cast.ToInt64(m[25]),
		IsPayment7D:   cast.ToInt64(m[26]),
		IsPayment30D:  cast.ToInt64(m[27]),
	}, nil
}

func (k *UserEffectRollingKV) Set(_ context.Context, _ int64, _ *UserEffectRollingStats) error {
	panic("not implemented")
}

func (k *UserEffectRollingKV) Del(_ context.Context, _ int64) error {
	panic("not implemented")
}
