package thirdencryptdb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/db/thirdencryptdb/encryptor"
	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/adxdsp"
)

type EncryptKV struct {
	ThirdKeyConfig  map[int64]*encryptor.ThirdKeyConfig `inject:"third_key"`
	DB              *sql.DB                             `inject:"db"`
	thirdEncryptors map[int64]encryptor.ThirdEncryptor
}

func (r *EncryptKV) InitKV(_ map[string]string) (any, error) {
	thirdEncryptors, err := r.load(context.Background())
	if err != nil {
		return nil, err
	}
	r.thirdEncryptors = thirdEncryptors
	go r.asyncLoad()
	return r, nil
}

func (r *EncryptKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		result, err := r.load(ctx)
		if err != nil {
			log.Errorf(ctx, "load adx zone error: %s", err)
			continue
		}
		r.thirdEncryptors = result
	}
}

func (r *EncryptKV) load(ctx context.Context) (map[int64]encryptor.ThirdEncryptor, error) {
	thirdEncryptors, err := r.newEncryptor()
	if err != nil {
		return nil, err
	}
	query := `SELECT id,encrypt_key,encrypt_crc from adx_dsp  where transfer_class='rtb'`
	rows, err := r.DB.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("execute adx zone sql error: %w", err)
	}
	defer rows.Close()
	if rows.Err() != nil {
		return nil, fmt.Errorf("query adx zone error: %w", rows.Err())
	}
	for rows.Next() {
		var dspID int64
		var encryptKey, encryptCrc string
		err = rows.Scan(&dspID, &encryptKey, &encryptCrc)
		if err != nil {
			return nil, err
		}
		if encryptKey == "" || encryptCrc == "" {
			log.Errorf(context.Background(), "new third zhihu key is empty")
			continue
		}
		thirdEncryptors[dspID] = encryptor.NewZhihuEncrypt(&encryptor.ThirdKeyConfig{
			EKey: encryptKey,
			IKey: encryptCrc,
		})
	}
	return thirdEncryptors, nil
}

func (r *EncryptKV) Get(_ context.Context, dspID int64) (func(price int64) string, error) {
	thirdEncryptor, ok := r.thirdEncryptors[dspID]
	if !ok {
		return nil, fmt.Errorf("unkonw dsp %d", dspID)
	}
	return thirdEncryptor.ThirdEncryptPrice, nil
}

func (r *EncryptKV) Set(_ context.Context, _ int64, _ func(price int64) string) error {
	return nil
}

func (r *EncryptKV) Del(_ context.Context, _ int64) error {
	return nil
}

func (r *EncryptKV) newEncryptor() (map[int64]encryptor.ThirdEncryptor, error) {
	thirdEncryptors := make(map[int64]encryptor.ThirdEncryptor)
	thirdEncryptors[adxdsp.DspIDTTD] = encryptor.NewTTDEncrypt()
	thirdEncryptors[adxdsp.DspIDHonor] = encryptor.NewHonor()
	thirdEncryptors[adxdsp.DspIDTTDBrand] = encryptor.NewTTDEncrypt()
	thirdEncryptors[adxdsp.DspIDHuaWei] = encryptor.NewHuaWeiEncrypt()
	thirdEncryptors[adxdsp.TDspIDHuiChuan] = encryptor.NewHuiChuanEncrypt()
	thirdEncryptors[adxdsp.DspIDTTanx] = encryptor.NewTanxEncrypt()
	thirdEncryptors[adxdsp.DspIDKuaiShou] = encryptor.NewKuaiShouEncrypt()
	thirdEncryptors[adxdsp.DspIDOppo] = encryptor.NewOPPOEncrypt()
	thirdEncryptors[adxdsp.DspIDPDD] = encryptor.NewPDDEncrypt()
	thirdEncryptors[adxdsp.DspIDPDDOld] = encryptor.NewPDDEncrypt()
	for dspID, cfg := range r.ThirdKeyConfig {
		switch dspID {
		case adxdsp.DspIDPangolin:
			thirdEncryptors[adxdsp.DspIDPangolin] = encryptor.NewPangolinEncrypt(cfg)
		case adxdsp.DspIDYouLianghui:
			thirdEncryptors[adxdsp.DspIDYouLianghui] = encryptor.NewYouLianghuiEncrypt(cfg)
		case adxdsp.DspIDJingDong:
			thirdEncryptors[adxdsp.DspIDJingDong] = encryptor.NewJingDongEncrypt(cfg)
		case adxdsp.DspIDJuLang:
			thirdEncryptors[adxdsp.DspIDJuLang] = encryptor.NewJuLangEncrypt(cfg)
		case adxdsp.DspIDMeiTuan:
			thirdEncryptors[adxdsp.DspIDMeiTuan] = encryptor.NewMeiTuanEncrypt(cfg)
		case adxdsp.DspIDBaiQingteng:
			thirdEncryptors[adxdsp.DspIDBaiQingteng] = encryptor.NewBaiQingtengEncrypt(cfg)
		case adxdsp.DspIDYongZeng:
			thirdEncryptors[adxdsp.DspIDYongZeng] = encryptor.NewYongZengEncrypt(cfg)
		default:
			return nil, fmt.Errorf("unkonw dsp %d", dspID)
		}
	}
	return thirdEncryptors, nil
}
