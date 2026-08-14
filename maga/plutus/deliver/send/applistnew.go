package send

import (
	"context"
	"strconv"

	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	modelUser "git.in.zhihu.com/ad-engine/tower/maga/model/user"
	modelZone "git.in.zhihu.com/ad-engine/tower/maga/model/zone"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusUser "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/user"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"

	"github.com/spf13/cast"
)

// @TYPE: mapping
type SendNewAppList struct {
	*model.FrameMappingLogic

	Kafka kafka.Producer `inject:"kafkaProducer"`
}

func (sd *SendNewAppList) InitLogic(name string, config map[string]string) (any, error) {
	sd.FrameMappingLogic = model.NewFrameMappingLogic(name, config)
	sd.MappingFunc = sd.mapping
	return sd, nil
}

func (sd *SendNewAppList) mapping(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, _ []*model.FrameItem) error {
	newInstalled := user.GetBizUser().NewInstalledAPPList
	if len(newInstalled) == 0 {
		return nil
	}
	sd.sendMsg(sd.constructRequestMsg(ctx, requestCtx, user, newInstalled))
	return nil
}

func (sd *SendNewAppList) constructRequestMsg(_ context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, newInstalled []string) *NewAPPMessage {
	caid1, caid2 := modelUser.CaidsString(user.GetBizUser().DeviceInfo.CAIDs)
	return &NewAPPMessage{
		NewAppList:    newInstalled,
		UA:            requestCtx.GetBizContext().UserAgent,
		OS:            strconv.FormatInt(requestCtx.GetBizContext().PlatformType, 10),
		IMEI:          user.GetBizUser().DeviceInfo.IMEI,
		AndroidID:     user.GetBizUser().DeviceInfo.AndroidID,
		IDFA:          user.GetBizUser().DeviceInfo.IDFA,
		IP:            requestCtx.GetBizContext().UserIP,
		IPV4:          requestCtx.GetBizContext().UserIPV4,
		Model:         user.GetBizUser().DeviceInfo.Model,
		OSVersion:     user.GetBizUser().DeviceInfo.OsVersion,
		Network:       strconv.FormatInt(user.GetBizUser().DeviceInfo.Network, 10),
		OAID:          user.GetBizUser().DeviceInfo.OAID,
		MemberID:      strconv.FormatInt(user.MemberId(), 10),
		CAID:          caid1,
		CAID2:         caid2,
		ClientID:      user.ClientId(),
		UserTrackID:   plutusUser.PlutusUser(user.GetBizUser().Pandora).UserTrackID,
		AdZoneID:      strconv.FormatInt(modelZone.AdZoneZhiMengFeed, 10),
		ClientVersion: requestCtx.GetBizContext().ClientVersion,
		ScreenHeight:  user.GetBizUser().DeviceInfo.ScreenHeight,
		ScreenWidth:   user.GetBizUser().DeviceInfo.ScreenWidth,
		DeviceType:    requestCtx.GetBizContext().Headers["devicetype"],
		Manufacturer:  user.GetBizUser().DeviceInfo.Brand,
		OperatorType:  requestCtx.GetBizContext().Headers["operatortype"],
		ClientCode:    requestCtx.GetBizContext().Headers["versioncode"],
		ChannelID:     strconv.FormatInt(requestCtx.GetBizContext().ChannelID, 10),
		PosID:         requestCtx.GetBizContext().Headers["zone_id"],
		RequestUID:    requestCtx.GetBizContext().PVID,
		OneID:         cast.ToString(plutusUser.PlutusUser(user.GetBizUser().Pandora).OneID),
	}
}

func (sd *SendNewAppList) sendMsg(msg *NewAPPMessage) {
	bytes, e := json.Marshal(msg)
	if e != nil {
		log.Errorf(context.Background(), "new app list : marshal msg error [%s]", e.Error())
		return
	}
	if plutusModel.InDebugContainer() {
		log.Warnf(context.Background(), "new app list: send msg [%s]", string(bytes))
		return
	}
	if e := sd.Kafka.AsyncSend(context.Background(), &kafka.ProducerMessage{Value: bytes}); e != nil {
		log.Errorf(context.Background(), "new app list: send msg error [%s]", e.Error())
		return
	}
}
