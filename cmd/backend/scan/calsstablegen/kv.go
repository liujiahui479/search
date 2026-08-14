package calsstablegen

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func GenerateKVFuncStatement(meta *Meta) ast.Stmt {

	callExpr := &ast.ExprStmt{
		X: &ast.CallExpr{

			Fun: &ast.SelectorExpr{
				X:   ast.NewIdent("receiver"),
				Sel: ast.NewIdent("AddKVMeta"),
			},

			Args: []ast.Expr{

				ast.NewIdent(fmt.Sprintf(`"%s"`, meta.ClassName)),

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

	return callExpr
}

func ScanFileWithKV(filename string, src any) (Meta, error) {

	fset := token.NewFileSet()

	logicMeta := Meta{}

	node, err := parser.ParseFile(fset, filename, src, parser.AllErrors)
	if err != nil {
		return logicMeta, nil
	}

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
			if x.Recv != nil && x.Name.Name == "InitKV" {
				reciever := x.Recv.List[0].Type.(*ast.StarExpr).X.(*ast.Ident).Name

				logicMeta.StructName = reciever

			}
		}
		return true
	})

	return logicMeta, nil
}
