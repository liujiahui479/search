package bf

import (
	"git.in.zhihu.com/ad-engine/tower/maga/plutus/db/creativedb"
	plutusModel "git.in.zhihu.com/ad-engine/tower/maga/plutus/model"
	biddingDao "git.in.zhihu.com/one-rpc-go/thrift-bidding-dao-api/biddding_dao_rpc_thrift/ad"
)

const (
	RedisFieldHopeCost              = "hope_cost"
	RedisFieldConversion            = "app_ar_success"
	RedisFieldConversionOcpxGoal19  = "launch"
	RedisFieldConversionOcpxGoal1   = "installation"
	RedisFieldConversionOcpxGoal4   = "x_submit"
	RedisFieldConversionOcpxGoal8   = "reged"
	RedisFieldConversionOcpxGoal10  = "consult_effective"
	RedisFieldConversionOcpxGoal101 = RedisFieldConversionOcpxGoal1
	hopeCostSuffix                  = "_hope_cost"
)

func GetHopeCostRedisField(ocpxGoal int64, targetType string, bidType int64) string {
	switch {
	case ocpxGoal == int64(biddingDao.OcpxGoalEnum_QUICK_APP_TUND_UP) || (targetType == creativedb.TargetTypeQuickApp && bidType == plutusModel.BidTypeCPC):
		return RedisFieldConversion + hopeCostSuffix
	case ocpxGoal == int64(biddingDao.OcpxGoalEnum_APP_TUND_UP) || (targetType == creativedb.TargetTypeDeeplink && bidType == plutusModel.BidTypeCPC):
		return RedisFieldConversionOcpxGoal19 + hopeCostSuffix
	case ocpxGoal == int64(biddingDao.OcpxGoalEnum_ACTIVATE):
		return RedisFieldConversionOcpxGoal1 + hopeCostSuffix
	case ocpxGoal == int64(biddingDao.OcpxGoalEnum_SUBMIT):
		return RedisFieldConversionOcpxGoal4 + hopeCostSuffix
	case ocpxGoal == int64(biddingDao.OcpxGoalEnum_REGED):
		return RedisFieldConversionOcpxGoal8 + hopeCostSuffix
	case ocpxGoal == int64(biddingDao.OcpxGoalEnum_EFFECTIVE_CONSULT):
		return RedisFieldConversionOcpxGoal10 + hopeCostSuffix
	case ocpxGoal == int64(biddingDao.OcpxGoalEnum_INSTALL_AND_PAYMENT):
		return RedisFieldConversionOcpxGoal101 + hopeCostSuffix
	default:
		return RedisFieldHopeCost
	}
}
