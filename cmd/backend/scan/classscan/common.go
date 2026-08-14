package classscan

import (
	"context"
	"fmt"
	"go/ast"
	"path/filepath"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/param"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type GitContext struct {
	Repository string
	Branch     string
	CommitID   string
	Author     string
}

type Scanner func(gitCtx GitContext, filePath string, content any) (*table.Class, error)

const (
	KVDir       = "plutus/db"
	LogicDir    = "plutus"
	ResourceDir = "resource"
)
const (
	methodInitKV           = "InitKV"
	methodInitLogic        = "InitLogic"
	methodGenerateResource = "GenerateResource"

	methodProcessUser    = "ProcessUser"
	methodProcessRecall  = "ProcessRecall"
	methodProcessMerge   = "ProcessMerge"
	methodProcessSplit   = "ProcessSplit"
	methodProcessFilter  = "ProcessFilter"
	methodProcessMapping = "ProcessMapping"
)

const (
	tagInject   = "inject"
	tagOption   = "option"
	tagComment  = "comment"
	tagConfig   = "config"
	tagResource = "resource"
)

func isMethod(funcDecl *ast.FuncDecl) bool {
	return funcDecl.Recv != nil
}

func isStringType(expr ast.Expr) bool {
	if ident, ok := expr.(*ast.Ident); ok && ident.Name == "string" {
		return true
	}
	return false
}

func isMapStringString(expr ast.Expr) bool {

	if mapType, ok := expr.(*ast.MapType); ok {

		if key, ok := mapType.Key.(*ast.Ident); ok && key.Name == "string" {

			if value, ok := mapType.Value.(*ast.Ident); ok && value.Name == "string" {
				return true
			}
		}
	}
	return false
}

func isAnyType(expr ast.Expr) bool {
	if ident, ok := expr.(*ast.Ident); ok && ident.Name == "any" {
		return true
	}
	return false
}

func isErrorType(expr ast.Expr) bool {
	if ident, ok := expr.(*ast.Ident); ok && ident.Name == "error" {
		return true
	}
	return false
}

func buildFullClassName(repository, filePath, receiver string) string {

	dir := filepath.Dir(filePath)

	fullClassName := fmt.Sprintf("%s/%s.%s", repository, dir, receiver)
	return fullClassName
}

func parseParams(className string, ts *ast.TypeSpec) *param.MixParams {

	structType, ok := ts.Type.(*ast.StructType)
	if !ok {
		return nil
	}

	injectParams := make([]*param.Param, 0, len(structType.Fields.List))
	optionParams := make([]*param.Param, 0, len(structType.Fields.List))
	for _, field := range structType.Fields.List {
		fieldName, fieldType, tags, comment := getFieldInfo(field)

		if !isExported(fieldName) || (len(tags) == 0) {
			continue
		}

		if fieldType == "unknown" {
			log.Errorf(context.Background(), "%s field %s parse fail", className, fieldName)
		}

		if p := buildParam(fieldName, fieldType, tags[tagInject], tags[tagComment]); p != nil {
			p.Description = comment
			injectParams = append(injectParams, p)
		}

		if p := buildParam(fieldName, fieldType, tags[tagOption], tags[tagComment]); p != nil {
			p.Description = comment
			optionParams = append(optionParams, p)
		}

		if p := buildParam(fieldName, string(style.String), tags[tagConfig], tags[tagComment]); p != nil {
			p.Description = comment
			injectParams = append(injectParams, p)
		}

		if p := buildParam(fieldName, string(style.ResourceType), tags[tagResource], tags[tagComment]); p != nil {
			p.Description = comment
			injectParams = append(injectParams, p)
		}

	}

	if len(injectParams) == 0 && len(optionParams) == 0 {
		return nil
	}
	return &param.MixParams{
		Options:        optionParams,
		RequiredParams: injectParams,
	}
}

func parseDescription(ts *ast.GenDecl) (string, style.Logic) {

	var comment string
	var logicType string

	if ts.Doc == nil {
		return "", style.BaseLogic
	}
	for _, line := range ts.Doc.List {
		commentLine := strings.ReplaceAll(line.Text, "//", "")
		if strings.Contains(commentLine, "@TYPE:") {
			typeStr := strings.ReplaceAll(commentLine, "@TYPE:", "")
			logicType = strings.TrimSpace(typeStr)
		} else {
			comment = comment + commentLine
		}
	}
	return comment, style.GetLogicType(logicType)
}

func getFieldInfo(field *ast.Field) (string, string, map[string]string, string) {
	return getFieldName(field), getFieldType(field.Type), getFieldTags(field), getFeildComment(field)
}

func getFeildComment(field *ast.Field) string {
	if field.Doc != nil {
		return field.Doc.Text()
	}
	if field.Comment != nil {
		return field.Comment.Text()
	}
	return ""
}

func getFieldName(field *ast.Field) string {
	if len(field.Names) > 0 {
		return field.Names[0].Name
	}
	return ""
}

func getFieldType(fieldType ast.Expr) string {
	switch t := fieldType.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + getFieldType(t.X)
	case *ast.SelectorExpr:
		return t.X.(*ast.Ident).Name + "." + t.Sel.Name
	case *ast.ArrayType:
		return "[]" + getFieldType(t.Elt)
	case *ast.MapType:
		return "map[" + getFieldType(t.Key) + "]" + getFieldType(t.Value)
	case *ast.IndexListExpr:
		base := getFieldType(t.X)
		params := make([]string, len(t.Indices))
		for i, param := range t.Indices {
			params[i] = getFieldType(param)
		}
		return base + "[" + strings.Join(params, ", ") + "]"
	case *ast.IndexExpr:
		base := getFieldType(t.X)
		index := getFieldType(t.Index)
		return base + "[" + index + "]"
	default:
		return "unknown"
	}
}

func getFieldTags(field *ast.Field) map[string]string {
	tags := make(map[string]string)
	if field.Tag != nil {

		tagValue := field.Tag.Value[1 : len(field.Tag.Value)-1]

		pairs := strings.Split(tagValue, " ")
		for _, pair := range pairs {

			if idx := strings.Index(pair, ":"); idx != -1 {
				key := pair[:idx]
				value := pair[idx+1:]

				if len(value) > 0 && value[0] == '"' {
					value = value[1:]
				}
				if len(value) > 0 && value[len(value)-1] == '"' {
					value = value[:len(value)-1]
				}
				tags[key] = value
			}
		}
	}
	return tags
}

func isExported(name string) bool {
	return len(name) > 0 && name[0] >= 'A' && name[0] <= 'Z'
}

func buildParam(fieldName, fieldType, tagValue, comment string) *param.Param {
	if tagValue == "" {
		return nil
	}
	return &param.Param{
		Name:        replaceFieldNameWitchInject(fieldName, tagValue),
		Style:       style.ParseStyleParam(fieldType),
		Description: comment,
	}
}

func replaceFieldNameWitchInject(fieldName string, tagValue string) string {
	if tagValue == "-" {
		return fieldName
	}
	return tagValue
}
