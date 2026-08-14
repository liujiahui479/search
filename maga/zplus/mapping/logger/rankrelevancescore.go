package logger

import (
	"context"
	"encoding/json"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/mapping"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"
)

// @TYPE: fill
type RankRelevanceLogger struct {
	*mapping.Paginator

	KafkaClient kafka.Producer `inject:"kafkaProducer"`
}

func NewRankRelevanceLogger(
	name string,
	config map[string]string,
	kclient kafka.Producer,
) *RankRelevanceLogger {
	r := &RankRelevanceLogger{
		Paginator:   mapping.NewPaginator(name, config),
		KafkaClient: kclient,
	}
	r.Func = r.log
	return r
}

func (r *RankRelevanceLogger) InitLogic(name string, config map[string]string) (any, error) {
	r.Paginator = mapping.NewPaginator(name, config)
	r.Func = r.log
	return r, nil
}

func (r *RankRelevanceLogger) log(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	bizContext := zplusContext.ZplusContext3(requestCtx)
	r.send2Kafka(bizContext.Internal.RankRelevanceScoreData)
	return items, nil
}

func (p *RankRelevanceLogger) send2Kafka(kafkaDataList []map[string]interface{}) {
	if len(kafkaDataList) == 0 {
		return
	}

	newCtx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	msg := map[string][]map[string]interface{}{
		"data": kafkaDataList,
	}
	msgBytes, err := json.Marshal(msg)
	if err != nil {
		log.Errorf(newCtx, "[predictRelevance]_marshal_kafka message error: %v kafkaDataList: %v", err, kafkaDataList)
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

func BuildKafkaData(bizContext *zplusContext.Context, bizItem *zplusItem.Item, title *zplusItem.Title) map[string]interface{} {

	logData := map[string]interface{}{
		"request_id":          bizContext.RequestID,
		"query":               bizContext.Features.QueryInfo.Query,
		"creative_id":         bizItem.Creative.CreativeID,
		"title":               title.Title,
		"relation_score":      title.Relation.RelationScore,
		"my_preank_relevance": bizItem.GetRanking().PreankRelevance,
		"my_pctcvr":           bizItem.GetRanking().PreankCtcvr,
	}
	return logData
}
