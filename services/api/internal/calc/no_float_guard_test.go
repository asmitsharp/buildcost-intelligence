package calc_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNoFloatingPointInFinancialAndEngineeringCore scans all production Go files under
// internal/calc, internal/billing, and internal/qa to strictly enforce zero float32/float64 usage.
func TestNoFloatingPointInFinancialAndEngineeringCore(t *testing.T) {
	roots := []string{
		".",
		"../billing",
		"../qa",
		"../staging",
		"../market",
	}

	fset := token.NewFileSet()
	for _, root := range roots {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			file, parseErr := parser.ParseFile(fset, path, nil, parser.ParseComments)
			if parseErr != nil {
				return parseErr
			}
			ast.Inspect(file, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.Ident:
					if node.Name == "float32" || node.Name == "float64" {
						pos := fset.Position(node.Pos())
						t.Errorf("prohibited floating-point type %s at %s:%d", node.Name, pos.Filename, pos.Line)
					}
				case *ast.BasicLit:
					if node.Kind == token.FLOAT {
						pos := fset.Position(node.Pos())
						t.Errorf("prohibited float literal %s at %s:%d (use decimalx.D)", node.Value, pos.Filename, pos.Line)
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatalf("failed scanning %s: %v", root, err)
		}
	}
}
