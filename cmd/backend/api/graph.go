package api

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/git"
	param2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/param"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/tomlconfig"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/tool"
	"path"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/internal/service"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/BurntSushi/toml"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *api) getBusinessNames(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}

	if query.ConfigID == 0 {
		c.JSON(404, r.createResponseWithCustomErr("graph id or configID is required"))
		return
	}

	var businessNames []string
	err = r.db.Model(&table2.Graph{}).Where("config_id = ?", query.ConfigID).Pluck("business_name", &businessNames).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(businessNames))
}

func (r *api) getGraph(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}

	if query.ConfigID == 0 || query.BusinessName == "" {
		c.JSON(404, r.createResponseWithCustomErr("graph id or configID AND  business_name is required"))
		return
	}

	var graph table2.Graph
	err = r.db.Where("config_id = ? AND business_name = ?", query.ConfigID, query.BusinessName).First(&graph).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(graph))
}

func (r *api) getAllGraphs(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}

	var graphs []table2.Graph
	err = r.db.Where("config_id = ?", query.ConfigID).Find(&graphs).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(graphs))
}

func (r *api) updateGraph(c *gin.Context) {
	var graph table2.Graph
	err := c.ShouldBindJSON(&graph)

	if graph.ConfigID == 0 || graph.BusinessName == "" {
		c.JSON(400, r.createResponseWithCustomErr("graph id or configID AND  business_name is required"))
		return
	}
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}

	err = r.db.Model(&graph).Omit("id").Where("config_id = ? AND business_name = ? ", graph.ConfigID, graph.BusinessName).Updates(&graph).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(&graph))
}

func (r *api) addGroups(c *gin.Context) {
	var query table2.GroupsParam
	err := c.ShouldBindJSON(&query)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	if query.ConfigID == 0 || query.BusinessName == "" {
		c.JSON(404, r.createResponseWithCustomErr("graph id or configID AND  business_name is required"))
		return
	}

	var graph table2.Graph
	err = r.db.Where("config_id = ? AND business_name = ?", query.ConfigID, query.BusinessName).First(&graph).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}

	graph.Graph.Groups = append(graph.Graph.Groups, query.Groups...)
	err = r.db.Model(&graph).Omit("id").
		Where("config_id = ? AND business_name = ? ", graph.ConfigID, graph.BusinessName).
		Updates(&graph).Error
	if err != nil {
		c.JSON(503, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(&graph))
}

func (r *api) updateGroups(c *gin.Context) {
	var query table2.GroupsParam
	err := c.ShouldBindJSON(&query)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	if query.ConfigID == 0 || query.BusinessName == "" {
		c.JSON(404, r.createResponseWithCustomErr("graph id or configID AND  business_name is required"))
		return
	}

	var graph table2.Graph
	err = r.db.Where("config_id = ? AND business_name = ?", query.ConfigID, query.BusinessName).First(&graph).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}

	graph.Graph.Edges = query.Edges
	graph.Graph.Groups = query.Groups
	graph.Graph.UpdateAllNodes()
	graph.Graph.CutEdge()
	err = r.db.Model(&graph).Omit("id").
		Where("config_id = ? AND business_name = ? ", graph.ConfigID, graph.BusinessName).
		Updates(&graph).Error
	if err != nil {
		c.JSON(503, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(&graph))
}

func (r *api) getGraphByGroup(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}

	if query.ConfigID == 0 || query.BusinessName == "" || query.GroupName == "" {
		c.JSON(404, r.createResponseWithCustomErr("graph id or configID AND  business_name is required"))
		return
	}

	var graph table2.Graph
	err = r.db.Where("config_id = ? AND business_name = ?", query.ConfigID, query.BusinessName).First(&graph).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	for _, g := range graph.Graph.Groups {
		if g.Name == query.GroupName {
			c.JSON(200, r.createResponseWithPayload(g))
			return
		}
	}

	c.JSON(402, r.createResponseWithCustomErr("group not found"))
}

func (r *api) updateGraphByGroup(c *gin.Context) {
	var query table2.QueryGroupParam
	err := c.ShouldBindJSON(&query)

	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	if query.ConfigID == 0 || query.BusinessName == "" || query.Group == nil {
		c.JSON(404, r.createResponseWithCustomErr("graph id or configID AND  business_name is required"))
		return
	}

	var graph table2.Graph
	err = r.db.Where("config_id = ? AND business_name = ?", query.ConfigID, query.BusinessName).First(&graph).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}

	var logics table2.Logics
	err = r.db.Find(&logics, "config_id = ? AND business_name = ?", query.ConfigID, query.BusinessName).Error
	if err != nil {
		c.JSON(503, r.createResponseWithErr(err))
		return
	}

	for _, n := range query.Group.Nodes {
		logic := logics.FindByID(n.ID)
		if logic == nil {
			c.JSON(405, r.createResponseWithCustomErr("logic not found"))
			return
		}
	}

	found := false
	for idx, g := range graph.Graph.Groups {
		if g.Name == query.Group.Name {
			graph.Graph.Groups[idx] = query.Group
			found = true
			break
		}
	}
	if !found {
		c.JSON(402, r.createResponseWithCustomErr("group not found"))
		return
	}
	graph.Graph.UpdateAllNodes()
	graph.Graph.CutEdge()

	err = r.db.Model(&graph).Omit("id").Updates(&graph).Where("config_id = ? AND business_name = ? ", graph.ConfigID, graph.BusinessName).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(&graph))
}

