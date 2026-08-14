package api

import (
	"encoding/json"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/cloud"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/view"
	"github.com/gin-gonic/gin"
	"io"
	"maps"
	"net/http"
	"os"
	"sort"
)

const cloudAppsUrl = "https://cloud.in.zhihu.com/api/v1/tree?all=true"
const cloudSandBoxUrl = "https://cloud.in.zhihu.com/api/v1/nodes/1/children?view=sandbox"
const cloudAppResourceUrl = "https://r.in.zhihu.com/api/res/envs/app/%s/instances?resourceType=%s&zoneName=online"

func (r *api) cloudApps(c *gin.Context) {
	request, err := http.NewRequest("GET", cloudAppsUrl, nil)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}
	request.Header.Set("sherman-api-key", os.Getenv("CLOUD_KEY"))
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}
	bytes, err := io.ReadAll(response.Body)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var cloudApps cloud.CloudApps
	if err := json.Unmarshal(bytes, &cloudApps); err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	kvClouds := []*cloud.KVCloud{}
	cloud.ConvertAppToKVCloud(cloudApps.Children, &kvClouds)
	c.JSON(200, r.createResponseWithPayload(kvClouds))
}

var resourceTypes = []string{"mysql", "tidb", "redis"}

func (r *api) cloudResources(c *gin.Context) {
	var query view.CloudParam
	err := c.ShouldBindQuery(&query)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	kvClouds := make(map[string][]*cloud.KVCloud)
	for _, resourceType := range resourceTypes {
		cloudReq := fmt.Sprintf(cloudAppResourceUrl, query.CloudAppName, resourceType)
		request, err := http.NewRequest("GET", cloudReq, nil)
		if err != nil {
			c.JSON(500, r.createResponseWithErr(err))
			return
		}
		request.Header.Set("sherman-api-key", os.Getenv("CLOUD_KEY"))
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			c.JSON(500, r.createResponseWithErr(err))
			return
		}
		bytes, err := io.ReadAll(response.Body)
		if err != nil {
			c.JSON(500, r.createResponseWithErr(err))
			return
		}
		var cloudResources cloud.CloudResources
		if err := json.Unmarshal(bytes, &cloudResources); err != nil {
			c.JSON(500, r.createResponseWithErr(err))
			return
		}

		maps.Copy(kvClouds, cloud.ConvertResource(cloudResources.Data))
	}

	c.JSON(200, r.createResponseWithPayload(kvClouds))
}

func (r *api) sandboxList(c *gin.Context) {
	request, err := http.NewRequest("GET", cloudSandBoxUrl, nil)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}
	request.Header.Set("sherman-api-key", os.Getenv("CLOUD_KEY"))
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}
	bytes, err := io.ReadAll(response.Body)
	if err != nil {
		c.JSON(500, r.createResponseWithErr(err))
		return
	}

	var sandbox cloud.SandBox
	if err := json.Unmarshal(bytes, &sandbox); err != nil {
		c.JSON(501, r.createResponseWithErr(err))
	}
	var result []cloud.SandBoxApp = sandbox.SandboxApp

	sort.Slice(result, func(i, j int) bool {
		return result[i].UpDatedAt.After(result[j].UpDatedAt)
	})
	c.JSON(200, r.createResponseWithPayload(result))
}
