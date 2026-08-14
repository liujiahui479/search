package indexdb

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"runtime/debug"
	"strconv"
	"sync"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/datatransfer"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/incrementkafka"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmysqldb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexredisdb"
	zplusindex "git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/zplusIndex"
	md "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/promotion"

	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/mysql"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	DataLessCnt       = 1
	kafkaTopic        = "data.ad-babel.zhiplus.increment.sync"
	dbResourceApp     = "content-deliver-index"
	dbResourceName    = "cd_index_db"
	redisResourceApp  = "content-deliver"
	redisResourceName = "content-deliver-storage"
	redisReadTimeout  = time.Millisecond * 2000
)

const (
	reloadCount = "maga.zhiplus.index.reload.%s.count"
)

const (
	mysqlFirst = 1
	redisFirst = 2
	random     = 3
)

type IndexLoader struct {
	dataModel *zplusindex.ZplusIndexData

	kafkaConsumer *incrementkafka.IncrementKafka

	reloadLock sync.Mutex

	db                *sql.DB
	rd                redis.Client
	invaildCreativeRd redis.Client

	LoadSeq                 int  `inject:"load_seq"`
	LoadTargeting           bool `option:"load_targeting"`
	UseSnapshot             bool `option:"use_snapshot"`
	SnapshotIntervalSeconds int  `option:"snapshot_interval"`

	SnapshotInterval  time.Duration
	LoadCreativeIndex bool `option:"load_creative_index"`
}

func NewIndexLoder(config map[string]string) *IndexLoader {
	return &IndexLoader{}
}

type DataLoader func(ctx context.Context) (map[int64]string, error)

func (i *IndexLoader) LoadDataTryWrapper(ctx context.Context) (map[int64]string, error) {
	const maxRetries = 3
	var result map[int64]string
	var err error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		result, err = i.loadData(ctx)
		if err == nil {
			return result, nil
		}

		log.Errorf(ctx, "loadData attempt %d failed: %+v", attempt, err)
	}

	return nil, fmt.Errorf("loadData failed after %d attempts: %+v", maxRetries, err)
}

func (i *IndexLoader) loadData(ctx context.Context) (map[int64]string, error) {

	mysql := indexmysqldb.NewMysqlKV(i.db)
	redis := indexredisdb.NewRedisKV(i.rd)

	var loaders []DataLoader

	switch i.LoadSeq {
	case mysqlFirst:
		loaders = []DataLoader{
			mysql.Load,
			redis.Load,
		}
	case redisFirst:
		loaders = []DataLoader{
			redis.Load,
			mysql.Load,
		}
	default:
		return nil, fmt.Errorf("Invalid loadSeq value: %d. Must be 1 or 2.", i.LoadSeq)
	}

	var msgs map[int64]string
	var err error
	for _, loader := range loaders {
		msgs, err = loader(ctx)
		if err == nil {
			break
		}
		log.Errorf(ctx, "Data load failed: %+v", err)
	}

	if err != nil {
		return nil, fmt.Errorf("All data sources failed: %+v", err)
	}

	if len(msgs) < DataLessCnt {
		return msgs, fmt.Errorf("Loaded data contains less than 1000 entries: %d", len(msgs))
	}

	return msgs, nil
}

func (i *IndexLoader) InitKV(config map[string]string) (any, error) {
	if e := i.getLoadSeq(config); e != nil {
		if i.LoadSeq > 3 {
			return i, nil
		}
		return nil, e
	}
	i.setSnapshotInterval()

	if e := i.initResource(); e != nil {
		return nil, e
	}

	ctx := context.Background()
	log.Warnf(ctx, "index loader: load from  %d", i.LoadSeq)

	newDataModel, kafkaConn, groupID, err := i.reloadDataAndStartConsumer(ctx)
	if err != nil {
		log.Fatalf(ctx, "Initial load failed: %v", err)
	}

	i.dataModel = newDataModel

	consumer := incrementkafka.NewIncrementKafka(ctx, kafkaConn, newDataModel, groupID, i.Reload)
	i.kafkaConsumer = consumer

	go func() {
		consumer.AsyncUpdateCacheByKafka(ctx)
	}()

	return i, nil
}

func (i *IndexLoader) Init(ctx context.Context, db *sql.DB, rd, invaildCreativeRd redis.Client, loadSeq int, loadTargeting, loadCreativeIndex bool, useSnapshot bool, snapshotInterval time.Duration) {

	i.db = db
	i.rd = rd
	i.invaildCreativeRd = invaildCreativeRd
	i.LoadSeq = loadSeq
	i.LoadTargeting = loadTargeting
	i.LoadCreativeIndex = loadCreativeIndex
	i.UseSnapshot = useSnapshot
	i.SnapshotInterval = snapshotInterval
	i.SnapshotIntervalSeconds = int(snapshotInterval / time.Second)
	newDataModel, kafkaConn, groupID, err := i.reloadDataAndStartConsumer(ctx)
	if err != nil {
		log.Fatalf(ctx, "Initial load failed: %v", err)
	}

	i.dataModel = newDataModel

	consumer := incrementkafka.NewIncrementKafka(ctx, kafkaConn, newDataModel, groupID, i.Reload)
	i.kafkaConsumer = consumer

	go func() {
		consumer.AsyncUpdateCacheByKafka(ctx)
	}()
}

func (i *IndexLoader) getLoadSeq(config map[string]string) error {
	if i.LoadSeq == 0 {
		i.LoadSeq, _ = strconv.Atoi(config["load_seq"])
	}
	if i.LoadSeq <= 0 || i.LoadSeq > random {
		return fmt.Errorf("indexLoader load_seq is %d", i.LoadSeq)
	}
	if i.LoadSeq == random {
		i.LoadSeq = rand.Intn(2) + 1
	}
	return nil
}

