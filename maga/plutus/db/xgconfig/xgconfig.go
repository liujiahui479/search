package xgconfig

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type PkgTargetInfo struct {
	PosID string   `json:"posId"`
	Pkgs  []string `json:"pkgs"`
}
type PkgTargetConfig struct {
	CustomerIDs string           `json:"customerIds"`
	TargetType  int              `json:"targetType"`
	Targets     []*PkgTargetInfo `json:"targets"`
}

type XGConfig struct {
	DB *sql.DB `inject:"db"`

	dRetentionConfig         map[int64]*DRetentionConfig
	newInstallRetargetConfig map[int64]*NewInstallRetargetConfig
	userZonePackageBlack     map[int64]map[string][]string
	userZonePackageWhite     map[int64]map[string][]string
}

func (xc *XGConfig) InitKV(config map[string]string) (any, error) {
	e := xc.load(context.Background())
	if e != nil {
		return nil, fmt.Errorf("load xg config error: %s", e.Error())
	}
	go xc.asyncLoad()
	return xc, nil
}

func (xc *XGConfig) DRetentionConfig() map[int64]*DRetentionConfig {
	return xc.dRetentionConfig
}

func (xc *XGConfig) NewInstallRetargetConfig() map[int64]*NewInstallRetargetConfig {
	return xc.newInstallRetargetConfig
}

func (xc *XGConfig) UserZonePackageBlack() map[int64]map[string][]string {
	return xc.userZonePackageBlack
}

func (xc *XGConfig) UserZonePackageWhite() map[int64]map[string][]string {
	return xc.userZonePackageWhite
}

func (xc *XGConfig) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		err := xc.load(ctx)
		if err != nil {
			log.Errorf(ctx, "async load xg config error: %v", err)
			continue
		}
	}
}

func (xc *XGConfig) load(ctx context.Context) error {
	rows, err := xc.DB.QueryContext(ctx, `SELECT   category, config_data FROM xgop_config WHERE stat = 1`)
	if err != nil {
		return fmt.Errorf("execute xg config sql error: %w", err)
	}
	defer rows.Close()

	if rows.Err() != nil {
		return fmt.Errorf("query xg config error: %w", err)
	}

	dRetentionConfig := make(map[int64]*DRetentionConfig, len(xc.dRetentionConfig)+1)
	userZonePackageBlack := make(map[int64]map[string][]string, len(xc.userZonePackageBlack)+1)
	userZonePackageWhite := make(map[int64]map[string][]string, len(xc.userZonePackageWhite)+1)
	newInstallRetargetConfig := make(map[int64]*NewInstallRetargetConfig, len(xc.newInstallRetargetConfig)+1)
	for rows.Next() {
		var category, configData sql.NullString
		if err := rows.Scan(&category, &configData); err != nil {
			return fmt.Errorf("scan xg config error: %w", err)
		}
		if !category.Valid || !configData.Valid {
			continue
		}
		switch category.String {
		case "dRetentionConfig":
			xc.parseDRetention(ctx, configData.String, dRetentionConfig)
		case "pkgTargetConfig":
			xc.parsePkgTarget(ctx, configData.String, userZonePackageBlack, userZonePackageWhite)
		case "installActiveConfig":
			xc.parseInstallActive(ctx, configData.String, newInstallRetargetConfig)
		default:

		}
	}
	xc.dRetentionConfig = dRetentionConfig
	xc.userZonePackageBlack = userZonePackageBlack
	xc.userZonePackageWhite = userZonePackageWhite
	xc.newInstallRetargetConfig = newInstallRetargetConfig
	return nil
}

func (xc *XGConfig) parseDRetention(ctx context.Context, configData string, data map[int64]*DRetentionConfig) {
	config := &DRetentionConfig{}
	err := json.Unmarshal([]byte(configData), config)
	if err != nil {
		log.Errorf(ctx, "xg config parse dretention config error: %s", err.Error())
		return
	}
	data[config.ProductUUID] = config
}

func (xc *XGConfig) parsePkgTarget(ctx context.Context, configData string, userZonePackageBlack map[int64]map[string][]string, userZonePackageWhite map[int64]map[string][]string) {
	var config PkgTargetConfig
	if err := json.Unmarshal([]byte(configData), &config); err != nil {
		log.Errorf(ctx, "xg config parse pkg target config error: %s", err.Error())
		return
	}

	if strings.TrimSpace(config.CustomerIDs) == "" {
		log.Errorf(ctx, "xg config parse pkg target config customer ids is empty")
		return
	}

	var dest map[int64]map[string][]string
	switch config.TargetType {
	case 1:
		dest = userZonePackageWhite
	case 2:
		dest = userZonePackageBlack
	default:
		log.Errorf(ctx, "xg config parse pkg target config target is invalid: %d", config.TargetType)
		return
	}

	pkgPosMap := make(map[string][]string, len(config.Targets))
	for _, target := range config.Targets {
		if target == nil {
			continue
		}
		pkgPosMap[target.PosID] = target.Pkgs
	}

	for _, customerID := range strings.Split(config.CustomerIDs, ",") {
		customerID = strings.TrimSpace(customerID)
		if customerID == "" {
			continue
		}
		cid, err := strconv.ParseInt(customerID, 10, 64)
		if err != nil {
			log.Errorf(ctx, "xg config parse pkg target config customer id [%s] error: %s", customerID, err.Error())
			continue
		}
		dest[cid] = pkgPosMap
	}

}

func (xc *XGConfig) parseInstallActive(ctx context.Context, configData string, data map[int64]*NewInstallRetargetConfig) {
	config := &NewInstallRetargetConfig{}
	err := json.Unmarshal([]byte(configData), config)
	if err != nil {
		log.Errorf(ctx, "xg config parse install active config error: %s", err.Error())
		return
	}
	data[config.ProductUUID] = config
}
