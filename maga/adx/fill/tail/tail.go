package tail

import (
	"context"
	"net/url"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/http"
	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"

	adxContext "git.in.zhihu.com/ad-engine/tower/maga/adx/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/util/httpclient"
)

const zhihuAdTrackURLPrefix = "http://proxy-ad-track-plutus.pek01.rack.zhihu.com:10000/ad-track/plutus_log"

// @TYPE: mapping
type Tail struct {
	*model.FrameMappingLogic

	AdAdxKafka       kafka.Producer     `inject:"ad_adx_kafka"`
	AdEngineKafka    kafka.Producer     `inject:"ad_engine_kafka"`
	AdBidKafka       kafka.Producer     `inject:"ad_bid_kafka"`
	AdRealReqKafka   kafka.Producer     `inject:"ad_real_req_kafka"`
	HTTPClient       *httpclient.Client `inject:"http"`
	plutusHTTPClient *http.Client
}

func (t *Tail) InitLogic(name string, config map[string]string) (any, error) {
	t.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	t.MappingFunc = t.Callbacks
	plutusHTTPClient, err := http.NewClient("ad-track-plutus", nil)
	if err != nil {
		log.Fatalf(context.Background(), "init ad track http client error: %v", err)
		return nil, err
	}
	t.plutusHTTPClient = plutusHTTPClient
	t.SetNeedSignal(true)
	return t, nil
}

func (t *Tail) Callbacks(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, _ []*model.FrameItem) error {
	go func() {
		ctx = context.Background()

		t.callbackKafka(ctx, requestCtx)

		t.callbackURL(ctx, requestCtx)
	}()

	return nil
}

func (t *Tail) callbackKafka(ctx context.Context, requestCtx *model.FrameRequestContext) {
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)

	for _, item := range adxCtx.SafeDeliverInfo.KafkaAdxLogs {
		err := t.AdAdxKafka.AsyncSend(ctx, &kafka.ProducerMessage{Topic: item.Topic, Value: item.LogMsg})
		if err != nil {
			log.Errorf(ctx, "send kafka error: %v topic:%s", err, item.Topic)
		}
	}
	for _, item := range adxCtx.SafeDeliverInfo.KafkaAdxRequestLogs {
		err := t.AdAdxKafka.AsyncSend(ctx, &kafka.ProducerMessage{Topic: item.Topic, Value: item.LogMsg})
		if err != nil {
			log.Errorf(ctx, "send kafka error: %v topic:%s", err, item.Topic)
		}
	}

	for _, item := range adxCtx.SafeDeliverInfo.KafkaAdEngineLogs {
		err := t.AdEngineKafka.AsyncSend(ctx, &kafka.ProducerMessage{Topic: item.Topic, Value: item.LogMsg})
		if err != nil {
			log.Errorf(ctx, "send kafka error: %v topic:%s", err, item.Topic)
		}
	}

	for _, item := range adxCtx.SafeDeliverInfo.KafkaAdBidLogs {
		err := t.AdBidKafka.AsyncSend(ctx, &kafka.ProducerMessage{Topic: item.Topic, Value: item.LogMsg})
		if err != nil {
			log.Errorf(ctx, "send kafka error: %v topic:%s", err, item.Topic)
		}
	}
	for _, item := range adxCtx.SafeDeliverInfo.KafkaAdRealReqLogs {
		err := t.AdRealReqKafka.AsyncSend(ctx, &kafka.ProducerMessage{Topic: item.Topic, Value: item.LogMsg})
		if err != nil {
			log.Errorf(ctx, "send kafka error: %v topic:%s", err, item.Topic)
		}
	}
}

func (t *Tail) callbackURL(ctx context.Context, requestCtx *model.FrameRequestContext) {
	adxCtx := adxContext.AdxContext(requestCtx.GetBizContext().Pandora)
	for _, item := range adxCtx.SafeDeliverInfo.DeliverTracks {
		if strings.HasPrefix(item, zhihuAdTrackURLPrefix) {
			t.plutusRequest(ctx, item)
		} else {
			t.request(ctx, item)
		}
	}
}

func (t *Tail) request(ctx context.Context, url string) {
	noticeLoop := 3
	var err error
	for noticeLoop > 0 {
		_, err = t.HTTPClient.Get(ctx, url, nil)
		if err != nil {
			noticeLoop--
			continue
		}
		break
	}
	if err != nil {
		log.Errorf(ctx, "callback http request error: %v url:%s", err, url)
	}
}

func (t *Tail) plutusRequest(ctx context.Context, reportURL string) {
	parsedURL, err := url.Parse(reportURL)
	if err != nil {
		log.Errorf(ctx, "parse zhihu callback url error: %v url:%s", err, reportURL)
		return
	}
	path := parsedURL.RequestURI()
	noticeLoop := 3
	for noticeLoop > 0 {
		requestCtx, cancel := context.WithTimeout(ctx, time.Second)
		resp, requestErr := t.plutusHTTPClient.GetWithContext(requestCtx, path)
		cancel()
		if requestErr != nil {
			err = requestErr
			noticeLoop--
			continue
		}
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		return
	}
	if err != nil {
		log.Errorf(ctx, "request plutus callback url error: %v url:%s", err, reportURL)
	}
}
