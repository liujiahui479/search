package api

import (
	bytes2 "bytes"
	"context"
	"errors"
	"fmt"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/scan/calsstablegen"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/scan/classscan"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xanzy/go-gitlab"
	"go/format"
	"gorm.io/gorm"
	"net/http"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"git.in.zhihu.com/go/base/telemetry/log"
)

func (r *api) getOrCreateTemplate(branchName, author, commitID, repo string) (table2.Template, error) {

	var masterTemplate table2.Template
	err := r.db.Where("branch_name = ?", "master").First(&masterTemplate).Error
	if err != nil {
		log.Errorf(context.Background(), "master template fetch err: %v", err)
	}

	var template table2.Template
	err = r.db.Where("branch_name = ?", branchName).First(&template).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		template = table2.Template{
			ID:            uuid.New().String(),
			BranchName:    branchName,
			Author:        author,
			CommitID:      commitID,
			Ready:         table2.TemplateStatusNotReady,
			BranchVersion: 0,
			Repo:          repo,
			CtxMeta:       masterTemplate.CtxMeta,
		}
		err = r.db.Create(&template).Error
		if err != nil {
			return template, fmt.Errorf("create template err: %v", err)
		}
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return template, fmt.Errorf("get template err: %v", err)
	}

	template.BranchVersion++
	template.Ready = table2.TemplateStatusNotReady
	template.CommitID = commitID
	template.Repo = repo
	return template, nil
}

type FileProcessResult struct {
	Classes []*table2.Class
	Error   error
}

func (r *api) updateClassMeta(template table2.Template) error {

	gitCtx := classscan.GitContext{
		Repository: template.Repo,
		Author:     template.Author,
		CommitID:   template.CommitID,
		Branch:     template.BranchName,
	}

	magaPath := "maga"
	files, err := r.gitClient.FetchFiles(template.BranchName, magaPath)
	if err != nil {
		return fmt.Errorf("fetch maga files err: %v", err)
	}

	goFiles := make([]*gitlab.TreeNode, 0)
	for _, file := range files {
		if file.Type == "blob" && filepath.Ext(file.Name) == ".go" {
			goFiles = append(goFiles, file)
		}
	}

	if len(goFiles) == 0 {
		return fmt.Errorf("no maga files found")
	}

	resultChan := make(chan FileProcessResult, len(goFiles))
	var wg sync.WaitGroup

	const maxWorkers = 15
	semaphore := make(chan struct{}, maxWorkers)

	for _, file := range goFiles {
		wg.Add(1)
		go func(file *gitlab.TreeNode) {
			defer wg.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			r.processFileWithAllScanners(file, gitCtx, resultChan)
		}(file)
	}

	go func() {
		wg.Wait()
		close(resultChan)
	}()

	var allClasses []*table2.Class
	var errors []error

	for result := range resultChan {
		if result.Error != nil {
			errors = append(errors, result.Error)
		} else {
			allClasses = append(allClasses, result.Classes...)
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("some files failed to process: %v", errors)
	}
	if len(allClasses) == 0 {
		log.Warnf(context.Background(), "no files to process")
		return nil
	}

	err = r.db.Transaction(func(tx *gorm.DB) error {
		err = tx.CreateInBatches(&allClasses, len(allClasses)).Error
		if err != nil {
			return err
		}

		template.Ready = table2.TemplateStatusReady
		err = tx.Model(&table2.Template{}).Where("id = ?", template.ID).Updates(&template).Error
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("update class err: %v", err)
	}

	return nil
}

func (r *api) processFileWithAllScanners(file *gitlab.TreeNode, gitCtx classscan.GitContext, resultChan chan<- FileProcessResult) {

	content, err := r.gitClient.DownloadFile(gitCtx.Branch, file.Path)
	if err != nil {
		resultChan <- FileProcessResult{
			Classes: nil,
			Error:   fmt.Errorf("download file %s err: %v", file.Path, err),
		}
		return
	}

	var classes []*table2.Class

	scanners := []classscan.Scanner{
		classscan.KVScanner,
		classscan.LogicScanner,
		classscan.ResourceScanner,
	}

	for _, scanner := range scanners {
		if class := r.tryParseWithScanner(file.Path, content, scanner, gitCtx); class != nil {
			classes = append(classes, class)
		}
	}

	resultChan <- FileProcessResult{
		Classes: classes,
		Error:   nil,
	}
}

func (r *api) tryParseWithScanner(filePath string, content []byte, scanner classscan.Scanner, gitCtx classscan.GitContext) *table2.Class {
	class, err := scanner(gitCtx, filePath, content)
	if err != nil || class == nil {
		return nil
	}
	if !class.IsValid() {
		log.Warnf(context.Background(), "scan file %s is invalid", filePath)
		return nil
	}

	return class
}

func (r *api) classList(c *gin.Context) {
	var templates []*table2.Template
	err := r.db.Find(&templates).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	sort.Slice(templates, func(i, j int) bool {
		iMaster := strings.Contains(templates[i].BranchName, "master")
		jMaster := strings.Contains(templates[j].BranchName, "master")
		if iMaster != jMaster {
			return iMaster
		}
		return templates[i].UpdatedAt.After(templates[j].UpdatedAt)
	})

	var classList []*view.ClassInfo
	for _, t := range templates {
		var status int
		if t.Ready == table2.TemplateStatusReady {
			status = 1
		} else {
			status = 2
		}

		classList = append(classList, &view.ClassInfo{
			BranchName: t.BranchName,
			CommitID:   t.CommitID,
			Status:     status,
		})
	}

	c.JSON(200, r.createResponseWithPayload(&classList))
}

func (r *api) classByName(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}
	var config table2.Config
	err = r.db.First(&config, query.ConfigID).Error
	if err == gorm.ErrRecordNotFound {
		c.JSON(409, r.createResponseWithCustomErr("config not found"))
		return
	}
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var template table2.Template
	err = r.db.First(&template, "branch_name = ?", config.ClassBranch).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var class table2.Class
	err = r.db.First(&class, "class_name = ? AND commit_id = ? AND branch = ?", query.Class, template.CommitID, template.BranchName).Error
	if err == gorm.ErrRecordNotFound {
		c.JSON(409, r.createResponseWithCustomErr("class not found"))
		return
	}
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return
	}

	c.JSON(200, r.createResponseWithPayload(class))
}

