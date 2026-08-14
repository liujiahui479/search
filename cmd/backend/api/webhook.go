package api

import (
	"context"
	"fmt"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/webhook"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/scan/classscan"
	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/gin-gonic/gin"
	"github.com/xanzy/go-gitlab"
	"gorm.io/gorm"
	"net/http"
	"os"
	"strings"
)

const MasterBranch = "master"
const enableCtxMetaGenerationEnv = "ENABLE_CTX_META_GENERATION"

func (r *api) scanClassAPI(c *gin.Context) {
	var req *webhook.PushRequest = &webhook.PushRequest{}

	err := c.ShouldBindJSON(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}
	if strings.HasPrefix(req.GetBranchName(), configShadowBranchPrefix) {
		log.Infof(c, "skip class scan for config shadow branch: %s", req.GetBranchName())
		c.JSON(http.StatusOK, r.createResponseWithPayload(req))
		return
	}

	if req.GitBranchEvent() == webhook.GitEventBranchCreate {
		req.After = "new"
	}

	template, err := r.getOrCreateTemplate(req.GetBranchName(), req.GetLastCommitAuthor(), req.GetLastCommitID(), req.GetRepository())
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	if os.Getenv(enableCtxMetaGenerationEnv) == "true" {
		go func() {
			err := r.generateCtxMeta(template)
			if err != nil {
				log.Errorf(context.Background(), "generate ctx meta err: %v", err)
			}
		}()
	} else {
		log.Warnf(context.Background(), "ctx meta generation disabled, branch: %s", req.GetBranchName())
	}

	go func() {
		err := r.updateClassMeta(template)
		if err != nil {
			log.Errorf(context.Background(), "generate magaClass meta err: %v", err)
			return
		}
		log.Infof(context.Background(), "generate branch:%v magaClass meta success", req.GetBranchName())

		if req.GetBranchName() == MasterBranch {
			err := r.handleBranchMerged(req.GetMergeSourceBranch())
			if err != nil {
				log.Errorf(context.Background(), "handle master branch update err: %v", err)
			}
		}
		log.Infof(context.Background(), "tower merged:%v  success", req.GetLastCommitID())
	}()

	go func() {
		if req.GitBranchEvent() == webhook.GitEventBranchDelete {
			r.deleteTemplate(template)
			c.JSON(http.StatusAccepted, r.createResponseWithPayload("prepare delete branch ...."))
			return
		}
	}()

	c.JSON(http.StatusOK, r.createResponseWithPayload(req))
}

func (r *api) checkLogicComment(c *gin.Context) {
	var req gitlab.MergeEvent
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	files, names, err := r.gitClient.FetchFilesByMergeRequest(req.Project.ID, req.ObjectAttributes.IID, req.ObjectAttributes.SourceBranch)
	if err != nil {
		log.Errorf(c, "failed to fetch files: %v", err)
		c.JSON(http.StatusInternalServerError, r.createResponseWithCustomErr("failed to fetch files"))
		return
	}
	comments := classscan.CheckLogicCommentByFiles(files, names)
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithCustomErr("failed to check logic comment"))
		return
	}

	err = r.gitClient.CommentByMergeRequest(req.Project.ID, req.ObjectAttributes.IID, comments)
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithCustomErr("failed to comment"))
		return
	}

	c.JSON(http.StatusOK, r.createResponseWithPayload("comment uploaded"))
}

func (r *api) handleBranchMerged(sourceBranch string) error {

	var pendingConfigs []*table2.Config
	err := r.db.Find(&pendingConfigs, "mr_status = ? AND mr_branch = ?", table2.MRStatusGenerated, sourceBranch).Error
	if err != nil {
		return fmt.Errorf("failed to fetch pending configs for branch %s: %v", sourceBranch, err)
	}

	if len(pendingConfigs) == 0 {
		log.Infof(context.Background(), "no pending configs found for master branch update")
		return nil
	}

	log.Infof(context.Background(), "found %d pending configs to update for master branch", len(pendingConfigs))

	for _, config := range pendingConfigs {

		config.MRStatus = table2.MRStatusMerged
		config.MRBranch = MasterBranch
		config.ClassBranch = MasterBranch
		config.Online = true

		err = r.initConfig(*config)
		if err != nil {
			log.Errorf(context.Background(), "failed to init config %d: %v", config.ID, err)
			continue
		}

		err = r.db.Transaction(func(tx *gorm.DB) error {

			err := tx.Model(&table2.Config{}).Where(&table2.Config{Online: true, AppID: config.AppID}).Update("online", false).Error
			if err != nil {
				return err
			}

			err = tx.Save(config).Error
			if err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			log.Errorf(context.Background(), "failed to update config %d: %v", config.ID, err)
			continue
		}

		log.Infof(context.Background(), "successfully updated config %d to master branch", config.ID)
	}

	return nil
}
