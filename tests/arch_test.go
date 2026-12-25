package tests_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// impurities lists what keeps a rates source file from being pure Go. Any
// third-party or app package is rejected, so nothing impure gets in indirectly.
func impurities(t *testing.T, path string, src any) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, src, 0)
	if err != nil {
		t.Fatal(err)
	}

	var found []string
	for _, spec := range file.Imports {
		name, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			t.Fatal(err)
		}
		root, _, _ := strings.Cut(name, "/")
		if root == "app" || root == "net" || root == "database" || strings.Contains(root, ".") {
			found = append(found, name)
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && (ident.Name == "float32" || ident.Name == "float64") {
			found = append(found, ident.Name)
		}
		return true
	})
	return found
}

func TestRatesStaysPure(t *testing.T) {
	files, err := filepath.Glob("../internal/rates/*.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("internal/rates has no Go files")
	}
	for _, path := range files {
		if found := impurities(t, path, nil); len(found) > 0 {
			t.Errorf("%s uses %v; internal/rates must stay pure Go with integer money", path, found)
		}
	}
}

func TestImpuritiesAreDetected(t *testing.T) {
	src := `package rates
import ("fmt"; "net/http"; "database/sql"; "go.laravel.com/db"; "app/models")
var fee float64`
	want := []string{"net/http", "database/sql", "go.laravel.com/db", "app/models", "float64"}
	if got := impurities(t, "bad.go", src); !slices.Equal(got, want) {
		t.Errorf("impurities = %v, want %v", got, want)
	}
}
