package filter

import (
	"context"
	"os"
	"path/filepath"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/duke-git/lancet/v2/slice"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	"git.in.zhihu.com/ad-engine/tower/maga/model/ctxlog"
	"git.in.zhihu.com/ad-engine/tower/maga/util/json"
	zplusContext "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/context"
	zplusItem "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/item"
	zplusUser "git.in.zhihu.com/ad-engine/tower/maga/zplus/model/user"
)

type logger struct {
	*model.FrameFilterLogic

	enabled bool

	name string

	ctxLogConfig string

	logFunc func(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error)
}

func newLogger(name string, _config map[string]string) *logger {
	l := &logger{
		FrameFilterLogic: model.NewFrameFilterLogic(name, _config),
		enabled:          os.Getenv("DEBUG") == "true",
		name:             name,
		ctxLogConfig:     os.Getenv("ctx_log_config"),
	}
	l.FilterFunc = l.logging
	return l
}

func openFile(dirPath string, name string) (*os.File, error) {
	_filepath := filepath.Join(dirPath, name)
	return os.Create(_filepath)
}

func logRequestCtx(dirPath string, requestCtx *model.FrameRequestContext) {
	f, _ := openFile(dirPath, "ctx.json")
	defer f.Close()

	json.NewEncoder(f).Encode(zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora))
}

func logUser(dirPath string, user *model.FrameUser) {
	f, _ := openFile(dirPath, "user.json")
	defer f.Close()

	json.NewEncoder(f).Encode(zplusUser.ZplusUser2(user.GetBizUser().Pandora))
}

func logItems(dirPath string, items []*model.FrameItem) {
	f, _ := openFile(dirPath, "items.json")
	defer f.Close()

	logs := make([]*_log, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		_log := &_log{
			Type:        bizItem.DocID.DocType.String(),
			ID:          bizItem.DocID.Id,
			CreativeID:  item.GetBizItem().CreativeID,
			RecallTypes: bizItem.GetRecall().Types,
		}
		logs = append(logs, _log)
	}

	slice.SortBy(logs, func(i, j *_log) bool {
		if i.ID != j.ID {
			return i.ID < j.ID
		}

		return i.CreativeID < j.CreativeID
	})

	json.NewEncoder(f).Encode(logs)
}

func (l *logger) logging(ctx context.Context, requestCtx *model.FrameRequestContext, user *model.FrameUser, items []*model.FrameItem) ([]*model.FrameItem, error) {
	if !l.enabled {
		return l.logFunc(ctx, requestCtx, user, items)
	}

	if l.ctxLogConfig == "" {
		return l.logFunc(ctx, requestCtx, user, items)
	}

	logger := ctxlog.NewCtxLogger(l.name, l.ctxLogConfig)
	if logger == nil {
		return l.logFunc(ctx, requestCtx, user, items)
	}
	logger.CtxLogBefore(items, requestCtx, user)
	result, err := l.logFunc(ctx, requestCtx, user, items)
	logger.CtxLogAfter(result, requestCtx, user)

	dirPath := filepath.Join("diff", "filter", zplusContext.ZplusContext2(requestCtx.GetBizContext().Pandora).RequestID)
	if innerErr := os.MkdirAll(dirPath, os.ModePerm); innerErr != nil {
		log.Errorf(ctx, "create dir %s: %v", dirPath, innerErr)
		return result, err
	}

	if l.name == "UniqRecallTypeFilter" {

		logRequestCtx(dirPath, requestCtx)
		logUser(dirPath, user)
		logItems(dirPath, items)
	}

	_filepath := filepath.Join(dirPath, l.name+".json")
	file, innerErr := os.Create(_filepath)
	if innerErr != nil {
		log.Errorf(ctx, "create file %s: %v", _filepath, innerErr)
		return result, err
	}
	defer file.Close()

	diff := slice.Difference(items, result)
	logs := make([]*_log, 0, len(diff))
	for _, item := range diff {
		if item == nil {
			continue
		}
		bizItem := zplusItem.ZplusItem2(item.GetBizItem().Pandora)
		slice.Sort(bizItem.GetRecall().Types)
		_log := &_log{
			Type:        bizItem.DocID.DocType.String(),
			ID:          bizItem.DocID.Id,
			CreativeID:  item.GetBizItem().CreativeID,
			RecallTypes: bizItem.GetRecall().Types,
		}
		logs = append(logs, _log)
	}

	slice.SortBy(logs, func(i, j *_log) bool {
		if i.ID != j.ID {
			return i.ID < j.ID
		}
		return i.CreativeID < j.CreativeID
	})

	if innerErr = json.NewEncoder(file).Encode(logs); innerErr != nil {
		log.Errorf(ctx, "encode result to file %s: %v", _filepath, innerErr)
		return result, err
	}

	return result, err
}

type _log struct {
	Type        string
	ID          int64
	CreativeID  int64
	RecallTypes []zplusItem.RecallType
}
