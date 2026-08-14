package bidcoefficientdb

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/spf13/cast"
)

type PosCoefficient struct {
	Default float64
	Bundle  map[string]float64
}

type ChannelCoefficient struct {
	Default float64
	Pos     map[string]*PosCoefficient
	Bundle  map[string]float64
}

type BidCoefficientDB struct {
	DB *sql.DB `inject:"db"`

	coefficient map[int64]map[int64]map[int64]*ChannelCoefficient
}

func (bc *BidCoefficientDB) InitKV(config map[string]string) (any, error) {
	var err error
	bc.coefficient, err = bc.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new bid coefficient DB error: %w", err)
	}
	go bc.asyncLoad()
	return bc, nil
}

func (bc *BidCoefficientDB) Get(zoneID int64, channelID int64, advID int64, pos string, bundle string) (float64, bool) {
	advCfft := bc.coefficient[zoneID][channelID][advID]
	if advCfft == nil {
		return 0, false
	}
	if len(advCfft.Pos) == 0 && len(advCfft.Bundle) == 0 {
		return advCfft.Default, advCfft.Default > 0
	} else if len(advCfft.Pos) > 0 {
		posCfft := advCfft.Pos[pos]
		if posCfft == nil {
			return 0, false
		}
		if len(posCfft.Bundle) == 0 {
			return posCfft.Default, posCfft.Default > 0
		}
		val, ok := posCfft.Bundle[bundle]
		return val, ok
	} else if len(advCfft.Bundle) > 0 {
		val, ok := advCfft.Bundle[bundle]
		return val, ok
	}
	return 0, false
}

func (cf *BidCoefficientDB) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		ccft, err := cf.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load bid coefficient error: %v", err)
			continue
		}
		cf.coefficient = ccft
	}
}

func (bc *BidCoefficientDB) load(ctx context.Context) (map[int64]map[int64]map[int64]*ChannelCoefficient, error) {
	rows, err := bc.DB.QueryContext(ctx, `SELECT   zone_id, channel_id, advertiser_id, pos_ids, package_names, coefficient FROM bid_coefficient_config WHERE stat = 1`)
	if err != nil {
		return nil, fmt.Errorf("execute bid coefficient sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query bid coefficient error: %w", err)
	}

	channelCoefficient := make(map[int64]map[int64]map[int64]*ChannelCoefficient, len(bc.coefficient)+1)

	for rows.Next() {
		var zoneID, channelID, advID sql.NullInt64
		var posIDs, bundleIDs sql.NullString
		var coefficient sql.NullFloat64
		if err := rows.Scan(&zoneID, &channelID, &advID, &posIDs, &bundleIDs, &coefficient); err != nil {
			return nil, fmt.Errorf("scan bid coefficient error: %w", err)
		}
		bc.parseData(ctx, channelCoefficient, zoneID, channelID, advID, posIDs, bundleIDs, coefficient)
	}
	return channelCoefficient, nil
}

func (bc *BidCoefficientDB) parseData(ctx context.Context, channelCoefficient map[int64]map[int64]map[int64]*ChannelCoefficient,
	zoneID sql.NullInt64, channelID sql.NullInt64, advID sql.NullInt64,
	posIDs sql.NullString, bundleIDs sql.NullString, coefficient sql.NullFloat64) {
	if !zoneID.Valid || !channelID.Valid || !advID.Valid || !coefficient.Valid {
		return
	}
	coeff := coefficient.Float64
	zone := zoneID.Int64
	channel := channelID.Int64
	adv := advID.Int64

	cct := &ChannelCoefficient{}

	var pos []int64
	if posIDs.Valid && posIDs.String != "" {
		if e := json.Unmarshal([]byte(posIDs.String), &pos); e != nil {
			log.Errorf(ctx, "parse bid coefficient pos error: %s", e.Error())
			return
		}
	}

	var bundle []string
	if bundleIDs.Valid && bundleIDs.String != "" {
		if e := json.Unmarshal([]byte(bundleIDs.String), &bundle); e != nil {
			log.Errorf(ctx, "parse bid coefficient bundle error: %s", e.Error())
			return
		}
	}

	if len(pos) == 0 {
		if len(bundle) == 0 {
			cct.Default = coeff
		} else {
			cct.Bundle = make(map[string]float64, len(bundle))
			for _, b := range bundle {
				cct.Bundle[b] = coeff
			}
		}
	} else {
		pct := &PosCoefficient{}
		if len(bundle) == 0 {
			pct.Default = coeff
		} else {
			pct.Bundle = make(map[string]float64, len(bundle))
			for _, b := range bundle {
				pct.Bundle[b] = coeff
			}
		}
		cct.Pos = make(map[string]*PosCoefficient, len(pos))
		for _, p := range pos {
			cct.Pos[cast.ToString(p)] = pct
		}
	}

	channelCoeff := channelCoefficient[zone]
	if channelCoeff == nil {
		channelCoeff = make(map[int64]map[int64]*ChannelCoefficient, 1)
		channelCoefficient[zone] = channelCoeff
	}
	advCoeff := channelCoeff[channel]
	if advCoeff == nil {
		advCoeff = make(map[int64]*ChannelCoefficient)
		channelCoeff[channel] = advCoeff
	}
	advCoeff[adv] = cct
}
