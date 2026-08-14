package main

import (
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/script/gencode/meta"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"strings"
)

func ScanFileWithLogic(filename string) meta.Meta {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, nil, parser.ParseComments)
	if err != nil {
		log.Fatalf("Failed to parse file: %s", err)
	}

	logicMeta := meta.Meta{}

	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if x.Recv != nil && x.Name.Name == "InitLogic" {
				if len(x.Type.Results.List) == 2 && x.Type.Results.List[0].Type.(*ast.Ident).Name == "any" && x.Type.Results.List[1].Type.(*ast.Ident).Name == "error" {
					reciever := x.Recv.List[0].Type.(*ast.StarExpr).X.(*ast.Ident).Name
					logicMeta.StructName = reciever
				}
			}
		}
		return true
	})
	return logicMeta
}

func generateLogicFuncStatement(metas []*meta.Meta, classByApp map[string]struct{}) []ast.Stmt {

	stmts := make([]ast.Stmt, 0, len(metas))

	for _, meta := range metas {
		driver := fmt.Sprintf("%s.%s", meta.PkgPath, meta.StructName)
		_, driver, _ = strings.Cut(driver, "git.in.zhihu.com/")

		if _, ok := classByApp[driver]; !ok {
			continue
		}

		callExpr := &ast.ExprStmt{
			X: &ast.CallExpr{

				Fun: &ast.SelectorExpr{
					X:   ast.NewIdent("receiver"),
					Sel: ast.NewIdent("AddLogicMeta"),
				},

				Args: []ast.Expr{

					ast.NewIdent(fmt.Sprintf(`"%s"`, driver)),

					&ast.CompositeLit{
						Type: &ast.SelectorExpr{
							X:   ast.NewIdent(`&` + meta.PkgName),
							Sel: ast.NewIdent(meta.StructName),
						},
					},
				},
			},
		}

		stmts = append(stmts, callExpr)
	}

	return stmts
}
