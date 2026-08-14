package embedding

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"time"

	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"

	"git.in.zhihu.com/ad-engine/tower/maga/plutus/target"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
)

const (
	timeout    = 80
	requestURL = "http://merger-rum-get.s4.svc.bceapp01.zhihu.com:8080/get?"
)

type response struct {
	Embedding []float32 `json:"embedding"`
}

// @TYPE: feature
type ContentEmbeddingLogic struct {
	*target.Logger

	HTTPClient *httpclient.Client `inject:"httpClient"`
}

func (c *ContentEmbeddingLogic) InitLogic(name string, config map[string]string) (any, error) {
	c.Logger = target.NewLogger(name, config)
	c.LogFunc = c.get
	return c, nil
}

func (c *ContentEmbeddingLogic) get(
	ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser,
) error {
	zoneID := requestCtx.GetBizContext().ZoneID
	if !slices.Contains([]int64{modelZone.AdZoneShortContainerAnswer, modelZone.AdZoneShortContainerArticle}, zoneID) {
		return nil
	}

	param, contentID := c.buildParam(requestCtx)
	if param == "" || contentID == "" {
		return nil
	}

	ctx2, cancel := context.WithTimeout(context.Background(), time.Millisecond*time.Duration(timeout))
	defer cancel()

	res, err := c.HTTPClient.Get(ctx2, requestURL+param, nil) //nolint:contextcheck
	if err != nil {
		return nil
	}

	var resp map[string]*response
	err = json.Unmarshal(res, &resp)
	if err != nil {
		return fmt.Errorf("contentEmbedding json unmarshal error: %w res:%s", err, string(res))
	}

	ebd := resp[contentID]
	if ebd == nil || len(ebd.Embedding) == 0 {
		return nil
	}

	plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContentEmbedding = ebd.Embedding
	return nil
}

func (c *ContentEmbeddingLogic) buildParam(requestCtx *model.FrameRequestContext) (string, string) {
	param := url.Values{}
	var contentID string
	param.Set("fields", "id,embedding")
	switch {
	case plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextQuestionID != 0:
		contentID = cast.ToString(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextQuestionID)
		param.Set("table", "question_title_aimoco_64d")
		param.Set("ids", contentID)
	case plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextArticleID != 0:
		contentID = cast.ToString(plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).ContextArticleID)
		param.Set("table", "article_title_aimoco_64d")
		param.Set("ids", contentID)
	default:
		return "", ""
	}
	return param.Encode(), contentID
}
