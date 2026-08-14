package predict

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/fill/similar"
	"git.in.zhihu.com/ad-engine/tower/maga/util/slices"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"git.in.zhihu.com/go/cafe/config"
	"git.in.zhihu.com/pb-go/zai-proto/ai/content"
)

const (
	SEP = "\u001F"
)

type PredictWithCtxItemsRelevanceLogic struct {
	*mapping.Paginator
	Rdb         redis.Client   `inject:"PrerankRedis"`
	KafkaClient kafka.Producer `inject:"kafkaProducer"`
}

func NewPredictWithCtxItemsRelevanceLogic(name string, config map[string]string, rdb redis.Client, kclient kafka.Producer) *PredictWithCtxItemsRelevanceLogic {
	logic := &PredictWithCtxItemsRelevanceLogic{
		Paginator:   mapping.NewPaginator(name, config),
		Rdb:         rdb,
		KafkaClient: kclient,
	}
	logic.Func = logic.process
	return logic
}

func (p *PredictWithCtxItemsRelevanceLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.Func = p.process
	return p, nil
}

func (p *PredictWithCtxItemsRelevanceLogic) process(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	bizContext := zplusContext.ZplusContext3(requestCtx)
	items = bizContext.Internal.PrerankItems

	statsd.Gauge(strings.Join([]string{"zplus_engine.predict_ctx.item_size", bizContext.Features.QueryInfo.PrerankModelNameVersion}, "."), float64(len(items)))

	fn := func(pageItems []*model.FrameItem) []*model.FrameItem {
		_, err := p.bizMappingOnce(ctx, requestCtx, user, pageItems)
		if err != nil {
			log.Errorf(ctx, "predict Relevance: %v", err)
		}
		return pageItems
	}
	pageSize := config.GetIntByNamespace("application", "predict_page_size", PAGE_SIZE)
	ret := slices.PaginateWithRet(items, pageSize, fn)

	return ret, nil
}

func (p *PredictWithCtxItemsRelevanceLogic) bizMappingOnce(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if len(items) == 0 {
		return items, nil
	}

	bizContext := zplusContext.ZplusContext3(requestCtx)

	keyList := make([]string, 0, len(items))
	noEmbeddingKeyList := make([]string, 0, len(items))
	for _, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		key := p.generateKey(bizContext, bizItem, p.cleanText(bizItem.GetBusiness().AiTitleString))
		if key == "" {
			log.Errorf(ctx, "prerank_relevance_key_error")
		}
		keyList = append(keyList, key)
	}

	docEmbeddingList, err := p.Rdb.MGet(ctx, keyList...).Result()

	if errors.Is(err, redis.Nil) {
		log.Warnf(ctx, "key not exists keys    %v", keyList)
	} else if err != nil {
		log.Errorf(ctx, "Failed to obtain the docEmbedding from redis    %v", err)
		return nil, err
	} else if len(docEmbeddingList) != len(items) {
		log.Errorf(ctx, "docEmbeddingList length mismatch    %v    %v", len(items), len(docEmbeddingList))
		return nil, err
	}

	for i, item := range items {
		bizItem := zplusItem.ZplusItem3(item)
		tempKey := keyList[i]

		embeddingStr, ok := docEmbeddingList[i].(string)
		if !ok || embeddingStr == "" {
			noEmbeddingKeyList = append(noEmbeddingKeyList, tempKey)
			continue
		}

		embedding := p.parseStringToFloat32(embeddingStr)

		if len(embedding) > 0 {
			bizItem.Prediction.PrerankRelevanceScore = float32(similar.Cosine(bizContext.Features.QueryInfo.PrerankQueryEmbedding, embedding))
		} else {
			log.Warnf(ctx, "empty_embedding_after_parsing    %v", tempKey)
		}
	}

	if len(items) > 0 {
		statsd.Gauge(fmt.Sprintf("zplus-engine.prerank_title_relevance.%s.request", "1"), float64(len(noEmbeddingKeyList))/float64(len(items)))
	}

	if len(noEmbeddingKeyList) > 0 {
		p.send2Kafka(noEmbeddingKeyList)
	}

	return items, nil
}

func (p *PredictWithCtxItemsRelevanceLogic) generateKey(bizContext *zplusContext.Context, bizItem *zplusItem.Item, title string) string {
	contentId := bizItem.DocID.Id
	contentType := bizItem.DocID.DocType
	contentTypeString := "ARTICLE"
	if contentType == content.DocType_Answer {
		contentTypeString = "ANSWER"
	} else if contentType == content.DocType_Pin {
		contentTypeString = "PIN"
	}

	parts := []string{
		bizContext.Features.QueryInfo.PrerankModelNameVersion,
		strconv.FormatInt(contentId, 10),
		contentTypeString,
		title,
	}
	return strings.Join(parts, SEP)
}

func (p *PredictWithCtxItemsRelevanceLogic) cleanText(text string) string {
	if text == "" {
		return ""
	}

	reHtml := regexp.MustCompile(`<[^>]*>`)
	cleaned := reHtml.ReplaceAllString(text, "")

	reWhitespace := regexp.MustCompile(`[\n\r\t]`)
	cleaned = reWhitespace.ReplaceAllString(cleaned, " ")

	cleaned = strings.ReplaceAll(cleaned, ",", "，")

	cleaned = strings.ToLower(cleaned)
	cleaned = strings.TrimSpace(cleaned)

	pattern := regexp.MustCompile(`[a-z0-9_\x{4e00}-\x{9fa5}-]+`)

	matches := pattern.FindAllString(cleaned, -1)
	return strings.Join(matches, "，")
}

func (p *PredictWithCtxItemsRelevanceLogic) parseStringToFloat32(embeddingStr string) []float32 {
	embedding := make([]float32, 0, 64)
	parts := strings.Split(embeddingStr, ",")
	for _, p := range parts {
		val, err := strconv.ParseFloat(strings.TrimSpace(p), 32)
		if err != nil {

			embedding = nil
			break
		}
		embedding = append(embedding, float32(val))
	}
	return embedding
}

func (p *PredictWithCtxItemsRelevanceLogic) send2Kafka(noEmbeddingKeyList []string) {

	newCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	msg := map[string]interface{}{
		"no_emb_list": noEmbeddingKeyList,
	}

	msgBytes, err := json.Marshal(msg)
	if err != nil {
		log.Errorf(newCtx, "[predictRelevance]_marshal_kafka message error: %v noEmbeddingKeyList: %v", err, noEmbeddingKeyList)
		return
	}

	err = p.KafkaClient.AsyncSend(newCtx, &kafka.ProducerMessage{
		Value: msgBytes,
	})
	if err != nil {
		log.Errorf(newCtx, "[predictRelevance]_send_kafka message error: %v", err)
		return
	}
}
