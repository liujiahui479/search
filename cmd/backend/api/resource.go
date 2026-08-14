package api

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/param"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"sort"

	"git.in.zhihu.com/ad-engine/tower/internal/service"

	"net/http"
	"strings"

	"git.in.zhihu.com/go/base/telemetry/log"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func (r *api) createResourceInfo(c *gin.Context) {
	var req view.Request

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	if req.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("config id is required"))
		return
	}

	if len(req.Resources) != 1 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("resources len is not 1"))
		return
	}

	err = r.db.Omit("id").Create(&req.Resources[0]).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(err))
		return
	}
	c.JSON(http.StatusOK, r.createResponseWithPayload(&req.Resources[0]))
}

func (r *api) deleteResourceInfo(c *gin.Context) {
	var req view.Request

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	if req.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("config id is required"))
		return
	}

	if len(req.Resources) != 1 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("resources len is not 1"))
		return
	}

	if req.Resources[0].ID == 0 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("resource id is required"))
		return
	}

	err = r.db.Delete(&table2.Resource{}, req.Resources[0].ID).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}
	c.JSON(http.StatusOK, r.createDefaultResponse())
}

func (r *api) updateResourceInfo(c *gin.Context) {
	var req view.Request

	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	if req.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("config id is required"))
		return
	}

	if len(req.Resources) != 1 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("resources len is not 1"))
		return
	}

	if req.Resources[0].ID == 0 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("resource id is required"))
		return
	}

	err = r.db.Omit("id").Model(&req.Resources[0]).Updates(&req.Resources[0]).Where("id", req.Resources[0].ID).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(err))
		return
	}

	c.JSON(http.StatusOK, r.createDefaultResponse())
}

func (r *api) readResourceInfo(c *gin.Context) {
	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	if req.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("config id is required"))
		return
	}

	var resources table2.Resources
	if req.Type == "" {
		err = r.db.Where("config_id = ? AND resource_name like ?", req.ConfigID, fmt.Sprintf(`%%%s%%`, req.Name)).Find(&resources).Error
	} else {
		err = r.db.Where("config_id = ? AND resource_type in ? AND resource_name like ?", req.ConfigID, strings.Split(req.Type, ","), fmt.Sprintf(`%%%s%%`, req.Name)).Find(&resources).Error
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(err))
		return
	}

	sort.Slice(resources, func(i, j int) bool {
		return resources[i].UpdatedAt.After(resources[j].UpdatedAt)
	})

	c.JSON(http.StatusOK, r.createResponseWithPayload(&resources))
}

func (r *api) getResourceByName(c *gin.Context) {
	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	if req.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("config id is required"))
		return
	}

	if req.Name == "" {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("name is required"))
		return
	}

	var resource table2.Resource
	err = r.db.Where("config_id = ? AND resource_name = ?", req.ConfigID, req.Name).First(&resource).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(err))
		return
	}

	c.JSON(http.StatusOK, r.createResponseWithPayload(&resource))
}

