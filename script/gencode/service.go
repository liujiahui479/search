package main

import (
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/script/gencode/meta"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"slices"
	"strings"
)

func ScanFileWithService(filename string) meta.Meta {

	fset := token.NewFileSet()

	node, err := parser.ParseFile(fset, filename, nil, parser.AllErrors)
	if err != nil {
		log.Fatalf("Failed to parse file: %s", err)
	}

	logicMeta := meta.Meta{}

	structNames := make([]string, 0, 10)

	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.TypeSpec:
			if _, ok := x.Type.(*ast.StructType); ok {

				structNames = append(structNames, x.Name.Name)
			}
		}
		return true
	})

	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if x.Recv != nil && x.Name.Name == "RegisterService" {
				reciever := x.Recv.List[0].Type.(*ast.StarExpr).X.(*ast.Ident).Name
				if slices.Contains(structNames, reciever) {
					logicMeta.StructName = reciever
				}
			}
		}
		return true
	})

	return logicMeta
}

func generateServiceFuncStatement(metas []*meta.Meta, classByApp map[string]struct{}) []ast.Stmt {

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
					Sel: ast.NewIdent("AddServiceMeta"),
				},

				Args: []ast.Expr{

					ast.NewIdent(fmt.Sprintf(`"%s"`, driver)),

					&ast.UnaryExpr{
						Op: token.AND,
						X: &ast.CompositeLit{
							Type: &ast.SelectorExpr{
								X:   ast.NewIdent(meta.PkgName),
								Sel: ast.NewIdent(meta.StructName),
							},
						},
					},
				},
			},
		}

		stmts = append(stmts, callExpr)
	}

	return stmts
}
