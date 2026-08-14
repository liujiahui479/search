package item

import (
	"git.in.zhihu.com/one-rpc-go/grpc-tag-core/tag_core"
	"git.in.zhihu.com/pb-go/feature-schema-proto/feature/content"
	"git.in.zhihu.com/pb-go/feature-schema-proto/serving"
)

type ContentData struct {
	TagValue   string
	Level      string
	Score      float64
	ParentID   int64
	AuthorID   int64
	Tags       map[int64]struct{}
	TagProfile *tag_core.ObjectProfile

	ControlType float64
	FeatureInfo *serving.FeatureInfo
	Meta        *FeedMeta

	EmbeddingFeature *content.ZplusSearchItem
}

func (c *ContentData) GetTags() map[int64]struct{} {
	return c.Tags
}

func (c *ContentData) GetTagProfile() *tag_core.ObjectProfile {
	if c != nil && c.TagProfile != nil {
		return c.TagProfile
	}

	c.TagProfile = &tag_core.ObjectProfile{}
	return c.TagProfile
}

func (c *ContentData) GetFeatureInfo() *serving.FeatureInfo {
	if c != nil && c.FeatureInfo != nil {
		return c.FeatureInfo
	}

	c.FeatureInfo = &serving.FeatureInfo{}
	return c.FeatureInfo
}

func (c *ContentData) GetTagValue() string {
	return c.TagValue
}

func (c *ContentData) GetLevel() string {
	return c.Level
}

func (c *ContentData) GetScore() float64 {
	return c.Score
}

func (c *ContentData) GetParentID() int64 {
	return c.ParentID
}

func (c *ContentData) GetAuthorID() int64 {
	return c.AuthorID
}

func (c *ContentData) GetControlType() float64 {
	return c.ControlType
}

func (c *ContentData) GetMeta() *FeedMeta {
	if c != nil && c.Meta != nil {
		return c.Meta
	}
	c.Meta = &FeedMeta{}
	return c.Meta
}

func (c *ContentData) GetEmbeddingFeature() *content.ZplusSearchItem {
	if c != nil && c.EmbeddingFeature != nil {
		return c.EmbeddingFeature
	}
	c.EmbeddingFeature = &content.ZplusSearchItem{}
	return c.EmbeddingFeature
}
