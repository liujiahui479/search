package calsstablegen

import (
	"fmt"
	"go/ast"
	"go/token"
)

func GenerateServiceFuncStatement(meta *Meta) ast.Stmt {

	callExpr := &ast.ExprStmt{
		X: &ast.CallExpr{

			Fun: &ast.SelectorExpr{
				X:   ast.NewIdent("receiver"),
				Sel: ast.NewIdent("AddServiceMeta"),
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
