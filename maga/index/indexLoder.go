package index

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"runtime/debug"
	"sync"
	"time"

	"git.in.zhihu.com/ad-engine/tower/maga/index/incrementkafka"
	im "git.in.zhihu.com/ad-engine/tower/maga/index/indexmodel"
	"git.in.zhihu.com/ad-engine/tower/maga/index/indexmodel/mutexindex"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/datatransfer"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmodel"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexmysqldb"
	"git.in.zhihu.com/ad-engine/tower/maga/zplus/db/indexdb/indexredisdb"

	"git.in.zhihu.com/go/base/kafka"
	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/telemetry/statsd"
)

const (
	DataLessCnt int    = 1
	kafkaTopic  string = "data.ad-babel.zhiplus.increment.sync"
)

const (
	reloadCount = "maga.zhiplus.index.reload.%s.count"
)

const (
	mysqlFirst = 1
	redisFirst = 2
)

type IndexLoader struct {
	dataModel im.IndexDataChanger

	kafkaConsumer *incrementkafka.IncrementKafka

	reloadLock sync.Mutex

	db      *sql.DB
	rd      redis.Client
	loadSeq int
}

func NewIndexLoder() *IndexLoader {
	return &IndexLoader{}
}

type DataLoader func(ctx context.Context) (map[int64]string, error)

type DataLoadHandler struct {
	Name   string
	Loader DataLoader
}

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

	var loaders []DataLoadHandler

	switch i.loadSeq {
	case mysqlFirst:
		loaders = []DataLoadHandler{
			{
				Name:   "mysql",
				Loader: mysql.Load,
			},
			{
				Name:   "redis",
				Loader: redis.Load,
			},
		}
	case redisFirst:
		loaders = []DataLoadHandler{
			{
				Name:   "redis",
				Loader: redis.Load,
			},
			{
				Name:   "mysql",
				Loader: mysql.Load,
			},
		}
	default:
		return nil, fmt.Errorf("Invalid loadSeq value: %d. Must be 1 or 2.", i.loadSeq)
	}

	var msgs map[int64]string
	var err error
	var loaderName string
	for _, loader := range loaders {
		loaderName = loader.Name
		msgs, err = loader.Loader(ctx)
		if err == nil {
			break
		}
		log.Errorf(ctx, "Data load failed: %+v", err)
	}

	if err != nil {
		return nil, fmt.Errorf("All data sources failed: %+v, LoaderName:%s", err, loaderName)
	}

	if len(msgs) < DataLessCnt {
		return msgs, fmt.Errorf("Loaded data contains less than 1000 entries: %d", len(msgs))
	}

	log.Warnf(ctx, "Loaded data success, source: %s, load data len:%d", loaderName, len(msgs))
	return msgs, nil
}

func (i *IndexLoader) Init(ctx context.Context, db *sql.DB, rd redis.Client, loadSeq int) {

	i.db = db
	i.rd = rd
	i.loadSeq = loadSeq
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

func (i *IndexLoader) Reload(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf(ctx, "Reload revocer pkg: %v", debug.Stack())
		}
	}()

	sleepMax := 300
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

	oldKafkaConn.Close()

	statsd.Increment(fmt.Sprintf(reloadCount, "success"))
	log.Infof(ctx, "Reload completed successfully.")
}

func (i *IndexLoader) reloadDataAndStartConsumer(ctx context.Context) (im.IndexDataChanger, kafka.Consumer, string, error) {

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

	newDataModel := mutexindex.NewMutexIndexData()

	newDataModel.ApplyAllCPData(cpDatas)

	return newDataModel, kafkConn, groupID, nil
}

func (i *IndexLoader) GetCP(contentKey string) []*indexmodel.CPData {
	return i.dataModel.GetCP(contentKey)
}

func (i *IndexLoader) GetActiveContentKeys() []string {
	return i.dataModel.GetContentKeys()
}
