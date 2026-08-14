package classscan

import (
	"context"
	"fmt"
	"git.in.zhihu.com/go/base/telemetry/log"
	"go/ast"
	"go/parser"
	"go/token"

	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/param"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
)

func KVScanner(gitCtx GitContext, filePath string, content any) (*table.Class, error) {

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filePath, content, parser.ParseComments)
	if err != nil {
		log.Errorf(context.Background(), "parse file err: %v", err)
		return nil, err
	}

	res := &table.Class{}

	var receiver string
	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if implementsInitKV(x) {
				receiver = x.Recv.List[0].Type.(*ast.StarExpr).X.(*ast.Ident).Name
				res.Repo = gitCtx.Repository
				res.Branch = gitCtx.Branch
				res.CommitID = gitCtx.CommitID
				res.ClassName = buildFullClassName(res.Repo, filePath, receiver)
				res.Type = string(style.KV)
				return false
			}
		}
		return true
	})

	if receiver == "" {
		return nil, fmt.Errorf("no InitKV method, path: %s", filePath)
	}

	ast.Inspect(node, func(n ast.Node) bool {
		switch ts := n.(type) {
		case *ast.TypeSpec:
			if ts.Name.Name == receiver {
				res.Params = parseParams(res.ClassName, ts)

				res.Params = param.MergeParam(res.Params, param.GetBaseParamByResourceType(style.Resource(res.Type)))

				return false
			}
		}
		return true
	})
	return res, nil
}

func implementsInitKV(funcDecl *ast.FuncDecl) bool {

	if isMethod(funcDecl) && funcDecl.Name.Name == methodInitKV {

		if len(funcDecl.Type.Params.List) == 1 && len(funcDecl.Type.Results.List) == 2 {
			paramType := funcDecl.Type.Params.List[0].Type
			firstReturnType := funcDecl.Type.Results.List[0].Type
			secondReturnType := funcDecl.Type.Results.List[1].Type

			if isMapStringString(paramType) && isAnyType(firstReturnType) && isErrorType(secondReturnType) {
				return true
			}
		}
	}
	return false
}
