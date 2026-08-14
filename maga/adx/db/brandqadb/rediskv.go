package brandqadb

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"git.in.zhihu.com/go/base/redis"
	"git.in.zhihu.com/go/base/telemetry/log"
	"git.in.zhihu.com/go/base/zae"
)

const (
	answerValidIDsKey   string = "answer_valid_ids"
	questionValidIDsKey string = "question_valid_ids"
	articleValidIDsKey  string = "article_valid_ids"
)

type RedisKV struct {
	RDB redis.Client `inject:"redis"`

	contentIDs map[Key]bool
}

func (r *RedisKV) InitKV(_ map[string]string) (any, error) {
	contentIDs, err := r.getQAIDsFromRedis()
	if err != nil && zae.IsProdEnv() {
		return nil, fmt.Errorf("new brand qa DB: %w", err)
	}
	r.contentIDs = contentIDs
	go r.asyncLoad()
	return r, nil
}

func (r *RedisKV) Get(_ context.Context, key Key) (bool, error) {
	return r.contentIDs[key], nil
}

func (r *RedisKV) Set(_ context.Context, _ Key, _ bool) error {
	return nil
}

func (r *RedisKV) Del(_ context.Context, _ Key) error {
	return nil
}

func (r *RedisKV) asyncLoad() {
	for {
		time.Sleep(time.Minute)
		result, err := r.getQAIDsFromRedis()
		if err != nil {
			log.Errorf(context.Background(), "getQAIDsFromRedis error %s", err)
			continue
		}
		r.contentIDs = result
	}
}

func (r *RedisKV) getQAIDsFromRedis() (map[Key]bool, error) {
	ctx := context.Background()
	contentIDs := make(map[Key]bool)
	qids, err := r.RDB.SMembers(ctx, questionValidIDsKey).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "loadQAIDs() get %s from redis failure: %s", questionValidIDsKey, err)
	}
	contentIDs = r.setBrandIDs(contentIDs, qids, ContentTypeQuestion)
	aids, err := r.RDB.SMembers(ctx, answerValidIDsKey).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "loadQAIDs() get %s from redis failure: %s", answerValidIDsKey, err)
	}

	contentIDs = r.setBrandIDs(contentIDs, aids, ContentTypeAnswer)
	arids, err := r.RDB.SMembers(ctx, articleValidIDsKey).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Errorf(ctx, "loadQAIDs() get %s from redis failure: %s", articleValidIDsKey, err)
	}

	contentIDs = r.setBrandIDs(contentIDs, arids, ContentTypeArticle)
	if len(contentIDs) == 0 {
		return nil, errors.New("no contentIDs found")
	}
	return contentIDs, nil
}

func (r *RedisKV) setBrandIDs(contentIDs map[Key]bool, ids []string, contentType string) map[Key]bool {
	for _, id := range ids {
		qid, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			continue
		}
		contentIDs[Key{ContentID: qid, ContentType: contentType}] = true
	}
	return contentIDs
}
