package table

import (
	"gorm.io/gorm"
)

type Graph struct {
	ID           int64      `gorm:"primaryKey;not null;comment:'主键ID'" json:"id"`
	ConfigID     int64      `gorm:"type:bigint;index:idx_config;not null;default:0;comment:'配置ID'" json:"config_id"`
	BusinessName string     `gorm:"type:varchar;not null;default:;comment:'业务线'" json:"business_name"`
	Graph        *NodeGraph `gorm:"type:json;column:graphs;serializer:json;not null;comment:'图json值'" json:"graphs"`
}

func (*Graph) TableName() string {
	return "graph"
}

func (r *Graph) BeforeCreate(tx *gorm.DB) (err error) {

	if r.Graph == nil {
		r.Graph = &NodeGraph{}
	}
	return
}
