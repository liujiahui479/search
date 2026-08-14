package zhuhutemplatedb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/template"
	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

type MysqlKV struct {
	DB           *sql.DB `inject:"db"`
	templateData map[Key]*template.ZhiHuTemplate
}

func (m *MysqlKV) InitKV(_ map[string]string) (any, error) {
	data, err := m.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new adx template db error: %w", err)
	}
	m.templateData = data
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, key Key) (*template.ZhiHuTemplate, error) {
	val := m.templateData[Key{
		System:       key.System,
		TemplateName: key.TemplateName,
	}]
	return val, nil
}

func (m *MysqlKV) Set(_ context.Context, _ Key, _ *template.ZhiHuTemplate) error {
	panic("not implemented")
}

func (m *MysqlKV) Del(_ context.Context, _ Key) error {
	panic("not implemented")
}

func (m *MysqlKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		ctx := context.Background()
		result, err := m.load(ctx)
		if err != nil {
			log.Errorf(ctx, "load adx template error: %s", err)
			continue
		}
		m.templateData = result
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[Key]*template.ZhiHuTemplate, error) {
	rows, err := m.DB.QueryContext(ctx, `select id, system, name, display_name, asset_spec, client_version, info, style, new_style, ad_verb, status from zhihu_template  where status=1`)
	if err != nil {
		return nil, fmt.Errorf("execute adx template sql error: %w", err)
	}
	defer rows.Close()
	if rows.Err() != nil {
		return nil, fmt.Errorf("query adx template error: %w", rows.Err())
	}
	data := make(map[Key]*template.ZhiHuTemplate)
	for rows.Next() {
		item := &template.ZhiHuTemplate{}
		item.Info = &template.Info{}
		var assetSpec, clientVersion, style, newStyle, adVerb, info sql.NullString
		err = rows.Scan(&item.ID, &item.System, &item.Name, &item.DisplayName, &assetSpec, &clientVersion, &info, &style, &newStyle, &adVerb, &item.Status)
		if err != nil {
			return nil, err
		}
		if assetSpec.Valid && assetSpec.String != "" {
			err = json.Unmarshal(byteconv.StringToBytes(assetSpec.String), &item.AssetSpec)
			if err != nil {
				log.Errorf(ctx, "unmarshal asset spec error: %s id:%d", err, item.ID)
			}
		}
		if clientVersion.Valid && clientVersion.String != "" {
			err = json.Unmarshal(byteconv.StringToBytes(clientVersion.String), &item.ClientVersion)
			if err != nil {
				log.Errorf(ctx, "unmarshal client version error: %s id:%d", err, item.ID)
			}
		}
		if info.Valid && info.String != "" {
			err = json.Unmarshal(byteconv.StringToBytes(info.String), &item.Info)
			if err != nil {
				log.Errorf(ctx, "unmarshal info error: %s id:%d", err, item.ID)
			}
		}
		if style.Valid {
			item.Style = style.String
		}
		if newStyle.Valid {
			item.NewStyle = newStyle.String
		}
		if adVerb.Valid {
			item.AdVerb = adVerb.String
		}
		data[Key{System: item.System, TemplateName: item.Name}] = item
	}
	return data, nil
}
