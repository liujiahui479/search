package api

import (
	"fmt"
	"github.com/gin-gonic/gin"
)

func (r *api) record(c *gin.Context) {
	fmt.Println("----record", c.Request, c.Params)
	c.Next()
}

func (r *api) getRecord(c *gin.Context) {

}
