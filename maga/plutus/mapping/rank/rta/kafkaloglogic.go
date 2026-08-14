package rta

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.in.zhihu.com/go/base/telemetry/statsd"

	"github.com/spf13/cast"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusContext "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/context"
	"git.in.zhihu.com/ad-engine/tower/maga/util/crypto"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"
	uuid "github.com/satori/go.uuid"
)

type RtaKafkaLogLogic struct {
	*mapping.Paginator

	Kafka kafka.Producer `inject:"kafkaProducer"`
}

func NewRtaKafkaLogLogic(
	name string,
	config map[string]string,
	kafka kafka.Producer,
) *RtaKafkaLogLogic {
	res := &RtaKafkaLogLogic{
		Paginator: mapping.NewPaginator(name, config),
		Kafka:     kafka,
	}
	res.Func = res.log
	return res
}

func (p *RtaKafkaLogLogic) InitLogic(name string, config map[string]string) (any, error) {
	p.Paginator = mapping.NewPaginator(name, config)
	p.Func = p.log
	return p, nil
}

func (p *RtaKafkaLogLogic) log(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	tokenItems := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RtaTokenItems
	if len(tokenItems) > 0 {
		zoneID := requestCtx.GetBizContext().ZoneID
		tokenResults := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).RtaTokenResults
		statsd.TimeInMilliseconds(fmt.Sprintf("plutus-adserver-tower.rtakafka.zone.%d.len", zoneID), float64(len(tokenResults)))
		for _, tokenItem := range tokenItems {
			data := p.constructKafkaData(ctx, requestCtx, user, tokenItem, tokenResults[tokenItem.Info.Token])
			bytes, _ := json.Marshal(data)
			p.sendDataToFranzTopic(bytes) //nolint:contextcheck // 每次加载使用独立的 context
		}
	}

	mobileData := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).MobileData
	if mobileData.Items == nil {
		return items, nil
	}
	data := p.constructKafkaData(ctx, requestCtx, user, mobileData.Items, mobileData.Result)
	bytes, _ := json.Marshal(data)
	p.sendDataToFranzTopic(bytes) //nolint:contextcheck // 每次加载使用独立的 context

	return items, nil
}

func (p *RtaKafkaLogLogic) constructKafkaData(
	ctx context.Context,
	requestCtx *model.FrameRequestContext,
	user *model.FrameUser,
	tokenItem *plutusContext.TokenItem,
	tokenResult *plutusContext.RtaResult,
) map[string]string {
	data := make(map[string]string, defaultFieldCount)
	data["action_type"] = "rta_request"
	if memberID := plutusModel.GetMemberID(ctx, user); memberID > 0 {
		data["login_user_id"] = cast.ToString(memberID)
	}

	if userTrackID := plutusModel.GetUserTrackID(ctx, user); len(userTrackID) > 0 {
		data["user_track_id"] = userTrackID
	}

	data["ad_zone_id"] = cast.ToString(requestCtx.GetBizContext().ZoneID)
	data["platform"] = cast.ToString(requestCtx.GetBizContext().PlatformType)
	data["request_id"] = requestCtx.GetBizContext().PVID
	data["token"] = tokenItem.Info.Token
	data["uid"] = uuid.NewV4().String()
	data["time_stamp"] = cast.ToString(requestCtx.GetBizContext().Timestamp.Unix())
	data["client_version"] = requestCtx.GetBizContext().ClientVersion
	deviceIDType := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceIDType
	deviceID := plutusContext.PlutusContext(requestCtx.GetBizContext().Pandora).DeviceID
	data["did_type"] = cast.ToString(deviceIDType)
	if len(deviceID) > 0 {
		data["did"] = deviceID
		data["did_md5"] = p.didMd5(deviceIDType, deviceID)
	}

	if tokenResult == nil {
		log.Errorf(ctx, "rta: token reuslt is nil[%s]", tokenItem.Info.Token)
		return data
	}

	data["result"] = cast.ToString(tokenResult.Code)
	data["campaign_id"] = p.parseCampaigns(tokenResult.BidCampaigns)
	data["bid_weight"] = p.parseBidWeight(ctx, tokenResult.BidCampaigns)
	return data
}

func (p *RtaKafkaLogLogic) parseBidWeight(ctx context.Context, userCampaign map[int64]map[int64]*plutusContext.BidStrategy) string {
	if len(userCampaign) == 0 {
		return ""
	}
	bytes, err := json.Marshal(userCampaign)
	if err != nil {
		log.Errorf(ctx, "rta: json marshal[%s]", err.Error())
		return ""
	}
	return string(bytes)
}

func (p *RtaKafkaLogLogic) parseCampaigns(userCampaign map[int64]map[int64]*plutusContext.BidStrategy) string {
	if len(userCampaign) == 0 {
		return ""
	}
	campaigns := make([]string, 0, len(userCampaign))
	for _, camps := range userCampaign {
		for id := range camps {
			campaigns = append(campaigns, strconv.FormatInt(id, 10))
		}
	}
	if len(campaigns) == 0 {
		return ""
	}
	return strings.Join(campaigns, ",")
}

func (p *RtaKafkaLogLogic) didMd5(deviceIDType int64, deviceID string) string {
	if deviceID == "" {
		return ""
	}
	switch deviceIDType {
	case plutusModel.DeviceIDTypeIDFA:
		return crypto.MD5([]byte(strings.ToUpper(deviceID)))
	case plutusModel.DeviceIDTypeIMEI, plutusModel.DeviceIDTypeANDROIDID:
		return crypto.MD5([]byte(strings.ToLower(deviceID)))
	}
	return crypto.MD5([]byte(deviceID))
}

func (p *RtaKafkaLogLogic) sendDataToFranzTopic(data []byte) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := p.Kafka.AsyncSend(ctx, &kafka.ProducerMessage{Value: data}); err != nil {
		log.Errorf(ctx, "write rta log[%s]", err.Error())
	}
}
