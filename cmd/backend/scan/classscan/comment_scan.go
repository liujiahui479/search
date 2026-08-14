package classscan

import (
	"context"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/style"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"go/ast"
	"go/parser"
	"go/token"

	"git.in.zhihu.com/go/base/telemetry/log"
)

type CommentResponse struct {
	FileName  string
	LogicName string
	Comment   string
}

func CheckLogicCommentByFiles(fileContents, fileNames []string) []*CommentResponse {
	var comments []*CommentResponse
	for i, fileContent := range fileContents {
		res := checkLogicCommentByFile(fileContent, fileNames[i])
		if res != nil {
			comments = append(comments, res)
		}
	}
	return comments
}

func checkLogicCommentByFile(fileContent string, fileName string) *CommentResponse {

	fset := token.NewFileSet()
	node, err := parser.ParseFile(fset, "", fileContent, parser.ParseComments)
	if err != nil {
		log.Errorf(context.Background(), "parse file failed, err: %v", err)
		return nil
	}

	res := &table.Class{}

	var receiver string
	ast.Inspect(node, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			if _, _, ok := detectLogicInterface(x); ok {
				receiver = x.Recv.List[0].Type.(*ast.StarExpr).X.(*ast.Ident).Name
				res.Type = string(style.BaseLogic)
				return false
			}

		}
		return true
	})

	if receiver == "" {
		return nil
	}

	var logicType style.Logic
	ast.Inspect(node, func(n ast.Node) bool {
		switch ts := n.(type) {
		case *ast.TypeSpec:
			if ts.Name.Name == receiver {
				res.Params = parseParams(res.ClassName, ts)
				return false
			}
		}
		return true
	})

	for _, s := range node.Decls {
		if f, ok := s.(*ast.GenDecl); ok {
			for _, spec := range f.Specs {
				if t, ok := spec.(*ast.TypeSpec); ok {
					if t.Name.Name == receiver {
						res.Description, logicType = parseDescription(f)
						res.Type = string(logicType)
					}
				}
			}
		}
	}
	return checkComment(res, fileName, receiver)

}

func checkComment(logic *table.Class, fileName, logicName string) *CommentResponse {
	var res *CommentResponse = &CommentResponse{
		FileName:  fileName,
		LogicName: logicName,
	}
	var comments []string
	if logic.Description == "" {
		comment := fmt.Sprintf("- 请为算子:%v 添加功能描述注释", logicName)
		comments = append(comments, comment)
	}
	if logic.Params != nil {
		for _, p := range logic.Params.RequiredParams {
			if p.Description == "" {
				comment := fmt.Sprintf("- 请为算子参数:%v 添加含义描述注释", p.Name)
				comments = append(comments, comment)
			}
		}
		for _, p := range logic.Params.Options {
			if p.Description == "" {
				comment := fmt.Sprintf("- 请为算子参数:%v 添加含义描述注释", p.Name)
				comments = append(comments, comment)
			}
		}
	}

	if logicType := style.GetLogicType(logic.Type); logicType == style.BaseLogic {
		if logic.Type == "" || logic.Type == string(style.BaseLogic) {
			comment := fmt.Sprintf("- 请为算子:%v 声明算子类型@TYPE", logicName)
			comments = append(comments, comment)
		} else {
			comment := fmt.Sprintf("- 算子:%v 声明的算子类型非法，@TYPE为（recall,filter,merge,user,feature,fill,rank）", logicName)
			comments = append(comments, comment)
		}
	}

	if len(comments) == 0 {
		return nil
	}
	for _, c := range comments {
		res.Comment += c + "\n"
	}
	return res
}
