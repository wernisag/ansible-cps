package main

import (
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
)

// lint-errors — кастомные правила docs/06 §1, не покрытые golangci-lint:
// (1) ветка err != nil, возвращающая значение без передачи ошибки;
// (2) recover() вне границ (граница помечается комментарием cps:boundary recover).
// Игнорирование error-результатов (`_ = err`) ловит errcheck (check-blank).

type lintDiag struct {
	File string
	Line int
	Msg  string
}

func lintErrors(args []string) error {
	fl := flag.NewFlagSet("lint-errors", flag.ContinueOnError)
	root := fl.String("root", ".", "repository root")
	if err := fl.Parse(args); err != nil {
		return err
	}
	var diags []lintDiag
	err := filepath.WalkDir(*root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".qwen", "bin", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		fileDiags, err := checkFile(path)
		if err != nil {
			return err
		}
		diags = append(diags, fileDiags...)
		return nil
	})
	if err != nil {
		return err
	}
	if len(diags) > 0 {
		var parts []string
		for _, d := range diags {
			parts = append(parts, fmt.Sprintf("%s:%d: %s", d.File, d.Line, d.Msg))
		}
		return fmt.Errorf("lint-errors failed:\n  %s", strings.Join(parts, "\n  "))
	}
	fmt.Println("lint-errors: ok")
	return nil
}

func checkFile(path string) ([]lintDiag, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var diags []lintDiag
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		boundary := fn.Doc != nil && strings.Contains(fn.Doc.Text(), "cps:boundary recover")
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.CallExpr:
				if id, ok := node.Fun.(*ast.Ident); ok && id.Name == "recover" && !boundary {
					diags = append(diags, lintDiag{path, fset.Position(node.Pos()).Line, "recover() outside a marked boundary (// cps:boundary recover)"})
				}
			case *ast.IfStmt:
				if errName, ok := errNotNilCond(node.Cond); ok {
					// Ошибка считается обработанной, если используется где-либо
					// в ветке (передача, классификация, errors.Is и т.п.);
					// запрещён возврат без какого-либо использования err.
					if branchUsesError(node.Body, errName) {
						return true
					}
					for _, stmt := range node.Body.List {
						ret, ok := stmt.(*ast.ReturnStmt)
						if !ok {
							continue
						}
						diags = append(diags, lintDiag{path, fset.Position(ret.Pos()).Line, fmt.Sprintf("err != nil branch returns without propagating %s", errName)})
					}
				}
			}
			return true
		})
	}
	return diags, nil
}

func errNotNilCond(cond ast.Expr) (string, bool) {
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok || bin.Op != token.NEQ {
		return "", false
	}
	isNil := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		return ok && id.Name == "nil"
	}
	if id, ok := bin.X.(*ast.Ident); ok && isNil(bin.Y) && strings.HasSuffix(id.Name, "err") {
		return id.Name, true
	}
	if id, ok := bin.Y.(*ast.Ident); ok && isNil(bin.X) && strings.HasSuffix(id.Name, "err") {
		return id.Name, true
	}
	return "", false
}

func branchUsesError(body *ast.BlockStmt, errName string) bool {
	used := false
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == errName {
			used = true
		}
		return !used
	})
	return used
}
