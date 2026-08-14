package api

import (
	"errors"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"github.com/gin-gonic/gin"
	"net/http"
)

func (r *api) enumLogic(c *gin.Context) {
	var query view.QueryParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(501, r.createResponseWithErr(err))
		return
	}

	switch query.Name {
	case "logic":
		tmp := append(style.LogicTypeList, style.BaseLogic)
		c.JSON(200, r.createResponseWithPayload(tmp))
	case "resource":
		c.JSON(200, r.createResponseWithPayload(style.ResourceTypeList))
	case "style":
		c.JSON(200, r.createResponseWithPayload(style.StyleTypeList))
	default:
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(errors.New("unknown name")))
	}
}
