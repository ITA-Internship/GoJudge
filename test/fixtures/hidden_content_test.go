package fixtures_test

import (
	"bytes"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"strings"
	"sync"
	"testing"
	"unicode"
)

// hiddenContent is what hidden_test.go must keep out of the public files.
type hiddenContent struct {
	funcs []string
	cases []hiddenCase
}

// hiddenCase is one row of a test case table.
type hiddenCase struct {
	source string   // the row as written, without white space
	values []string // the row's values in normal form
}

// parseHidden finds the test functions and the test case rows in hidden_test.go.
// A row is an element of a slice, array or map literal, such as
// cases := []struct{...}{ {...}, {...} }.
func parseHidden(src string) (hiddenContent, error) {
	fset := token.NewFileSet()
	file, norm, err := parseGo(fset, src)
	if err != nil {
		return hiddenContent{}, err
	}
	var h hiddenContent
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			h.funcs = append(h.funcs, fn.Name.Name)
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		table, ok := n.(*ast.CompositeLit)
		if !ok || !isTable(table.Type) {
			return true
		}
		for _, elt := range table.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
			}
			row, ok := elt.(*ast.CompositeLit)
			if !ok || isTable(row.Type) {
				continue
			}
			c := hiddenCase{source: compact(src[fset.Position(row.Pos()).Offset:fset.Position(row.End()).Offset])}
			for _, v := range row.Elts {
				c.values = append(c.values, norm.normal(v))
			}
			h.cases = append(h.cases, c)
		}
		return true
	})
	return h, nil
}

// leaksInGo reports hidden function names and hidden rows found in a public
// Go file. A row counts as found when every one of its values appears in the
// file, however it is written: keyed or positional fields, other formatting,
// another number base, a raw string, a named constant or call arguments.
func (h hiddenContent) leaksInGo(src string) ([]string, error) {
	file, norm, err := parseGo(token.NewFileSet(), src)
	if err != nil {
		return nil, err
	}
	present := map[string]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			present[n.Name.Name] = true
		case ast.Expr:
			present[norm.normal(n)] = true
		}
		return true
	})
	var leaks []string
	for _, name := range h.funcs {
		if present[name] {
			leaks = append(leaks, "func "+name)
		}
	}
	for _, c := range h.cases {
		if allPresent(c.values, present) {
			leaks = append(leaks, c.source)
		}
	}
	return leaks, nil
}

// leaksInText reports hidden function names and rows copied into plain text.
func (h hiddenContent) leaksInText(text string) []string {
	var leaks []string
	for _, name := range h.funcs {
		if strings.Contains(text, name) {
			leaks = append(leaks, "func "+name)
		}
	}
	text = compact(text)
	for _, c := range h.cases {
		if strings.Contains(text, c.source) {
			leaks = append(leaks, c.source)
		}
	}
	return leaks
}

func allPresent(values []string, present map[string]bool) bool {
	if len(values) == 0 {
		return false
	}
	for _, v := range values {
		if !present[v] {
			return false
		}
	}
	return true
}

func isTable(typ ast.Expr) bool {
	switch typ.(type) {
	case *ast.ArrayType, *ast.MapType:
		return true
	}
	return false
}

// normalizer turns an expression into a form that does not depend on how it
// is written.
type normalizer struct {
	fset *token.FileSet
	info *types.Info
}

var (
	importMu  sync.Mutex
	importStd = importer.Default()
)

// parseGo parses a Go file and evaluates its constant expressions. Type errors,
// such as the solution's symbol being undefined, are ignored.
func parseGo(fset *token.FileSet, src string) (*ast.File, normalizer, error) {
	file, err := parser.ParseFile(fset, "file.go", src, 0)
	if err != nil {
		return nil, normalizer{}, err
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	importMu.Lock()
	defer importMu.Unlock()
	conf := types.Config{Importer: importStd, Error: func(error) {}}
	_, _ = conf.Check(file.Name.Name, fset, []*ast.File{file}, info)
	return file, normalizer{fset: fset, info: info}, nil
}

func (n normalizer) normal(e ast.Expr) string {
	if tv, ok := n.info.Types[e]; ok && tv.Value != nil {
		return constantString(tv.Value)
	}
	switch e := e.(type) {
	case *ast.ParenExpr:
		return n.normal(e.X)
	case *ast.KeyValueExpr:
		return n.normal(e.Value)
	case *ast.BasicLit:
		return constantString(constant.MakeFromLiteral(e.Value, e.Kind, 0))
	case *ast.CompositeLit:
		// The type is left out: {1, 2} and []int{1, 2} are the same values.
		parts := make([]string, len(e.Elts))
		for i, elt := range e.Elts {
			parts[i] = n.normal(elt)
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	var b bytes.Buffer
	_ = printer.Fprint(&b, n.fset, e)
	return compact(b.String())
}

func constantString(v constant.Value) string {
	if v.Kind() == constant.Float {
		if i := constant.ToInt(v); i.Kind() == constant.Int {
			return i.ExactString()
		}
	}
	return v.ExactString()
}

func compact(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}

func TestHiddenContentDetection(t *testing.T) {
	hidden, err := parseHidden(`package p

import "net/http"

func TestHidden(t *testing.T) {
	cases := []struct {
		nums   []int
		target int
		want   int
		method string
		status int
	}{
		{[]int{1, 3, 5, 7, 9}, 9, 4, http.MethodGet, http.StatusOK},
		{[]int{-10, -5, 0}, -5, 1, "POST", 405},
	}
	_ = cases
}
`)
	if err != nil {
		t.Fatal(err)
	}
	if len(hidden.cases) != 2 {
		t.Fatalf("found %d hidden cases, want 2", len(hidden.cases))
	}
	leaking := map[string]string{
		"same row": `package p
import "net/http"
var c = struct{ a []int; b, c int; m string; s int }{[]int{1, 3, 5, 7, 9}, 9, 4, http.MethodGet, http.StatusOK}`,
		"keyed fields on several lines": `package p
var c = []tc{
	{
		want:   1,
		target: -0x5,
		nums:   []int{-10, -5, 0},
		status: 405,
		method: ` + "`POST`" + `,
	},
}`,
		"call arguments": `package p
import "net/http"
func TestSample(t *testing.T) {
	if BinarySearch([]int{1, 3, 5, 7, 9}, 9) != 4 {
		t.Error(http.MethodGet, 200)
	}
}`,
		"hidden function name": `package p
func TestHidden(t *testing.T) {}`,
	}
	for name, src := range leaking {
		leaks, err := hidden.leaksInGo(src)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(leaks) == 0 {
			t.Errorf("%s: leak not found", name)
		}
	}
	clean := `package p
func TestSample(t *testing.T) {
	if BinarySearch([]int{1, 3, 5, 7, 9}, 3) != 1 {
		t.Error("GET", 200)
	}
}`
	if leaks, err := hidden.leaksInGo(clean); err != nil || len(leaks) > 0 {
		t.Errorf("clean file: leaks = %v, err = %v", leaks, err)
	}
	if leaks := hidden.leaksInText("Example: {[]int{1, 3, 5, 7, 9},\n 9, 4, http.MethodGet, http.StatusOK}"); len(leaks) == 0 {
		t.Error("text: leak not found")
	}
}
