package adxtemplaterelation

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/adx/model/mysql/template"
)

type MysqlKV struct {
	DB           *sql.DB `inject:"db"`
	templateData map[Key]*template.AdxTemplateRelation
}

func (m *MysqlKV) InitKV(_ map[string]string) (any, error) {
	data, err := m.load(context.Background())
	if err != nil {
		return nil, fmt.Errorf("new adx template relation db error: %w", err)
	}
	m.templateData = data
	go m.asyncLoad()
	return m, nil
}

func (m *MysqlKV) Get(_ context.Context, key Key) (string, error) {
	val := m.templateData[key]
	if val != nil {
		return val.TemplateName, nil
	}
	return "", nil
}

func (m *MysqlKV) Set(_ context.Context, _ Key, _ string) error {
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
			log.Errorf(ctx, "load adx template relation error: %s", err)
			continue
		}
		m.templateData = result
	}
}

func (m *MysqlKV) load(ctx context.Context) (map[Key]*template.AdxTemplateRelation, error) {
	rows, err := m.DB.QueryContext(ctx, `SELECT id, adx_template_id, ad_zone_id, system, location, template_name,status from adx_template_relation where status=1`)
	if err != nil {
		return nil, fmt.Errorf("execute adx template relation sql error: %w", err)
	}
	defer rows.Close()
	if rows.Err() != nil {
		return nil, fmt.Errorf("query adx template relation error: %w", rows.Err())
	}
	data := make(map[Key]*template.AdxTemplateRelation)
	for rows.Next() {
		item := &template.AdxTemplateRelation{}
		var locationNull sql.NullString
		err = rows.Scan(&item.ID, &item.AdxTemplateID, &item.AdZoneID, &item.System, &locationNull, &item.TemplateName, &item.Status)
		if locationNull.Valid {
			item.Location = locationNull.String
		}
		if err != nil {
			return nil, err
		}
		data[Key{
			System:        item.System,
			ZoneID:        item.AdZoneID,
			AdxTemplateID: item.AdxTemplateID,
			Location:      item.Location,
		}] = item
	}
	return data, nil
}
