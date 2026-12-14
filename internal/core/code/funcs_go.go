package code

import (
	"go/ast"
	"go/parser"
	"go/token"
)

func goFuncs(path string, src []byte) ([]Func, error) {
	fs, _, err := GoFuncs(path, src)
	return fs, err
}

// GoFuncs measures the functions of one Go file with the parser of the standard library. generated is true for
// a file marked as generated, which has no functions here. A closure counts to the function around it.
func GoFuncs(path string, src []byte) (funcs []Func, generated bool, err error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, false, err
	}
	if ast.IsGenerated(f) {
		return nil, true, nil
	}
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok {
			funcs = append(funcs, Func{Path: path, Name: goFuncName(fd), Start: fset.Position(fd.Pos()).Line,
				End: fset.Position(fd.End()).Line, Complexity: goComplexity(fd)})
		}
	}
	return funcs, false, nil
}

func goFuncName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return fd.Name.Name
	}
	t := fd.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.Ident:
			return x.Name + "." + fd.Name.Name
		default:
			return "?." + fd.Name.Name
		}
	}
}

// goComplexity counts like gocyclo: 1 plus branches, non-default cases and short-circuit operators.
func goComplexity(fd *ast.FuncDecl) int {
	c := 1
	ast.Inspect(fd, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			c++
		case *ast.CaseClause:
			if x.List != nil {
				c++
			}
		case *ast.CommClause:
			if x.Comm != nil {
				c++
			}
		case *ast.BinaryExpr:
			if x.Op == token.LAND || x.Op == token.LOR {
				c++
			}
		}
		return true
	})
	return c
}