func (r *api) classByType(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	if query.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("config id is required"))
		return
	}

	var config table2.Config
	err = r.db.First(&config, query.ConfigID).Error
	if err == gorm.ErrRecordNotFound {
		c.JSON(409, r.createResponseWithCustomErr("config not found"))
		return
	}
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var template table2.Template
	err = r.db.First(&template, "branch_name = ?", config.ClassBranch).Error
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var classNames []string
	if query.Type == "" {
		err = r.db.Model(&table2.Class{}).Where("commit_id = ? AND branch = ? AND class_name != ?", template.CommitID, template.BranchName, "flag").Pluck("class_name", &classNames).Error
	} else {
		err = r.db.Model(&table2.Class{}).Where("commit_id = ? AND branch = ? AND class_type in ?", template.CommitID, template.BranchName, strings.Split(query.Type, ",")).Pluck("class_name", &classNames).Error
	}
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(classNames))
}

func (r *api) commitRemoteRegisterCode(appName string, logics table2.Logics, resources table2.Resources, service *table2.Service, towerBranchName string) error {
	file, fset, err := calsstablegen.GenerateClassTableFileByLogics(logics, resources, service, appName)
	if err != nil {
		return err
	}

	var buf bytes2.Buffer
	err = format.Node(&buf, fset, file)
	if err != nil {
		return err
	}

	targetClassTableFile := fmt.Sprintf("auto_class_table/%s.class.gen.go", appName)
	err = r.gitClient.DeleteFile(targetClassTableFile, towerBranchName, "delete calss table file")
	if err != nil {
		log.Errorf(context.Background(), "delete file %s err: %v", targetClassTableFile, err)
	}
	err = r.gitClient.CreateFile(path.Dir(targetClassTableFile), path.Base(targetClassTableFile), buf.String(), towerBranchName, "calsstablegen class table file")
	return err
}

func (r *api) deleteTemplate(template table2.Template) {
	branchName := template.BranchName
	err := r.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Delete(&table2.Class{}, "branch = ?", branchName).Error
		if err != nil {
			return err
		}
		err = tx.Delete(&table2.Template{}, "branch_name = ?", branchName).Error
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		log.Errorf(context.Background(), "delete class %s err: %v", branchName, err)
	}
	return
}
