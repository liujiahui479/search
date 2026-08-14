package service

import (
	"context"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
)

type GraphScheduler interface {
	Run(ctx context.Context, scene string, frameworkContext *model.FrameworkContext) (*model.FrameworkContext, error)
}