func (r *api) getAllGroups(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}

	if query.ConfigID == 0 || query.BusinessName == "" {
		c.JSON(404, r.createResponseWithCustomErr("graph id or configID AND  business_name is required"))
		return
	}

	graph := &table2.Graph{}
	err = r.db.Where("config_id = ? AND business_name = ?", query.ConfigID, query.BusinessName).First(graph).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}

	var stages []string
	if graph.Graph != nil && graph.Graph.Groups != nil {
		for _, group := range graph.Graph.Groups {
			stages = append(stages, group.Name)
		}
	}
	c.JSON(200, r.createResponseWithPayload(stages))
}

func (r *api) createGraph(c *gin.Context) {
	var graph table2.Graph
	err := c.ShouldBindJSON(&graph)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	if graph.ConfigID == 0 {
		c.JSON(400, r.createResponseWithCustomErr("config_id is required"))
		return
	}

	err = r.db.Create(&graph).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(&graph))
}

func (r *api) commitRemoteGraphFile(graphs []*table2.Graph, logics table2.Logics, strategies table2.Strategies, newBranch string, appName string) error {

	commitClient := git.NewCommitClient(r.gitClient, newBranch)

	baseGraphPath := "auto_config/" + appName + "/graphs"

	err := r.gitClient.DeleteFullDir(newBranch, baseGraphPath)
	if err != nil {
		return fmt.Errorf("delete branch %s %s failed: %v", newBranch, baseGraphPath, err)
	}

	for _, g := range graphs {
		err, graphFile := g.Graph.GenerateGraphFile()
		if err != nil {
			return err
		}
		if len(strategies.OnlineStrategies(g.BusinessName)) == 0 {
			graphFile.StrategyDir = ""
		}
		tomlStr, err := tool.Struct2Toml(graphFile)
		if err != nil {
			return err
		}
		graphFilePath := baseGraphPath + "/" + g.Graph.Name
		graphFileName := g.Graph.Name + ".toml"
		commitClient.AddCreateFileAction(path.Join(graphFilePath, graphFileName), tomlStr)

		logicsFiles, err := g.Graph.GenerateLogicsFile(logics, strategies)
		if err != nil {
			return err
		}
		strategyFiles, err := g.Graph.GenerateStrategyFile(logics, strategies, g.BusinessName)
		if err != nil {
			return err
		}

		for _, logicsFile := range logicsFiles {
			tomlStr, err = tool.Struct2Toml(logicsFile)
			if err != nil {
				return err
			}
			LogicsFilePath := graphFilePath + "/logics"
			LogicsFileName := logicsFile.Name + ".toml"
			commitClient.AddCreateFileAction(path.Join(LogicsFilePath, LogicsFileName), tomlStr)
		}

		for _, strategyFile := range strategyFiles {
			if len(strategyFile.Strategys) == 0 {
				continue
			}
			tomlStr, err = tool.Struct2Toml(strategyFile)
			if err != nil {
				return err
			}
			strategyName := extractStrategyName(strategyFile.Strategys[0].Name)
			StrategyFilePath := graphFilePath + "/iterative"
			StrategyFileName := strategyName + ".toml"
			commitClient.AddCreateFileAction(path.Join(StrategyFilePath, StrategyFileName), tomlStr)
		}
	}
	err = commitClient.Commit("auto commit: logics")
	if err != nil {
		return err
	}
	return nil
}

func (r *api) checkGraph(graph table2.Graph) {

}

