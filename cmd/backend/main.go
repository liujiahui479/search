package main

import (
	"context"
	"os"

	"git.in.zhihu.com/ad-engine/tower/cmd/backend/api"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/git"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	torm "git.in.zhihu.com/go/base/telemetry/integrations/gorm"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/gin-gonic/gin"
)

func main() {
	ctx := context.Background()
	db, err := torm.Open("tower_config_db")
	if err != nil {
		log.Fatal(ctx, "db open err:", err)
	}
	db = db.Session(&gorm.Session{
		Logger: logger.Default.LogMode(logger.Error),
	})

	towerClient, err := git.NewGitClient("ad-engine/tower", "61183", os.Getenv("GITLAB_ACCESS_TOKEN"))
	if err != nil {
		log.Fatal(ctx, "tower git client init err:", err)
	}

	r := gin.Default()
	api.Route(r, db, towerClient)
	err = r.Run(":8080")
	if err != nil {
		log.Fatal(ctx, "server start err:", err)
	}
}