func (i *IndexLoader) setSnapshotInterval() {
	i.SnapshotInterval = time.Duration(i.SnapshotIntervalSeconds) * time.Second
}

func (i *IndexLoader) Reload(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf(ctx, "Reload revocer pkg: %v", debug.Stack())
		}
	}()

	sleepMax := 1000
	randomSleep := rand.Intn(sleepMax) + 1
	time.Sleep(time.Duration(randomSleep) * time.Second)

	i.reloadLock.Lock()
	defer i.reloadLock.Unlock()

	newDataModel, conn, groupID, err := i.reloadDataAndStartConsumer(ctx)
	if err != nil {
		log.Errorf(ctx, "Reload failed, retaining previous state: %v", err)
		statsd.Increment(fmt.Sprintf(reloadCount, "fail"))
		return
	}

	i.dataModel = newDataModel

	oldKafkaConn := i.kafkaConsumer.GetKafkaConn(ctx)

	i.kafkaConsumer.ResetKafkaConsumer(ctx, newDataModel, conn, groupID)

	go oldKafkaConn.Close()

	statsd.Increment(fmt.Sprintf(reloadCount, "success"))
	log.Warn(ctx, "Reload completed successfully.")
}

func (i *IndexLoader) reloadDataAndStartConsumer(ctx context.Context) (*zplusindex.ZplusIndexData, kafka.Consumer, string, error) {

	kafkConn, groupID, err := incrementkafka.NewKafkaConn(ctx, kafkaTopic)
	if err != nil {
		return nil, nil, "", fmt.Errorf("failed to connect to KafkaConn: %w", err)
	}

	msgs, err := i.LoadDataTryWrapper(ctx)
	if err != nil {
		return nil, nil, "", fmt.Errorf("failed to load data err %v \n", err)
	}

	cpDatas, _ := datatransfer.BatchMsgProcess(ctx, msgs)
	if len(cpDatas) != len(msgs) {
		log.Errorf(ctx, "len(cpDatas) is not equal len(msgs)")
	}

	zplusIndexData := zplusindex.NewZplusIndexData(i.LoadTargeting, i.LoadCreativeIndex, i.invaildCreativeRd, i.UseSnapshot, i.SnapshotInterval)
	zplusIndexData.UpdateAllIndex(cpDatas)

	return zplusIndexData, kafkConn, groupID, nil
}

// Deprecated:废弃 请使用 Get 方法
func (i *IndexLoader) GetCP(contentKey model.FrameUniqueID) []*indexmodel.CPData {
	if i.dataModel.ForwardIndex() == nil {
		return make([]*indexmodel.CPData, 0)
	}
	return i.dataModel.ForwardIndex().GetCP(contentKey)
}

func (i *IndexLoader) Get(contentKey model.FrameUniqueID) []*md.CreativePromotion {
	if i.dataModel.ForwardIndex() == nil {
		return make([]*md.CreativePromotion, 0)
	}
	return i.dataModel.ForwardIndex().Get(contentKey)
}

func (i *IndexLoader) GetActiveContentKeys() []string {
	if i.dataModel.ForwardIndex() == nil {
		return make([]string, 0)
	}
	return i.dataModel.ForwardIndex().GetContentKeys()
}

func (i *IndexLoader) GetAllCPs() map[model.FrameUniqueID][]*md.CreativePromotion {
	if i.dataModel.ForwardIndex() == nil {
		return make(map[model.FrameUniqueID][]*md.CreativePromotion, 0)
	}
	return i.dataModel.ForwardIndex().GetAllCPs()
}

func (i *IndexLoader) GetAllCreativeIds() []int64 {
	if i.dataModel.ForwardIndex() == nil {
		return make([]int64, 0)
	}
	return i.dataModel.ForwardIndex().GetAllCreativeIds()
}

func (i *IndexLoader) GetCreative(creativeID int64) *indexmodel.CPData {
	if i.dataModel.CreativeIndex() == nil {
		return nil
	}
	return i.dataModel.CreativeIndex().Get(creativeID)
}

func (i *IndexLoader) GetAllCreatives() map[int64]*indexmodel.CPData {
	if i.dataModel.CreativeIndex() == nil {
		return make(map[int64]*indexmodel.CPData, 0)
	}
	return i.dataModel.CreativeIndex().GetAll()
}

func (i *IndexLoader) SearchTargeting(targeting *md.Targeting) []uint32 {
	if i.dataModel.TargetIndex() == nil {
		log.Warnf(context.Background(), "indexLoader SearchTargeting targetIndex is nil")
		return make([]uint32, 0)
	}
	return i.dataModel.TargetIndex().Search(targeting)
}

func (i *IndexLoader) initResource() error {
	var e error
	i.rd, e = i.newRedis()
	if e != nil {
		if i.LoadSeq == redisFirst {
			return e
		} else {
			log.Errorf(context.Background(), "indexLoader init redis failed: %s", e.Error())
		}
	}

	i.db, e = i.newMySql()
	if e != nil {
		if i.LoadSeq == mysqlFirst {
			return e
		} else {
			log.Errorf(context.Background(), "indexLoader init mysql failed: %s", e.Error())
		}
	}

	return nil
}

func (i *IndexLoader) newRedis() (redis.Client, error) {
	pool, e := redis.DiscoveryDependentWithOptions(redisResourceApp, redisResourceName, &redis.Options{
		ReadTimeout: redisReadTimeout,
	})
	if e != nil {
		return nil, e
	}
	return redis.NewRWClient(pool), nil
}

func (i *IndexLoader) newMySql() (*sql.DB, error) {
	pool, e := mysql.DiscoveryDependent(dbResourceApp, dbResourceName)
	if e != nil {
		return nil, e
	}
	return pool.Master(), nil
}
