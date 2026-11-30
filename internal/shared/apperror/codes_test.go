package apperror_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type definition struct {
	code    int
	message string
	pos     string
}

// allowedStatuses 是 apperror 文档里允许出现的状态段。新状态必须先改文档再改这里。
var allowedStatuses = map[int]bool{
	400: true,
	401: true,
	403: true,
	404: true,
	409: true,
	413: true,
	422: true,
	429: true,
	500: true,
}

// TestErrorCodesAreUniqueAndValid 扫描 internal 下所有 apperror.New 调用，
// 自动校验号段、唯一性和状态前缀，不再维护人工错误码清单。
func TestErrorCodesAreUniqueAndValid(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("resolve root: %v", err)
	}

	var defs []definition
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}

		fset := token.NewFileSet()
		file, parseErr := parser.ParseFile(fset, path, nil, 0)
		if parseErr != nil {
			return parseErr
		}

		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			if !isApperrorNew(file, call) {
				return true
			}

			pos := fset.Position(call.Pos())
			rel, relErr := filepath.Rel(root, pos.Filename)
			if relErr == nil {
				pos.Filename = rel
			}

			if len(call.Args) < 2 {
				t.Errorf("%s: apperror.New expects (code, message)", pos)
				return true
			}

			codeLit, ok := call.Args[0].(*ast.BasicLit)
			if !ok || codeLit.Kind != token.INT {
				t.Errorf("%s: error code must be an integer literal", pos)
				return true
			}
			code, convErr := strconv.Atoi(codeLit.Value)
			if convErr != nil {
				t.Errorf("%s: invalid error code literal %q", pos, codeLit.Value)
				return true
			}

			message := ""
			if msgLit, ok := call.Args[1].(*ast.BasicLit); ok && msgLit.Kind == token.STRING {
				if unquoted, unquoteErr := strconv.Unquote(msgLit.Value); unquoteErr == nil {
					message = unquoted
				}
			}

			defs = append(defs, definition{code: code, message: message, pos: pos.String()})
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("scan error definitions: %v", err)
	}

	if len(defs) == 0 {
		t.Fatal("no apperror.New definitions found")
	}

	sort.Slice(defs, func(i, j int) bool { return defs[i].code < defs[j].code })

	seen := make(map[int]definition, len(defs))
	for _, def := range defs {
		if def.code < 10000 || def.code > 99999 {
			t.Errorf("%s: error code %d is not a five-digit code", def.pos, def.code)
			continue
		}
		if !allowedStatuses[def.code/100] {
			t.Errorf("%s: error code %d has disallowed status prefix %d", def.pos, def.code, def.code/100)
		}
		if def.message == "" {
			t.Errorf("%s: error code %d has an empty message", def.pos, def.code)
		}
		if prev, ok := seen[def.code]; ok {
			t.Errorf("duplicate error code %d at %s and %s", def.code, prev.pos, def.pos)
			continue
		}
		seen[def.code] = def
	}

	t.Logf("error code table (%d codes):", len(defs))
	for _, def := range defs {
		t.Logf("  %d  %s  (%s)", def.code, def.message, def.pos)
	}
}

func isApperrorNew(file *ast.File, call *ast.CallExpr) bool {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		ident, ok := fun.X.(*ast.Ident)
		return ok && ident.Name == "apperror" && fun.Sel.Name == "New"
	case *ast.Ident:
		// apperror 包内部的 New(...) 调用。
		return file.Name.Name == "apperror" && fun.Name == "New"
	default:
		return false
	}
}