func (r *api) initResource(config table2.Config, serviceOption *service.Option) error {
	var template table2.Template
	err := r.db.First(&template, "branch_name = ?", config.ClassBranch).Error
	if err != nil {
		return err
	}

	var targetClasses table2.Classes
	err = r.db.Where("commit_id = ? AND branch = ?", template.CommitID, template.BranchName).Find(&targetClasses).Error
	if err != nil {
		return err
	}

	if len(targetClasses) == 0 {
		return fmt.Errorf("no classes found for config id %d,commitID,%v", config.ID, template.CommitID)
	}

	var resources table2.Resources
	for _, r := range serviceOption.Resource.CommonResource {
		class := targetClasses.FindByName(r.Driver)
		if class == nil {
			log.Errorf(context.Background(), "class %s not found", r.Driver)
			continue
		}
		resource := &table2.Resource{
			ConfigID:    config.ID,
			Type:        style.Resource(class.Type),
			ClassName:   class.ClassName,
			Name:        r.Name,
			Description: class.Description,
		}

		var params param.Params
		for k, v := range r.Config {
			paramType := class.Params.FindByName(k)
			if paramType == nil {
				log.Errorf(context.Background(), "param %s not found", k)
				paramType = &param.Param{Name: k, Style: style.String}
			}
			p := param.Param{
				Name:  paramType.Name,
				Value: v,
				Style: paramType.Style,
			}
			params = append(params, &p)
		}
		resource.Params = params

		resources = append(resources, resource)
	}

	for _, r := range serviceOption.Resource.KVResource {
		class := targetClasses.FindByName(r.Driver)
		if class == nil {
			log.Errorf(context.Background(), "class %s not found", r.Driver)
			continue
		}
		resource := &table2.Resource{
			ConfigID:    config.ID,
			Type:        style.Resource(class.Type),
			ClassName:   class.ClassName,
			Name:        r.Name,
			Description: class.Description,
		}

		var params param.Params
		for k, v := range r.BizConfig {
			paramType := class.Params.FindByName(k)
			if paramType == nil {
				log.Errorf(context.Background(), "param %s not found", k)
				paramType = &param.Param{Name: k, Style: style.String}
			}
			p := param.Param{
				Name:  paramType.Name,
				Value: v,
				Style: paramType.Style,
			}
			params = append(params, &p)
		}
		resource.Params = params

		resources = append(resources, resource)
	}

	if len(resources) == 0 {
		log.Errorf(context.Background(), "resources is empty")
		return nil
	}

	err = r.db.Transaction(func(tx *gorm.DB) error {
		err := tx.Delete(&table2.Resource{}, "config_id = ?", config.ID).Error
		if err != nil {
			return err
		}
		err = tx.Create(&resources).Error
		if err != nil && err != gorm.ErrEmptySlice {
			return err
		}
		return nil
	})

	return err
}

type resourceTopologyNode struct {
	ID           string           `json:"ID"`
	Label        string           `json:"Label"`
	NodeType     string           `json:"NodeType"`
	ResourceType string           `json:"ResourceType"`
	Description  string           `json:"Description"`
	BusinessName string           `json:"BusinessName"`
	ClassName    string           `json:"ClassName"`
	Stage        string           `json:"Stage"`
	Resource     *table2.Resource `json:"Resource,omitempty"`
}

type resourceTopologyEdge struct {
	ID     string `json:"ID"`
	Source string `json:"Source"`
	Target string `json:"Target"`
}

type resourceTopologyGraph struct {
	Nodes []*resourceTopologyNode `json:"Nodes"`
	Edges []*resourceTopologyEdge `json:"Edges"`
}

func topoFilterSubgraph(
	allNodes []*resourceTopologyNode,
	allEdges []*resourceTopologyEdge,
	targetID string,
) ([]*resourceTopologyNode, []*resourceTopologyEdge) {
	fwd := make(map[string][]string)
	bwd := make(map[string][]string)
	for _, e := range allEdges {
		fwd[e.Source] = append(fwd[e.Source], e.Target)
		bwd[e.Target] = append(bwd[e.Target], e.Source)
	}

	ancestors := make(map[string]bool)
	queue := []string{targetID}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if ancestors[curr] {
			continue
		}
		ancestors[curr] = true
		for _, n := range bwd[curr] {
			if !ancestors[n] {
				queue = append(queue, n)
			}
		}
	}

	descendants := make(map[string]bool)
	queue = []string{targetID}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if descendants[curr] {
			continue
		}
		descendants[curr] = true
		for _, n := range fwd[curr] {
			if !descendants[n] {
				queue = append(queue, n)
			}
		}
	}

	visited := make(map[string]bool, len(ancestors)+len(descendants))
	for k := range ancestors {
		visited[k] = true
	}
	for k := range descendants {
		visited[k] = true
	}

	filteredNodes := make([]*resourceTopologyNode, 0)
	for _, n := range allNodes {
		if visited[n.ID] {
			filteredNodes = append(filteredNodes, n)
		}
	}
	filteredEdges := make([]*resourceTopologyEdge, 0)
	for _, e := range allEdges {
		if visited[e.Source] && visited[e.Target] {
			filteredEdges = append(filteredEdges, e)
		}
	}
	return filteredNodes, filteredEdges
}

