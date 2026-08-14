package promotiondb

import (
	"context"
	"fmt"
	"strings"

	"git.in.zhihu.com/ad-engine/zplus/util"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
	"github.com/chenyanchen/db"
	"github.com/go-redis/redis/v8"

	"git.in.zhihu.com/ad-engine/tower/maga/util/byteconv"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"
)

const (
	promotionChannel = "pt_update_channel"
	bootChannel      = "boot_update_channel"
)

type NotifierKV struct {
	Source db.KV[string, *promotion.Promotion] `inject:"source"`

	Pubsub *redis.PubSub `inject:"redisPubSub"`
}

func NewNotifierKV(source db.KV[string, *promotion.Promotion], pubsub *redis.PubSub) (*NotifierKV, error) {
	notifier := &NotifierKV{Source: source, Pubsub: pubsub}

	go func() {
		notifier.listen(context.Background())
	}()

	return notifier, nil
}

func (n *NotifierKV) InitKV(config map[string]string) (any, error) {
	go func() {
		n.listen(context.Background())
	}()
	return n, nil
}

type servingLevelMessage struct {
	Pt                string `json:"pt"`
	Level             int8   `json:"serving_level"`
	ZocaLevel         int8   `json:"zoca_serving_level"`
	MessageType       int    `json:"message_type"`
	ServingLevels     string `json:"serving_levels"`
	ZocaServingLevels string `json:"zoca_serving_levels"`
}

type bootInfoMessage struct {
	BootInfoState int64  `json:"boot_info_state"`
	BootID        int64  `json:"boot_id"`
	PtID          string `json:"pt_id"`
}

const statsdBootInfoRedisChannelHandleErr string = "zplus_engine.boot.info.redis.channel.handle.%s.err.count"

func (n *NotifierKV) listen(ctx context.Context) {
	for {
		message, err := n.Pubsub.Receive(ctx)
		if err != nil {
			log.Errorf(ctx, "redis Pubsub receive: %v", err)
			continue
		}

		switch v := message.(type) {
		case *redis.Message:
			switch v.Channel {
			case promotionChannel:
				var msg servingLevelMessage
				if err = json.Unmarshal(byteconv.StringToBytes(v.Payload), &msg); err != nil {
					log.Errorf(ctx, "json unmarshal %s: %v", v.Payload, err)
					continue
				}

				n.updatePromotion(ctx, &msg)
			case bootChannel:
				bootInfo := &bootInfoMessage{}
				if err = json.Unmarshal(byteconv.StringToBytes(v.Payload), bootInfo); err != nil {
					log.Errorf(ctx, "json unmarshal %s: %v", v.Payload, err)
					statsd.Increment(util.BSprintf(statsdBootInfoRedisChannelHandleErr, "unmarshal_err"))
					continue
				}

				n.updatePromotionBoot(ctx, bootInfo)
			}
		case error:
			log.Errorf(ctx, "redis Pubsub receive: %v", v)
		}
	}
}

func (n *NotifierKV) Get(ctx context.Context, k string) (*promotion.Promotion, error) {
	return n.Source.Get(ctx, k)
}

func (n *NotifierKV) Set(ctx context.Context, k string, v *promotion.Promotion) error {
	return n.Source.Set(ctx, k, v)
}

func (n *NotifierKV) Del(ctx context.Context, k string) error {
	return n.Source.Del(ctx, k)
}

const (
	servingLevelMsgTypeUpdate = 1
	servingLevelMsgTypeEnd    = 2
)

const (
	statsdPtSlEnd                  = "zplus_engine.%s.sl.end.count"
	statsdPtSlUpd                  = "zplus_engine.%s.sl.upt.count"
	statsdPtZocaSlUpd              = "zplus_engine.%s.zoca.sl.upt.count"
	statsdUpdatePtServingLevelsErr = "zplus_engine.update.pt.sls.err.count"
	statsdPtOFF                    = "zplus_engine.%s.%d.%d.count"
	statsdPtBootInfoUpdate         = "zplus_engine.%s.%d.%d.boot.info.update.count"
)

