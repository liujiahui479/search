package classscan

import (
	"context"
	"fmt"
	"git.in.zhihu.com/go/base/telemetry/log"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/param"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
)

func ResourceScanner(gitCtx GitContext, filePath string, content any) (*table.Class, error) {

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
			if implementsGenerateResource(x) {
				switch tye := x.Recv.List[0].Type.(type) {
				case *ast.StarExpr:
					receiver = tye.X.(*ast.Ident).Name
				case *ast.Ident:
					receiver = tye.Name
				}
				res.Repo = gitCtx.Repository
				res.Branch = gitCtx.Branch
				res.CommitID = gitCtx.CommitID
				res.ClassName = buildFullClassName(res.Repo, filePath, receiver)
				res.Type = parseResourceType(res.ClassName)
				return false
			}
		}
		return true
	})

	if receiver == "" {
		return nil, fmt.Errorf("no GenerateResource method, path: %s", filePath)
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

func implementsGenerateResource(funcDecl *ast.FuncDecl) bool {

	if isMethod(funcDecl) && funcDecl.Name.Name == methodGenerateResource {

		if len(funcDecl.Type.Params.List) == 2 && len(funcDecl.Type.Results.List) == 2 {
			firstParamType := funcDecl.Type.Params.List[0].Type
			secondParamType := funcDecl.Type.Params.List[1].Type
			firstReturnType := funcDecl.Type.Results.List[0].Type
			secondReturnType := funcDecl.Type.Results.List[1].Type

			if isStringType(firstParamType) && isMapStringString(secondParamType) && isAnyType(firstReturnType) && isErrorType(secondReturnType) {
				return true
			}
		}
	}
	return false
}

func parseResourceType(className string) string {
	switch {
	case strings.Contains(className, "http"):
		return string(style.HTTP)
	case strings.Contains(className, "consumer") && strings.Contains(className, "kafka"):
		return string(style.KafkaConsumer)
	case strings.Contains(className, "producer") && strings.Contains(className, "kafka"):
		return string(style.KafkaProducer)
	case strings.Contains(className, "kafka"):
		return string(style.Kafka)
	case strings.Contains(className, "mysql"):
		return string(style.Database)
	case strings.Contains(className, "redis"):
		return string(style.Redis)
	case strings.Contains(className, "grpc"):
		return string(style.RPCGRPC)
	case strings.Contains(className, "thrift"):
		return string(style.RPCThrift)
	}
	return ""
}
