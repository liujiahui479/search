package calsstablegen

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
)

func ScanFileWithLogic(filename string, src any) (Meta, error) {
	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	logicMeta := Meta{}
	if err != nil {
		return logicMeta, err
	}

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
	return logicMeta, nil
}

func GenerateLogicFuncStatement(meta *Meta) ast.Stmt {

	callExpr := &ast.ExprStmt{
		X: &ast.CallExpr{

			Fun: &ast.SelectorExpr{
				X:   ast.NewIdent("receiver"),
				Sel: ast.NewIdent("AddLogicMeta"),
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
