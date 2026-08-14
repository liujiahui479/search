package api

import (
	"encoding/json"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"github.com/gin-gonic/gin"
)

func (r *api) createLogics(c *gin.Context) {
	req := view.Request{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	if req.ConfigID == 0 {
		c.JSON(400, r.createResponseWithCustomErr("config_id is required"))
		return
	}
	if len(req.Logics) < 1 {
		c.JSON(400, r.createResponseWithCustomErr("logics len is less than 1"))
		return
	}

	err = r.db.Create(req.Logics).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(req.Logics))
}

func (r *api) createLogic(c *gin.Context) {
	req := table2.Logic{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	if req.ConfigID == 0 || req.BusinessName == "" || req.Name == "" {
		c.JSON(400, r.createResponseWithCustomErr("config_id is required"))
		return
	}

	err = r.db.Omit("id").Model(&table2.Logic{}).Create(&req).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}

	r.db.Model(&table2.Config{}).
		Where("config_id = ? AND resource_name= ? AND business_name= ?", req.ConfigID, req.Name, req.BusinessName).
		Select("id").Updates(req)

	var graph table2.Graph
	err = r.db.Where("config_id = ? AND business_name = ?", req.ConfigID, req.BusinessName).First(&graph).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}

	if graph.Graph != nil {
		for _, group := range graph.Graph.Groups {
			if group.Name == req.Stage {
				group.Nodes = append(group.Nodes, &table2.Node{
					ID:   req.ID,
					Name: req.Name,
				})
			}
		}
	}
	graph.Graph.UpdateAllNodes()
	graph.Graph.CutEdge()
	err = r.db.Model(&graph).Omit("id").
		Where("config_id = ? AND business_name = ? ", graph.ConfigID, graph.BusinessName).
		Updates(&graph).Error
	if err != nil {
		c.JSON(503, r.createResponseWithErr(err))
		return
	}

	c.JSON(200, r.createResponseWithPayload(req))
}

func (r *api) updateLogic(c *gin.Context) {
	req := table2.Logic{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	if req.ConfigID == 0 || req.BusinessName == "" || req.Name == "" {
		c.JSON(400, r.createResponseWithCustomErr("config_id is required"))
		return
	}

	paramJson, _ := json.Marshal(req.Params)
	expsJson, _ := json.Marshal(req.Exps)
	err = r.db.Model(table2.Logic{}).
		Where("config_id = ? AND resource_name = ? AND business_name = ?", req.ConfigID, req.Name, req.BusinessName).
		Updates(map[string]interface{}{
			"params_json":          string(paramJson),
			"resource_description": req.Description,
			"lab_domain":           req.LabDomain,
			"lab_param":            req.LabParam,
			"lab_active":           req.LabActive,
			"exps":                 expsJson,
		}).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(req))
}

func (r *api) deleteLogic(c *gin.Context) {
	req := view.Request{}
	err := c.ShouldBindJSON(&req)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	if req.ConfigID == 0 {
		c.JSON(400, r.createResponseWithCustomErr("config_id is required"))
		return
	}
	if len(req.Logics) != 1 {
		c.JSON(400, r.createResponseWithCustomErr("logics len is not 1"))
		return
	}
	if req.Logics[0].ID == 0 {
		c.JSON(400, r.createResponseWithCustomErr("logic id is required"))
		return
	}

	err = r.db.Model(&table2.Logic{}).Delete(req.Logics, "id = ?", req.Logics[0].ID).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(req.Logics))
}

func (r *api) readLogics(c *gin.Context) {
	req := view.QueryParam{}
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	if req.ConfigID == 0 || req.BusinessName == "" {
		c.JSON(400, r.createResponseWithCustomErr("config_id is required"))
		return
	}

	var logics table2.Logics
	err = r.db.Find(&logics, "config_id = ? AND business_name = ?", req.ConfigID, req.BusinessName).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(logics))
}

func (r *api) readLogic(c *gin.Context) {
	req := view.QueryParam{}
	err := c.ShouldBindQuery(&req)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	if req.ConfigID == 0 || req.Name == "" || req.BusinessName == "" {
		c.JSON(400, r.createResponseWithCustomErr("config_id is required"))
		return
	}

	var logic table2.Logic
	err = r.db.First(&logic, "config_id = ? AND resource_name = ? AND business_name = ?", req.ConfigID, req.Name, req.BusinessName).Error
	if err != nil {
		c.JSON(502, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createResponseWithPayload(logic))
}