func (r *api) initGraph(config table2.Config, serviceOption *service.Option) error {
	var template table2.Template
	err := r.db.First(&template, "branch_name = ?", config.ClassBranch).Error
	if err != nil {
		return err
	}

	var classes table2.Classes
	err = r.db.Find(&classes, "commit_id = ? AND branch = ?", template.CommitID, template.BranchName).Error
	if err != nil {
		return err
	}
	graphs := make([]*table2.NodeGraph, 0, len(serviceOption.Graphs))
	for _, g := range serviceOption.Graphs {
		tomlGraphFile, tomlLogicsFiles, strategyFiles, err := r.generateGraphByFilePath(g.Path, config.MRBranch)
		if err != nil {
			return err
		}
		tableLogics, err := r.GenerateTableLogicsByGraphFile(tomlGraphFile.Graph.Business, classes, tomlLogicsFiles)
		if err != nil {
			return err
		}

		strategyLogics, strategies := r.generateTableLogicsByStrategyFile(tomlGraphFile.Graph.Business, classes, strategyFiles)

		tableLogics = append(tableLogics, strategyLogics...)
		for _, logic := range tableLogics {
			logic.ConfigID = config.ID
		}
		for _, s := range strategies {
			s.ConfigID = config.ID
			s.BusinessName = tomlGraphFile.Graph.Business
		}

		err = r.db.Transaction(func(tx *gorm.DB) error {
			err := tx.Delete(&table2.Logic{}, "config_id = ? and business_name = ?", config.ID, tomlGraphFile.Graph.Business).Error
			if err != nil {
				return err
			}
			err = tx.Delete(&table2.Strategy{}, "config_id = ? and business_name = ?", config.ID, tomlGraphFile.Graph.Business).Error
			if err != nil {
				return err
			}
			fmt.Println("strategies len:", len(strategies))
			err = tx.CreateInBatches(strategies, len(strategies)).Error
			if err != nil && err != gorm.ErrEmptySlice {
				return err
			}

			return tx.Clauses(clause.OnConflict{
				DoUpdates: clause.AssignmentColumns([]string{"class_name", "resource_type", "resource_description", "link", "params_json",
					"exception_params", "stage", "lab_domain", "lab_param", "lab_active", "condition_active", "condition_edge"}),
			}).CreateInBatches(tableLogics, len(tableLogics)).Error
		})
		if err != nil && err != gorm.ErrEmptySlice {
			return err
		}
		var nodeGraph = table2.NewNodeGraph()
		err = nodeGraph.GenerateNodeGraph(tomlLogicsFiles, strategyFiles, *tomlGraphFile)

		if err != nil {
			return err
		}
		nodeGraph.SetNodeIDByTableLogics(tableLogics)
		nodeGraph.EndLogic = g.ResponseLogic
		nodeGraph.Timeout = g.TimeOut.String()

		dbModelGraph := &table2.Graph{
			ConfigID:     config.ID,
			BusinessName: tomlGraphFile.Graph.Business,
			Graph:        nodeGraph,
		}
		graphs = append(graphs, nodeGraph)

		err = r.db.Transaction(func(tx *gorm.DB) error {
			err := tx.Delete(&table2.Graph{}, "config_id = ? AND business_name = ?", config.ID, tomlGraphFile.Graph.Business).Error
			if err != nil {
				return err
			}
			return tx.Clauses(clause.OnConflict{
				DoUpdates: clause.AssignmentColumns([]string{"graphs", "gf_link"}),
			}).Create(&dbModelGraph).Error
		})
		if err != nil {
			return err
		}
	}
	return err
}

func (r *api) GenerateTableLogicsByGraphFile(businessName string, classes table2.Classes, logicsFiles []*tomlconfig.LogicsFile) (table2.Logics, error) {

	var logics table2.Logics
	for _, logicFile := range logicsFiles {
		for _, logicToml := range logicFile.Logics {
			class := classes.FindByName(logicToml.Class)
			if class == nil {
				mockLogic := &table2.Logic{
					Name:         logicToml.Name,
					ClassName:    "Null-" + logicToml.Class,
					Description:  "mock",
					BusinessName: businessName,
					Stage:        logicFile.Name,
					Type:         style.Logic("null"),
				}
				logics = append(logics, mockLogic)
				log.Errorf(context.Background(), "class %s not found", logicToml.Class)
				continue
			}

			var tableLogic = &table2.Logic{
				Name:         logicToml.Name,
				ClassName:    logicToml.Class,
				BusinessName: businessName,
				Stage:        logicFile.Name,
			}
			if logicToml.Control.AB["domain"] != "" {
				tableLogic.LabDomain = logicToml.Control.AB["domain"]
				tableLogic.LabParam = logicToml.Control.AB["expParam"]
				tableLogic.LabActive = true

				if p := logicToml.Control.AB["paramHit"]; p == "1" {
					tableLogic.LabReverse = table2.LabReverseActive
				}
			}
			if logicToml.Control.SelectEdge != nil {
				tableLogic.ConditionEdge = logicToml.Control.SelectEdge
			}

			var params param2.Params
			for key, value := range logicToml.Config {
				if class.Params == nil {
					log.Errorf(context.Background(), "param %s not found", key)
					class.Params = &param2.MixParams{}
				}
				p := class.Params.FindByName(key)
				if p == nil {
					log.Errorf(context.Background(), "param %s not found", key)
					p = &param2.Param{Style: style.String}
				}
				params = append(params, &param2.Param{
					Name:  key,
					Style: p.Style,
					Value: value,
				})
			}
			tableLogic.Params = params
			tableLogic.Type = style.Logic(class.Type)
			logics = append(logics, tableLogic)
		}
	}

	return logics, nil

}