func (r *api) getResourceTopology(c *gin.Context) {
	var req view.QueryParam
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}
	if req.ConfigID == 0 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("config id is required"))
		return
	}

	var resources table2.Resources
	if err := r.db.Find(&resources, "config_id = ?", req.ConfigID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(err))
		return
	}

	var logics table2.Logics
	if err := r.db.Find(&logics, "config_id = ?", req.ConfigID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(err))
		return
	}

	resourceNameSet := make(map[string]bool)
	for _, res := range resources {
		resourceNameSet[res.Name] = true
	}

	nodes := make([]*resourceTopologyNode, 0, len(resources))
	edges := make([]*resourceTopologyEdge, 0)
	addedLogicNodes := make(map[string]bool)

	for _, res := range resources {
		resCopy := res
		nodes = append(nodes, &resourceTopologyNode{
			ID:           "resource:" + res.Name,
			Label:        res.Name,
			NodeType:     "resource",
			ResourceType: string(res.Type),
			Description:  res.Description,
			ClassName:    res.ClassName,
			Resource:     resCopy,
		})
	}

	for _, res := range resources {
		var p param.Params = res.Params
		for _, param := range p {
			if param.Style == style.ResourceType && resourceNameSet[param.Value] {
				edges = append(edges, &resourceTopologyEdge{
					ID:     fmt.Sprintf("resource:%s->resource:%s", res.Name, param.Value),
					Source: "resource:" + res.Name,
					Target: "resource:" + param.Value,
				})
			}
		}
	}

	for _, logic := range logics {
		var p param.Params = logic.Params
		for _, param := range p {
			if param.Style == style.ResourceType && resourceNameSet[param.Value] {
				logicNodeID := "logic:" + logic.Name
				if !addedLogicNodes[logicNodeID] {
					nodes = append(nodes, &resourceTopologyNode{
						ID:           logicNodeID,
						Label:        logic.Name,
						NodeType:     "logic",
						ResourceType: string(logic.Type),
						Description:  logic.Description,
						BusinessName: logic.BusinessName,
						ClassName:    logic.ClassName,
						Stage:        logic.Stage,
					})
					addedLogicNodes[logicNodeID] = true
				}
				edges = append(edges, &resourceTopologyEdge{
					ID:     fmt.Sprintf("logic:%s->resource:%s", logic.Name, param.Value),
					Source: logicNodeID,
					Target: "resource:" + param.Value,
				})
			}
		}
	}

	if req.Name != "" {
		nodes, edges = topoFilterSubgraph(nodes, edges, req.Name)
	}

	c.JSON(http.StatusOK, r.createResponseWithPayload(&resourceTopologyGraph{
		Nodes: nodes,
		Edges: edges,
	}))
}

func (r *api) getDependency(c *gin.Context) {
	var req view.QueryParam
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	var resources table2.Resources
	err = r.db.Find(&resources, "config_id = ?", req.ConfigID).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(err))
		return
	}
	var logics table2.Logics
	err = r.db.Find(&logics, "config_id = ?", req.ConfigID).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, r.createResponseWithErr(err))
		return
	}
	dependLogics := make([]table2.Logic, 0)
	dependResources := make([]table2.Resource, 0)
	for _, resource := range resources {
		var p param.Params = resource.Params
		if p := p.FindByValue(req.Name); p != nil && p.Style == style.ResourceType {
			dependResources = append(dependResources, *resource)
		}
	}

	for _, logic := range logics {
		var p param.Params = logic.Params
		if p := p.FindByValue(req.Name); p != nil && p.Style == style.ResourceType {
			dependLogics = append(dependLogics, *logic)
		}
	}
	c.JSON(http.StatusOK, r.createResponseWithPayload(&view.ConfigDetail{
		Resources: dependResources,
		Logics:    dependLogics,
	}))
}
