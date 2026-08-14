package requestpcoc

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/chenyanchen/db"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	bfpackage "git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/bf"
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/mapping/rank/predictor/dream"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
	"git.in.zhihu.com/go/base/telemetry/log"
	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

const (
	AdIDRequestCvrDayPcocDataRedisKeyFormatV2      = "ad-effect:ad:action:%s:%s:%s:%s"
	AdIDRequestCvrDayPcocDataRedisKeyFormatV2Inter = "ad-effect:ad:action:%s:%s:%s"
	RedisFieldConversionGmvV2                      = "app_ar_income"
)

type CvrPcocLogicV2 struct {
	AdidInfoKV db.KV[string, map[string]string] `inject:"adidInfoKV4"`
	QueryType  string                           `inject:"querytype"`
}

func (c *CvrPcocLogicV2) ProcessMapping(ctx context.Context, requestCtx *model.FrameRequestContext, _ *model.FrameUser, items []*model.FrameItem) error {
	bundleID := requestCtx.GetBizContext().BundleID
	thirdZoneID := requestCtx.GetBizContext().ThirdZoneID

	now := time.Now()
	date := now.Format("20060102")
	hour := now.Format("010215")

	for _, item := range items {
		if !dream.NeedPredict(item) {

			continue
		}
		adID := plutusModel.GetAdID(ctx, item)
		pandoraItem := plutusItem.PlutusItem(item.GetBizItem().Pandora)
		ocpxGoal := pandoraItem.IndexAd.GetOcpcGoal()
		targetType := pandoraItem.IndexAd.GetTargetType()

		isQuickAppOcpx := ocpxGoal == int64(biddingDao.OcpxGoalEnum_QUICK_APP_TUND_UP) || (targetType == creativedb.TargetTypeQuickApp && pandoraItem.IndexAd.BidType == plutusModel.BidTypeCPC)

		isTuneUpOcpx := ocpxGoal == int64(biddingDao.OcpxGoalEnum_APP_TUND_UP) || (targetType == creativedb.TargetTypeDeeplink && pandoraItem.IndexAd.BidType == plutusModel.BidTypeCPC)

		isActivateOcpx := ocpxGoal == int64(biddingDao.OcpxGoalEnum_ACTIVATE)

		isSubmitOcpx := ocpxGoal == int64(biddingDao.OcpxGoalEnum_SUBMIT)

		isRegedOcpx := ocpxGoal == int64(biddingDao.OcpxGoalEnum_REGED)

		isEffectiveConsultOcpx := ocpxGoal == int64(biddingDao.OcpxGoalEnum_EFFECTIVE_CONSULT)

		isInstallAndPaymentOcpx := ocpxGoal == int64(biddingDao.OcpxGoalEnum_INSTALL_AND_PAYMENT)

		redisKey := ""
		hourRedisKey := ""

		switch c.QueryType {
		case "day":
			redisKey = fmt.Sprintf(AdIDRequestCvrDayPcocDataRedisKeyFormatV2, date, thirdZoneID, bundleID, strconv.FormatInt(adID, 10))
			if pandoraItem.BudgetFactor.CmstBFType == bfpackage.CmstBFTypeInner {

				redisKey = fmt.Sprintf(AdIDRequestCvrDayPcocDataRedisKeyFormatV2Inter, date, bfpackage.InternalBFZone, strconv.FormatInt(adID, 10))
			} else if pandoraItem.BudgetFactor.CmstBFType == bfpackage.CmstBFTypeDefault {
				redisKey = fmt.Sprintf(AdIDRequestCvrDayPcocDataRedisKeyFormatV2Inter, date, bfpackage.WholeBFZone, strconv.FormatInt(adID, 10))
			}
			values, err := c.AdidInfoKV.Get(ctx, redisKey)
			if err != nil || len(values) == 0 {
				continue
			}
			pandoraItem.CtrPcocStat.DayView = parseRedisInt(values, RedisFieldView)
			pandoraItem.CtrPcocStat.DayClick = parseRedisInt(values, RedisFieldClick)
			pandoraItem.CtrPcocStat.DayPctrSum = parseRedisFloat(values, RedisFieldPctrSum)
			pandoraItem.CtrPcocStat.DayModelPctrSum = parseRedisFloat(values, RedisFieldModelPctrSum)

			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayPcvrSum = parseRedisFloat(values, RedisFieldPcvrSum)
			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayModelPcvrSum = parseRedisFloat(values, RedisFieldModelPcvrSum)
			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayCost = max(parseRedisFloat(values, RedisFieldCost), 0)
			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayHopeCost = max(parseRedisFloat(values, bfpackage.GetHopeCostRedisField(ocpxGoal, targetType, int64(pandoraItem.IndexAd.GetBidType()))), 0)
			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayView = parseRedisInt(values, RedisFieldView)
			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayClick = parseRedisInt(values, RedisFieldClick)

			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayModelPctcvrSum = parseRedisFloat(values, RedisFieldModelPctcvrSum)
			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayPctcvrSum = parseRedisFloat(values, RedisFieldPctcvrSum)

			if isQuickAppOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion = parseRedisInt(values, bfpackage.RedisFieldConversion)
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversionGmv = parseRedisFloat(values, RedisFieldConversionGmvV2)
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayRequest = parseRedisInt(values, RedisFieldRequest)
			} else if isTuneUpOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion = parseRedisInt(values, bfpackage.RedisFieldConversionOcpxGoal19)
			} else if isActivateOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion = parseRedisInt(values, bfpackage.RedisFieldConversionOcpxGoal1)
			} else if isSubmitOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion = parseRedisInt(values, bfpackage.RedisFieldConversionOcpxGoal4)
			} else if isRegedOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion = parseRedisInt(values, bfpackage.RedisFieldConversionOcpxGoal8)
			} else if isEffectiveConsultOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion = parseRedisInt(values, bfpackage.RedisFieldConversionOcpxGoal10)
			} else if isInstallAndPaymentOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDDayConversion = parseRedisInt(values, bfpackage.RedisFieldConversionOcpxGoal101)
			}

		case "hour":
			hourRedisKey = fmt.Sprintf(AdIDRequestCvrDayPcocDataRedisKeyFormatV2, hour, thirdZoneID, bundleID, strconv.FormatInt(adID, 10))
			if pandoraItem.BudgetFactor.CmstBFType == bfpackage.CmstBFTypeInner {

				hourRedisKey = fmt.Sprintf(AdIDRequestCvrDayPcocDataRedisKeyFormatV2Inter, hour, bfpackage.InternalBFZone, strconv.FormatInt(adID, 10))
			} else if pandoraItem.BudgetFactor.CmstBFType == bfpackage.CmstBFTypeDefault {
				hourRedisKey = fmt.Sprintf(AdIDRequestCvrDayPcocDataRedisKeyFormatV2Inter, hour, bfpackage.WholeBFZone, strconv.FormatInt(adID, 10))
			}
			hourValues, err := c.AdidInfoKV.Get(ctx, hourRedisKey)
			if err != nil || len(hourValues) == 0 {
				continue
			}
			pandoraItem.CtrPcocStat.HourView = parseRedisInt(hourValues, RedisFieldView)
			pandoraItem.CtrPcocStat.HourClick = parseRedisInt(hourValues, RedisFieldClick)
			pandoraItem.CtrPcocStat.HourPctrSum = parseRedisFloat(hourValues, RedisFieldPctrSum)
			pandoraItem.CtrPcocStat.HourModelPctrSum = parseRedisFloat(hourValues, RedisFieldModelPctrSum)
			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourModelPcvrSum = parseRedisFloat(hourValues, RedisFieldModelPcvrSum)
			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourPcvrSum = parseRedisFloat(hourValues, RedisFieldPcvrSum)

			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourModelPctcvrSum = parseRedisFloat(hourValues, RedisFieldModelPctcvrSum)
			pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourPctcvrSum = parseRedisFloat(hourValues, RedisFieldPctcvrSum)

			if isQuickAppOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion = parseRedisInt(hourValues, bfpackage.RedisFieldConversion)
			} else if isTuneUpOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion = parseRedisInt(hourValues, bfpackage.RedisFieldConversionOcpxGoal19)
			} else if isActivateOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion = parseRedisInt(hourValues, bfpackage.RedisFieldConversionOcpxGoal1)
			} else if isSubmitOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion = parseRedisInt(hourValues, bfpackage.RedisFieldConversionOcpxGoal4)
			} else if isRegedOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion = parseRedisInt(hourValues, bfpackage.RedisFieldConversionOcpxGoal8)
			} else if isEffectiveConsultOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion = parseRedisInt(hourValues, bfpackage.RedisFieldConversionOcpxGoal10)
			} else if isInstallAndPaymentOcpx {
				pandoraItem.CvrPcocStat.ThirdZoneIDBundleIDAdIDHourConversion = parseRedisInt(hourValues, bfpackage.RedisFieldConversionOcpxGoal101)
			}
		default:
			log.Errorf(ctx, "CvrPcocLogicV2 ProcessMapping unknown query type: %s", c.QueryType)
		}
	}

	return nil
}
