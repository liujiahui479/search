package appinstallationtargetingdb

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type APPTarget struct {
	Inc []string
	Exc []string
}

type AppInstallDB struct {
	DB *sql.DB `inject:"db"`

	data map[int64]*APPTarget
}

func (ai *AppInstallDB) InitKV(config map[string]string) (any, error) {
	var err error
	ai.data, err = ai.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new app install config DB error: %w", err)
	}
	go ai.asyncLoad()
	return ai, nil
}

func (ai *AppInstallDB) Get(advID int64) ([]string, []string) {
	if val := ai.data[advID]; val != nil {
		return val.Inc, val.Exc
	}
	return nil, nil
}

func (ai *AppInstallDB) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		data, err := ai.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async app install config error: %v", err)
			continue
		}
		ai.data = data
	}
}

func (ai *AppInstallDB) load(ctx context.Context) (map[int64]*APPTarget, error) {
	rows, err := ai.DB.QueryContext(ctx, `SELECT  advertiser_ids, targeted_packages, excluded_packages FROM app_installation_targeting_config WHERE stat = 1`)
	if err != nil {
		return nil, fmt.Errorf("execute app install config sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return nil, fmt.Errorf("query app install config error: %w", err)
	}

	data := make(map[int64]*APPTarget, len(ai.data)+1)

	for rows.Next() {
		var advs, incs, excs sql.NullString
		if err := rows.Scan(&advs, &incs, &excs); err != nil {
			return nil, fmt.Errorf("scan app install config error: %w", err)
		}
		if !advs.Valid || advs.String == "" {
			continue
		}

		var adv, inc, exc []string
		if incs.Valid && incs.String != "" {
			if e := json.Unmarshal([]byte(incs.String), &inc); e != nil {
				log.Errorf(ctx, "app install config unmarshal incs [%s] error: %s", incs.String, e.Error())
				continue
			}
		}
		if excs.Valid && excs.String != "" {
			if e := json.Unmarshal([]byte(excs.String), &exc); e != nil {
				log.Errorf(ctx, "app install config unmarshal excs [%s] error: %s", excs.String, e.Error())
				continue
			}
		}
		if len(inc) == 0 && len(exc) == 0 {
			continue
		}

		if e := json.Unmarshal([]byte(advs.String), &adv); e != nil {
			log.Errorf(ctx, "app install config unmarshal advs [%s] error: %s", advs.String, e.Error())
			continue
		}

		target := &APPTarget{
			Inc: inc,
			Exc: exc,
		}
		for _, str := range adv {
			if id, e := strconv.ParseInt(str, 10, 64); e != nil {
				log.Errorf(ctx, "app install config parse id [%s] error: %s", str, e.Error())
			} else {
				data[id] = target
			}
		}
	}
	return data, nil
}
