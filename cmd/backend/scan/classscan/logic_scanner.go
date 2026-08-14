package classscan

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"

	"git.in.zhihu.com/go/base/telemetry/log"

	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/param"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
)

func LogicScanner(gitCtx GitContext, filePath string, content any) (*table.Class, error) {

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, content, parser.ParseComments)
	if err != nil {
		log.Errorf(context.Background(), "parse file err: %v", err)
		return nil, err
	}

	res := &table.Class{}

	var receiver string
	var ok bool
	var interfaceType style.Logic

	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:

			if slices.Contains(style.LogicTypeList, interfaceType) {
				return false
			}

			if interfaceType, receiver, ok = detectLogicInterface(x); ok {
				res = &table.Class{
					Repo:      gitCtx.Repository,
					Branch:    gitCtx.Branch,
					CommitID:  gitCtx.CommitID,
					ClassName: buildFullClassName(gitCtx.Repository, filePath, receiver),
					Type:      string(interfaceType),
				}
				return false
			}
		}
		return true
	})

	if res.ClassName == "" {
		return nil, fmt.Errorf("no logic interface method found, path: %s", filePath)
	}

	var logicTypeFromComment style.Logic

	for _, s := range node.Decls {
		if f, ok := s.(*ast.GenDecl); ok {
			for _, spec := range f.Specs {
				if t, ok := spec.(*ast.TypeSpec); ok {
					if t.Name.Name == receiver {
						res.Description, logicTypeFromComment = parseDescription(f)

						if logicTypeFromComment != style.BaseLogic {
							res.Type = string(logicTypeFromComment)
						} else {
							res.Type = string(interfaceType)
						}
					}
				}
			}
		}
	}

	ast.Inspect(node, func(n ast.Node) bool {
		switch ts := n.(type) {
		case *ast.TypeSpec:
			if ts.Name.Name == receiver {
				res.Params = parseParams(res.ClassName, ts)

				res.Params = param.MergeParam(res.Params, param.GetBaseParamByLogicType(style.Logic(res.Type)))
				return false
			}
		}
		return true
	})

	return res, nil
}

func detectLogicInterface(funcDecl *ast.FuncDecl) (style.Logic, string, bool) {
	var receiverStructName string
	if !isMethod(funcDecl) {
		return style.BaseLogic, receiverStructName, false
	}
	switch t := funcDecl.Recv.List[0].Type.(type) {
	case *ast.Ident:
		receiverStructName = t.Name
	case *ast.StarExpr:
		switch t := t.X.(type) {
		case *ast.Ident:
			receiverStructName = t.Name
		default:
			return style.BaseLogic, receiverStructName, false
		}
	default:
		return style.BaseLogic, receiverStructName, false
	}

	methodName := funcDecl.Name.Name

	switch methodName {
	case methodProcessUser:

		if isUserInterface(funcDecl) {
			return style.User, receiverStructName, true
		}
	case methodProcessRecall:

		if isRecallInterface(funcDecl) {
			return style.Recall, receiverStructName, true
		}
	case methodProcessMerge:

		if isMergeInterface(funcDecl) {
			return style.Merge, receiverStructName, true
		}
	case methodProcessSplit:

		if isSplitInterface(funcDecl) {
			return style.Split, receiverStructName, true
		}
	case methodProcessFilter:

		if isFilterInterface(funcDecl) {
			return style.Filter, receiverStructName, true
		}
	case methodProcessMapping:

		if isMappingInterface(funcDecl) {
			return style.Mapping, receiverStructName, true
		}
	case methodInitLogic:

		if isInitLogicInterface(funcDecl) {
			return style.BaseLogic, receiverStructName, true
		}
	}

	return style.BaseLogic, receiverStructName, false
}

func isUserInterface(funcDecl *ast.FuncDecl) bool {
	if funcDecl.Type.Params == nil || funcDecl.Type.Results == nil {
		return false
	}

	if len(funcDecl.Type.Params.List) != 3 || len(funcDecl.Type.Results.List) != 1 {
		return false
	}

	return isErrorType(funcDecl.Type.Results.List[0].Type)
}

func isRecallInterface(funcDecl *ast.FuncDecl) bool {
	if funcDecl.Type.Params == nil || funcDecl.Type.Results == nil {
		return false
	}

	if len(funcDecl.Type.Params.List) != 3 || len(funcDecl.Type.Results.List) != 2 {
		return false
	}

	return isErrorType(funcDecl.Type.Results.List[1].Type)
}

func isMergeInterface(funcDecl *ast.FuncDecl) bool {
	if funcDecl.Type.Params == nil || funcDecl.Type.Results == nil {
		return false
	}

	if len(funcDecl.Type.Params.List) != 4 || len(funcDecl.Type.Results.List) != 2 {
		return false
	}

	return isErrorType(funcDecl.Type.Results.List[1].Type)
}

func isSplitInterface(funcDecl *ast.FuncDecl) bool {
	if funcDecl.Type.Params == nil || funcDecl.Type.Results == nil {
		return false
	}

	if len(funcDecl.Type.Params.List) != 4 || len(funcDecl.Type.Results.List) != 2 {
		return false
	}

	return isErrorType(funcDecl.Type.Results.List[1].Type)
}

func isFilterInterface(funcDecl *ast.FuncDecl) bool {
	if funcDecl.Type.Params == nil || funcDecl.Type.Results == nil {
		return false
	}

	if len(funcDecl.Type.Params.List) != 4 || len(funcDecl.Type.Results.List) != 2 {
		return false
	}

	return isErrorType(funcDecl.Type.Results.List[1].Type)
}

func isMappingInterface(funcDecl *ast.FuncDecl) bool {
	if funcDecl.Type.Params == nil || funcDecl.Type.Results == nil {
		return false
	}

	if len(funcDecl.Type.Params.List) != 4 || len(funcDecl.Type.Results.List) != 1 {
		return false
	}

	return isErrorType(funcDecl.Type.Results.List[0].Type)
}

func isInitLogicInterface(funcDecl *ast.FuncDecl) bool {
	if funcDecl.Type.Params == nil || funcDecl.Type.Results == nil {
		return false
	}

	if len(funcDecl.Type.Params.List) != 2 || len(funcDecl.Type.Results.List) != 2 {
		return false
	}
	firstParamType := funcDecl.Type.Params.List[0].Type
	secondParamType := funcDecl.Type.Params.List[1].Type
	firstReturnType := funcDecl.Type.Results.List[0].Type
	secondReturnType := funcDecl.Type.Results.List[1].Type

	return isStringType(firstParamType) && isMapStringString(secondParamType) && isAnyType(firstReturnType) && isErrorType(secondReturnType)
}
