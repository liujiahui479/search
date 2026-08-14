package api

import (
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"github.com/gin-gonic/gin"
)

func (r *api) appList(c *gin.Context) {
	var apps []table.App
	err := r.db.Find(&apps).Error
	if err != nil {
		c.JSON(400, r.createResponseWithErr(err))
		return

	}
	c.JSON(200, r.createResponseWithPayload(&view.ServiceList{Apps: apps}))
}

func (r *api) createAPP(c *gin.Context) {
	var app table.App

	err := c.ShouldBindJSON(&app)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	err = r.db.Omit("id").Create(&app).Error
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}
	c.JSON(200, r.createDefaultResponse())
}
