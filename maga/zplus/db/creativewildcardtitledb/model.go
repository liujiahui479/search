package creativewildcardtitledb

import "time"

type WildcardCreativeRelationModel struct {
	ID                    int64     `borm:"primary_key"`
	CreativeID            int64     `borm:"column:creative_id"`
	WildcardTitleID       int64     `borm:"column:wildcard_title_id"`
	WildcardTitleGlobalID int64     `borm:"column:wildcard_title_global_id"`
	WildcardTitle         string    `borm:"column:wildcard_title"`
	WordPackInfo          string    `borm:"column:word_pack_info"`
	CreatedAT             time.Time `borm:"readonly;column:created_at"`
	UpdatedAT             time.Time `borm:"readonly;column:updated_at"`
}

func (m *WildcardCreativeRelationModel) TableName() string {
	return "wildcard_creative_relation"
}

type WildcardTitleWordPackRelationModel struct {
	ID              int64     `borm:"primary_key"`
	WildcardTitleID int64     `borm:"column:wildcard_title_id"`
	WordPackID      int64     `borm:"column:word_pack_id"`
	CreatedAT       time.Time `borm:"readonly;column:created_at"`
	UpdatedAT       time.Time `borm:"readonly;column:updated_at"`
}

func (m *WildcardTitleWordPackRelationModel) TableName() string {
	return "wildcard_title_word_pack_relation"
}

type WordPackModel struct {
	ID           int64     `borm:"primary_key"`
	WordPackID   int64     `borm:"column:word_pack_id"`
	DefaultWord  string    `borm:"column:default_word"`
	WordPack     string    `borm:"column:word_pack"`
	WordPackType int8      `borm:"column:word_pack_type"`
	CreatedAT    time.Time `borm:"readonly;column:created_at"`
	UpdatedAT    time.Time `borm:"readonly;column:updated_at"`
}

func (m *WordPackModel) TableName() string {
	return "word_pack"
}
