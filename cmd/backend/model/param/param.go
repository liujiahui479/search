package param

import (
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
	"strings"
)

type MixParams struct {
	Options        []*Param `json:"options"`
	RequiredParams []*Param `json:"params"`
}

type Param struct {
	Name        string
	Style       style.Param
	Description string
	Value       string
}

type ExceptionParams struct {
	UnknownParams []*Param
	MissParams    []*Param
}

type Params []*Param

func (r *Params) ValidParams(targetClass *MixParams) ([]*Param, *ExceptionParams) {
	targetClassAllParams := make(map[string]*Param)
	for _, param := range targetClass.Options {
		targetClassAllParams[param.Name] = param
	}
	for _, param := range targetClass.RequiredParams {
		targetClassAllParams[param.Name] = param
	}

	var miss []*Param
	var unknown []*Param
	var correctParams []*Param
	for _, baseParam := range *r {
		targetParam, ok := targetClassAllParams[baseParam.Name]
		if !ok {
			unknown = append(unknown, baseParam)
			continue
		}
		if baseParam.Style != targetParam.Style {
			unknown = append(unknown, baseParam)
			continue
		}
		correctParams = append(correctParams, baseParam)
	}

	baseParams := make(map[string]*Param)
	for _, param := range correctParams {
		baseParams[param.Name] = param
	}

	for _, targetParam := range targetClass.RequiredParams {
		baseParam, ok := baseParams[targetParam.Name]
		if !ok {
			miss = append(miss, targetParam)
			continue
		}
		if baseParam.Style != targetParam.Style {
			miss = append(miss, targetParam)
		}
	}

	var exceptionParams *ExceptionParams
	if len(miss) > 0 || len(unknown) > 0 {
		exceptionParams = &ExceptionParams{
			UnknownParams: unknown,
			MissParams:    miss,
		}
	}
	return correctParams, exceptionParams
}

func (r *Params) FindByName(name string) *Param {
	for _, param := range *r {
		if param.Name == name {
			return param
		}
	}
	return nil
}

func (r *Params) FindByValue(name string) *Param {
	for _, param := range *r {
		if param.Value == name {
			return param
		}
	}
	return nil
}

func (r *Param) GetValueString() string {
	return r.Value
}

func (r *Params) ToMap() map[string]string {
	var result = make(map[string]string)
	for _, p := range *r {
		result[p.Name] = p.Value
	}
	return result
}

func (r *MixParams) FindByName(name string) *Param {
	for _, param := range r.RequiredParams {
		if param.Name == name {
			return param
		}
	}
	for _, param := range r.Options {
		if param.Name == name {
			return param
		}
	}

	for _, param := range r.RequiredParams {
		if strings.ToLower(param.Name) == name {
			return param
		}
	}
	for _, param := range r.Options {
		if strings.ToLower(param.Name) == name {
			return param
		}
	}

	return nil

}

type ExpParam struct {
	LabDomain string `json:"lab_domain"`
	LabID     string `json:"lab_id"`
}

type ExpParams []ExpParam