func (r *api) generateTableLogicsByStrategyFile(businessName string, classes table2.Classes, files []*tomlconfig.StrategyFile) (table2.Logics, table2.Strategies) {
	var allStrategies table2.Strategies
	var tableLogics table2.Logics

	for _, f := range files {
		var tableStrategies table2.Strategies
		for _, s := range f.Strategys {
			var strategyName string = extractStrategyName(s.Name)
			expName, group := splitNameAndGroup(s.AB.ExpParam)
			same := tableStrategies.FindSame(expName, s.AB.Domain)
			if same == nil {
				tableStrategies = append(tableStrategies, &table2.Strategy{
					Name:      strategyName,
					ExpDomain: s.AB.Domain,
					ExpName:   expName,
					ExpGroups: group,
					State:     table2.StrategyStateOnline,
				})
			} else {
				same.AddExpGroup(group)
			}

			for _, l := range s.Logics {
				class := classes.FindByName(l.Class)
				if class == nil {
					mockLogic := &table2.Logic{
						Name:         l.Name,
						ClassName:    "Null-" + l.Class,
						Description:  "mock",
						BusinessName: businessName,
						Stage:        l.Stage,
						Type:         style.Logic("null"),
					}
					tableLogics = append(tableLogics, mockLogic)
					log.Errorf(context.Background(), "class %s not found", l.Class)
					continue
				}
				var tableLogic = table2.Logic{
					Name:         l.Name,
					BusinessName: businessName,
					ExpBase:      l.Base,
					ExpGroup:     group,
					StrategyName: strategyName,
					Description:  l.Stage,
					ClassName:    l.Class,
					Stage:        l.Stage,
				}
				var params param2.Params
				for key, value := range l.Config {
					if class.Params == nil {
						log.Errorf(context.Background(), "param %s not found", key)
						class.Params = &param2.MixParams{}
					}
					p := class.Params.FindByName(key)
					if p == nil {
						log.Errorf(context.Background(), "param %s not found", key)
						p = &param2.Param{Style: style.String}
					}
					params = append(params, &param2.Param{
						Name:  key,
						Style: p.Style,
						Value: value,
					})
				}
				tableLogic.Params = params
				tableLogic.Type = style.Logic(class.Type)
				tableLogics = append(tableLogics, &tableLogic)
			}
		}
		allStrategies = append(allStrategies, tableStrategies...)
	}
	return tableLogics, allStrategies
}

func (r *api) generateGraphByFilePath(path_, branch string) (*tomlconfig.GraphFile, []*tomlconfig.LogicsFile, []*tomlconfig.StrategyFile, error) {
	graphFile := &tomlconfig.GraphFile{}

	content, err := r.gitClient.DownloadFile(branch, path_)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("fetch dir %s failed: %v", path_, err)
	}

	_, err = toml.Decode(string(content), graphFile)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("decode file %s failed: %v", path_, err)
	}

	stageDir := graphFile.BaseDir
	strategyDir := graphFile.StrategyDir

	logicsFiles := make([]*tomlconfig.LogicsFile, 0)

	base := path.Dir(path_)
	targetDirPath := path.Join(base, stageDir)

	contents, err := r.gitClient.FetchAllFilesByBranch(branch, targetDirPath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("fetch dir %s failed: %v", targetDirPath, err)
	}

	for p, content := range contents {
		logicsFile := &tomlconfig.LogicsFile{}
		_, err = toml.Decode(string(content), logicsFile)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("decode file %s failed: %v", p, err)
		}
		logicsFiles = append(logicsFiles, logicsFile)
	}

	var strategyFiles []*tomlconfig.StrategyFile

	strategyPath := path.Join(base, strategyDir)
	strategyContents, err := r.gitClient.FetchAllFilesByBranch(branch, strategyPath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("fetch dir %s failed: %v", targetDirPath, err)
	}

	for p, content := range strategyContents {
		sFile := &tomlconfig.StrategyFile{}
		_, err = toml.Decode(string(content), sFile)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("decode file %s failed: %v", p, err)
		}
		strategyFiles = append(strategyFiles, sFile)
	}

	return graphFile, logicsFiles, strategyFiles, nil
}

func splitNameAndGroup(expParam string) (string, string) {
	splits := strings.Split(expParam, "=")
	if len(splits) != 2 {
		log.Errorf(context.Background(), "expParams %s type err", expParam)
		return "", ""
	}
	return splits[0], splits[1]
}

func extractStrategyName(name string) string {
	splits := strings.Split(name, "-")
	return splits[0]
}
