package calsstablegen

import (
	"fmt"
	table2 "git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/tool"
	"go/ast"
	"go/token"
	"path"
	"slices"
	"sort"
	"strings"
	"unicode"
)

type LogicMetaScanner func(filename string, src any) (Meta, error)

type Meta struct {
	MetaType   uint
	StructName string
	PkgName    string
	PkgPath    string
	ClassName  string
}

type Scan func(filename string) Meta

const (
	UnknownMeta uint = iota
	LogicMeta
	ResourceMeta
	KVMeta
	ServiceMeta
)

func newMeta(className string, metaTye uint) Meta {
	pkgPath, structName := tool.SplitByLastDot(className)
	meta := Meta{
		ClassName:  className,
		MetaType:   metaTye,
		StructName: structName,
		PkgPath:    fmt.Sprintf("%s/%s", "git.in.zhihu.com", pkgPath),
	}
	return meta

}

func GenerateMetasByLogics(logics table2.Logics, resources table2.Resources, service *table2.Service) []*Meta {

	metaResult := make([]*Meta, 0)
	for _, l := range logics {
		meta := newMeta(l.ClassName, LogicMeta)
		metaResult = append(metaResult, &meta)
	}

	for _, res := range resources {
		meta := newMeta(res.ClassName, ResourceMeta)
		if res.Type == "kv" {
			meta = newMeta(res.ClassName, KVMeta)
		}
		metaResult = append(metaResult, &meta)
	}
	if service.Class != "" {
		meta := newMeta(service.Class, ServiceMeta)
		metaResult = append(metaResult, &meta)
	}

	visited := make(map[Meta]struct{})
	metaUniqueResult := make([]*Meta, 0)
	for _, meta := range metaResult {
		if _, ok := visited[*meta]; !ok {
			metaUniqueResult = append(metaUniqueResult, meta)
			visited[*meta] = struct{}{}
		}
	}
	return metaUniqueResult
}

func GenerateClassTableFileByLogics(logics table2.Logics, resources table2.Resources, service *table2.Service, appName string) (*ast.File, *token.FileSet, error) {
	allMetas := GenerateMetasByLogics(logics, resources, service)

	sort.Slice(allMetas, func(i, j int) bool {
		return fmt.Sprintf("%s.%s", allMetas[i].PkgPath, allMetas[i].StructName) < fmt.Sprintf("%s.%s", allMetas[j].PkgPath, allMetas[j].StructName)
	})

	allMetas, allPkgs := getPkgMeta(allMetas)
	allStmts := make([]ast.Stmt, 0)
	for _, m := range allMetas {
		switch m.MetaType {
		case KVMeta:
			allStmts = append(allStmts, GenerateKVFuncStatement(m))
		case LogicMeta:
			allStmts = append(allStmts, GenerateLogicFuncStatement(m))
		case ResourceMeta:
			allStmts = append(allStmts, GenerateResourceFuncStatement(m))
		case ServiceMeta:
			allStmts = append(allStmts, GenerateServiceFuncStatement(m))
		}
	}
	appNameWithSnake := tool.ToSnakeCase(appName)

	file, fset := generateASTFile(allMetas, allPkgs, allStmts, appNameWithSnake)

	return file, fset, nil
}

func generateASTFile(logicMetas, pkgMetas []*Meta, stmts []ast.Stmt, appName string) (*ast.File, *token.FileSet) {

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

func CheckMeta(meta Meta) bool {
	if meta.StructName == "" || meta.PkgPath == "" {
		return false
	}
	if !unicode.IsUpper(rune(meta.StructName[0])) {
		return false
	}

	return true
}

func getPkgMeta(metas []*Meta) ([]*Meta, []*Meta) {

	pkgMetas := make([]*Meta, 0, len(metas))
	sort.Slice(metas, func(i, j int) bool {
		return metas[i].PkgPath < metas[j].PkgPath
	})

	if len(metas) == 0 {
		return metas, pkgMetas
	}
	pkgMetas = []*Meta{metas[0]}
	for i := 1; i < len(metas); i++ {
		if metas[i].PkgPath != metas[i-1].PkgPath {
			pkgMetas = append(pkgMetas, metas[i])
		}
	}

	for _, m := range metas {
		m.PkgName = path.Base(m.PkgPath) + "_" + tool.HashValue(m.PkgPath)
	}
	for _, m := range pkgMetas {
		m.PkgName = path.Base(m.PkgPath) + "_" + tool.HashValue(m.PkgPath)
	}

	return metas, pkgMetas
}