func (n *NotifierKV) updatePromotion(ctx context.Context, msg *servingLevelMessage) {

	promotion, err := n.Source.Get(ctx, msg.Pt)
	if err != nil {
		log.Errorf(ctx, "get promotion %s from Source: %v", msg.Pt, err)
		return
	}

	if promotion == nil {
		return
	}

	promotion.ServingLevel = msg.Level
	if msg.ZocaLevel >= 0 {
		promotion.ZocaServingLevel = msg.ZocaLevel
	}

	if msg == nil {
		return
	}

	switch msg.MessageType {
	case servingLevelMsgTypeUpdate:
		err = n.updateServingLevel(promotion, msg)
		if err != nil {
			log.Errorf(ctx, "[updateServingLevelsErr] update serving_levels err, msg: %+v, err: %+v", msg, err)
			statsd.Increment(statsdUpdatePtServingLevelsErr)
		}
	case servingLevelMsgTypeEnd:

		n.endServingLevel(promotion, msg)
	}

	statsd.Increment(fmt.Sprintf(statsdPtOFF, strings.ReplaceAll(msg.Pt, ":", "."), promotion.ServingLevel, promotion.ZocaServingLevel))
}

func (n *NotifierKV) updateServingLevel(promotion *promotion.Promotion, msg *servingLevelMessage) error {
	uptIDStr := strings.ReplaceAll(msg.Pt, ":", ".")
	if msg.ServingLevels != "" {
		var servingLevels map[string]int
		err := json.Unmarshal([]byte(msg.ServingLevels), &servingLevels)
		if err != nil {
			return err
		}

		promotion.ServingLevels = servingLevels

		statsdSlStr := uptIDStr
		for date, sl := range servingLevels {
			dateTmp := strings.ReplaceAll(date, "-", "")
			slTmp := fmt.Sprintf("sl%d", sl)
			statsdSlStr = fmt.Sprintf("%s.%s.%s", statsdSlStr, dateTmp, slTmp)
		}
		statsd.Increment(fmt.Sprintf(statsdPtSlUpd, statsdSlStr))
	}

	if msg.ZocaServingLevels != "" {
		var ZocaServingLevels map[string]int
		err := json.Unmarshal([]byte(msg.ServingLevels), &ZocaServingLevels)
		if err != nil {
			return err
		}

		promotion.ZocaServingLevels = ZocaServingLevels

		statsdZocaSlStr := uptIDStr
		for date, sl := range ZocaServingLevels {
			dateTmp := strings.ReplaceAll(date, "-", "")
			slTmp := fmt.Sprintf("zsl%d", sl)
			statsdZocaSlStr = fmt.Sprintf("%s.%s.%s", statsdZocaSlStr, dateTmp, slTmp)
		}
		statsd.Increment(fmt.Sprintf(statsdPtZocaSlUpd, statsdZocaSlStr))
	}

	return nil
}

func (n *NotifierKV) endServingLevel(pt *promotion.Promotion, msg *servingLevelMessage) {
	statsd.Increment(fmt.Sprintf(statsdPtSlEnd, strings.ReplaceAll(msg.Pt, ":", ".")))
	endServingLevels := make(map[string]int, len(pt.ServingLevels))
	for date := range pt.ServingLevels {
		endServingLevels[date] = promotion.XgFgQuit
	}

	endZocaServingLevels := make(map[string]int, len(pt.ServingLevels))
	for date := range pt.ZocaServingLevels {
		endZocaServingLevels[date] = promotion.ZocaFqQuit
	}

	pt.ServingLevels = endServingLevels
	pt.ZocaServingLevels = endZocaServingLevels
}

func (n *NotifierKV) updatePromotionBoot(ctx context.Context, msg *bootInfoMessage) {

	promotion, err := n.Source.Get(ctx, msg.PtID)
	if err != nil {
		log.Errorf(ctx, "get promotion %s from Source: %v", msg.PtID, err)
		return
	}

	if promotion == nil {
		return
	}

	promotion.BootID = msg.BootID
	promotion.BootState = msg.BootInfoState

	statsd.Increment(fmt.Sprintf(statsdPtBootInfoUpdate, strings.ReplaceAll(msg.PtID, ":", "."), promotion.BootID, promotion.BootState))
}
