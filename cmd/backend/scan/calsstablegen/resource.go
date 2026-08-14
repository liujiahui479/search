package calsstablegen

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
)

func ScanFileWithResource(filename string, src any) (Meta, error) {

	fset := token.NewFileSet()

	logicMeta := Meta{}

	node, err := parser.ParseFile(fset, filename, src, parser.AllErrors)
	if err != nil {
		return logicMeta, err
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
			if x.Recv != nil && x.Name.Name == "GenerateResource" {

				var reciever string
				switch tye := x.Recv.List[0].Type.(type) {
				case *ast.StarExpr:
					reciever = tye.X.(*ast.Ident).Name
				case *ast.Ident:
					reciever = tye.Name
				}

				if slices.Contains(structNames, reciever) {
					logicMeta.StructName = reciever
				}
			}
		}
		return true
	})

	return logicMeta, nil
}

func GenerateResourceFuncStatement(meta *Meta) ast.Stmt {

	callExpr := &ast.ExprStmt{
		X: &ast.CallExpr{

			Fun: &ast.SelectorExpr{
				X:   ast.NewIdent("receiver"),
				Sel: ast.NewIdent("AddResourceMeta"),
			},

			Args: []ast.Expr{

				ast.NewIdent(fmt.Sprintf(`"%s"`, meta.ClassName)),

				&ast.CompositeLit{
					Type: &ast.SelectorExpr{
						X:   ast.NewIdent(`&` + meta.PkgName),
						Sel: ast.NewIdent(meta.StructName),
					},
				},
			},
		},
	}
	return callExpr
}
