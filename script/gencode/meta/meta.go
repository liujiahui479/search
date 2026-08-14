package meta

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"strings"
)

type Meta struct {
	MetaType   uint
	StructName string
	FuncName   string
	PkgName    string
	PkgPath    string
	MetaName   string
}

type Scan func(filename string) Meta

const (
	UnknownMeta uint = iota
	LogicMeta
	ResourceMeta
	KVMeta
	ServiceMeta
)

func GenerateASTFile(logicMetas, pkgMetas []*Meta, stmts []ast.Stmt, appName string) (*ast.File, *token.FileSet) {

	fset := token.NewFileSet()

	doc := &ast.CommentGroup{List: []*ast.Comment{
		{Text: fmt.Sprintf(`//go:build %s`, appName)},
		{Text: "//"},
	}}

	file := &ast.File{
		Doc:  doc,
		Name: ast.NewIdent("auto_class_table"),
	}

	importSpecs := make([]ast.Spec, 0, len(logicMetas))
	imports := make([]*ast.ImportSpec, 0, len(logicMetas))

	for _, meta := range pkgMetas {
		importSpec := &ast.ImportSpec{
			Name: ast.NewIdent(meta.PkgName),
			Path: &ast.BasicLit{
				Kind:  token.STRING,
				Value: fmt.Sprintf(`"%s"`, meta.PkgPath),
			},
		}
		imports = append(imports, importSpec)
		importSpecs = append(importSpecs, importSpec)
	}

	slices.SortFunc(imports, func(a, b *ast.ImportSpec) int {
		return strings.Compare(a.Path.Value, b.Path.Value)
	})

	slices.SortFunc(importSpecs, func(a, b ast.Spec) int {
		return strings.Compare(a.(*ast.ImportSpec).Path.Value, b.(*ast.ImportSpec).Path.Value)
	})

	importDecls := &ast.GenDecl{
		Tok:   token.IMPORT,
		Specs: importSpecs,
	}

	file.Imports = imports

	file.Decls = append([]ast.Decl{importDecls}, file.Decls...)

	funcDecl := &ast.FuncDecl{

		Name: ast.NewIdent("Register"),

		Type: &ast.FuncType{
			Params: &ast.FieldList{
				List: []*ast.Field{
					{
						Type: ast.NewIdent("ClassTable"),
						Names: []*ast.Ident{
							ast.NewIdent("receiver"),
						},
					},
				},
			},
			Results: &ast.FieldList{
				List: []*ast.Field{
					{
						Type: ast.NewIdent("error"),
					},
				},
			},
		},

		Body: &ast.BlockStmt{
			List: []ast.Stmt{},
		},
	}

	returnStmt := &ast.ReturnStmt{
		Results: []ast.Expr{ast.NewIdent("nil")},
	}

	funcDecl.Body.List = append(funcDecl.Body.List, stmts...)

	funcDecl.Body.List = append(funcDecl.Body.List, returnStmt)

	file.Decls = append(file.Decls, funcDecl)

	return file, fset
}
