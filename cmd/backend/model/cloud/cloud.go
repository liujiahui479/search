package cloud

import "time"

type CloudAppAuth struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	FullName    string        `json:"full_name"`
	Members     []CloudMember `json:"members"`
}
type CloudMember struct {
	RoleName string `json:"role_name"`
	Users    []struct {
		EmailPrefix string `json:"email_prefix"`
		Name        string `json:"name"`
	} `json:"users"`
}

type CloudApp struct {
	Type     string      `json:"type"`
	Name     string      `json:"name"`
	FullName string      `json:"full_name"`
	Children []*CloudApp `json:"children"`
}

type CloudApps struct {
	Children []*CloudApp `json:"children"`
}

type KVCloud struct {
	Name  string
	Label string
}

type SandBox struct {
	SandboxApp []SandBoxApp `json:"sandbox_app"`
}

type SandBoxApp struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	FullName  string    `json:"full_name"`
	Type      string    `json:"type"`
	UpDatedAt time.Time `json:"updated_at"`
}

func ConvertAppToKVCloud(apps []*CloudApp, result *[]*KVCloud) {
	for _, app := range apps {
		if app.Type == "app" {

			*result = append(*result, &KVCloud{
				Name:  app.Name,
				Label: app.FullName,
			})
		}

		if len(app.Children) > 0 {
			ConvertAppToKVCloud(app.Children, result)
		}
	}
}

type CloudResource struct {
	ID           int64  `json:"id"`
	AppName      string `json:"name"`
	ResourceType string `json:"resource_type"`
	InstanceName string `json:"instance_name"`
	RegionName   string `json:"region_name"`
}

type CloudResources struct {
	Data []*CloudResource `json:"data"`
}

func ConvertResource(resources []*CloudResource) (result map[string][]*KVCloud) {
	result = make(map[string][]*KVCloud)
	for _, resource := range resources {
		if resource.RegionName == "pek02" {
			result[resource.ResourceType] = append(result[resource.ResourceType], &KVCloud{
				Name:  resource.InstanceName,
				Label: resource.InstanceName,
			})
		}
	}
	return result
}
