package fixtures_test

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"sync"
	"testing"
	"unicode"
)

// hiddenContent is what hidden_test.go must keep out of the public files.
type hiddenContent struct {
	funcs []string     // test function names
	cases []hiddenCase // rows of test case tables
	code  []string     // expressions that build test data, in normal form
}

// hiddenCase is one row of a test case table.
type hiddenCase struct {
	source string   // the row as written, without white space
	values []string // the row's values in normal form
}

// parseHidden finds the test functions, the test case rows and the code that
// builds test data in hidden_test.go.
//
// A row is an element of a slice, array or map literal, such as
// cases := []struct{...}{ {...}, {...} }. Data code is any other expression
// in a function body that holds a constant other than 0, 1, -1, "", true or
// false, such as make([]int, 100000) or i*2 - 100000. Calls on *testing.T
// (t.Errorf and the like) are not data.
func parseHidden(src string) (hiddenContent, error) {
	g, err := parseGo(src)
	if err != nil {
		return hiddenContent{}, err
	}
	var h hiddenContent
	tables := map[*ast.CompositeLit]bool{}
	ast.Inspect(g.file, func(n ast.Node) bool {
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
			tables[table] = true
			h.cases = append(h.cases, g.hiddenCase(row))
		}
		return true
	})
	for _, decl := range g.file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		h.funcs = append(h.funcs, fn.Name.Name)
		if fn.Body != nil {
			h.code = append(h.code, g.dataCode(fn.Body, tables)...)
		}
	}
	return h, nil
}

func (g goFile) hiddenCase(row *ast.CompositeLit) hiddenCase {
	c := hiddenCase{source: compact(g.source(row))}
	hasVariable, hasData := false, false
	for _, v := range row.Elts {
		if kv, ok := v.(*ast.KeyValueExpr); ok {
			v = kv.Value
		}
		// A variable such as largeArr is built in code; that code is
		// checked as data code, so the row keeps only its other values.
		if id, ok := v.(*ast.Ident); ok && g.variable(id) != nil {
			hasVariable = true
			continue
		}
		value := g.normal(v)
		hasData = hasData || !isTrivial(value)
		c.values = append(c.values, value)
	}
	if hasVariable && !hasData {
		// Values such as 1 and -1 alone appear in any file.
		c.values = nil
	}
	return c
}

// isTrivial reports a value too common to identify a test case.
func isTrivial(value string) bool {
	switch value {
	case "0", "1", "-1", `""`, "true", "false", "nil":
		return true
	}
	return false
}

// dataCode returns the largest expressions under body that hold a data
// constant, leaving out test case tables and calls on *testing.T.
func (g goFile) dataCode(body ast.Node, tables map[*ast.CompositeLit]bool) []string {
	var code []string
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CompositeLit:
			if tables[n] {
				return false
			}
		case *ast.CallExpr:
			if g.isTestingCall(n) {
				return false
			}
		case *ast.StructType:
			return false
		}
		e, ok := n.(ast.Expr)
		if !ok {
			return true
		}
		if g.isConst(e) {
			return false
		}
		if g.hasDataConst(e) {
			code = append(code, g.normal(e))
			return false
		}
		return true
	})
	return code
}

// leaksInGo reports hidden content found in a public Go file. A row counts
// as found when every one of its values appears in the file, and data code
// when the same expression appears, however it is written: keyed or
// positional fields, other formatting, another number base, a raw string, a
// named constant, other variable names, or call arguments.
func (h hiddenContent) leaksInGo(src string) ([]string, error) {
	g, err := parseGo(src)
	if err != nil {
		return nil, err
	}
	present := map[string]bool{}
	ast.Inspect(g.file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncDecl:
			present[n.Name.Name] = true
		case ast.Expr:
			present[g.normal(n)] = true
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
	for _, code := range h.code {
		if present[code] {
			leaks = append(leaks, code)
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

// goFile is a parsed Go file with its constants evaluated.
type goFile struct {
	src  string
	fset *token.FileSet
	file *ast.File
	pkg  *types.Package
	info *types.Info
}

var (
	importMu  sync.Mutex
	importStd = importer.Default()
)

// parseGo parses a Go file and type-checks it. Type errors, such as the
// solution's symbol being undefined, are ignored.
func parseGo(src string) (goFile, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "file.go", src, 0)
	if err != nil {
		return goFile{}, err
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	importMu.Lock()
	defer importMu.Unlock()
	conf := types.Config{Importer: importStd, Error: func(error) {}}
	pkg, _ := conf.Check(file.Name.Name, fset, []*ast.File{file}, info)
	return goFile{src: src, fset: fset, file: file, pkg: pkg, info: info}, nil
}

// normal writes an expression without white space, with every constant
// replaced by its value and every variable of the file renamed v1, v2, ...
// in order of appearance, so that how it is written does not matter.
func (g goFile) normal(e ast.Expr) string {
	var b strings.Builder
	names := map[types.Object]string{}
	pos := g.offset(e.Pos())
	ast.Inspect(e, func(n ast.Node) bool {
		x, ok := n.(ast.Expr)
		if !ok {
			return true
		}
		var text string
		if tv, ok := g.info.Types[x]; ok && tv.Value != nil {
			text = constantString(tv.Value)
		} else if lit, ok := x.(*ast.BasicLit); ok {
			text = constantString(constant.MakeFromLiteral(lit.Value, lit.Kind, 0))
		} else if id, ok := x.(*ast.Ident); ok && g.variable(id) != nil {
			obj := g.variable(id)
			if names[obj] == "" {
				names[obj] = fmt.Sprintf("v%d", len(names)+1)
			}
			text = names[obj]
		} else {
			return true
		}
		b.WriteString(g.src[pos:g.offset(x.Pos())])
		b.WriteString(text)
		pos = g.offset(x.End())
		return false
	})
	b.WriteString(g.src[pos:g.offset(e.End())])
	return compact(b.String())
}

// variable returns the variable declared in this file that id names, or nil
// for anything else: a field, a constant, a function, a type or an import.
func (g goFile) variable(id *ast.Ident) types.Object {
	obj := g.info.Defs[id]
	if obj == nil {
		obj = g.info.Uses[id]
	}
	v, ok := obj.(*types.Var)
	if !ok || v.IsField() || g.pkg == nil || v.Pkg() != g.pkg {
		return nil
	}
	return v
}

func (g goFile) isConst(e ast.Expr) bool {
	tv, ok := g.info.Types[e]
	return ok && tv.Value != nil
}

// hasDataConst reports whether e holds a constant other than 0, 1, -1, "",
// true or false.
func (g goFile) hasDataConst(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		x, ok := n.(ast.Expr)
		if found || !ok {
			return !found
		}
		if tv, ok := g.info.Types[x]; ok && tv.Value != nil {
			found = !isTrivial(constantString(tv.Value))
			return false
		}
		return true
	})
	return found
}

// isTestingCall reports a method call on *testing.T, such as t.Errorf.
func (g goFile) isTestingCall(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	tv, ok := g.info.Types[sel.X]
	return ok && tv.Type != nil && strings.HasPrefix(tv.Type.String(), "*testing.")
}

func (g goFile) source(n ast.Node) string {
	return g.src[g.offset(n.Pos()):g.offset(n.End())]
}

func (g goFile) offset(p token.Pos) int {
	return g.fset.Position(p).Offset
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

import (
	"net/http"
	"testing"
)

func TestHidden(t *testing.T) {
	largeArr := make([]int, 100000)
	for i := range largeArr {
		largeArr[i] = i*2 - 100000
	}
	cases := []struct {
		nums   []int
		target int
		want   int
		method string
		status int
	}{
		{[]int{1, 3, 5, 7, 9}, 9, 4, http.MethodGet, http.StatusOK},
		{[]int{-10, -5, 0}, -5, 1, "POST", 405},
		{largeArr, 99998, 99999, "GET", 200},
	}
	for i, c := range cases {
		if got := BinarySearch(c.nums, c.target); got != c.want {
			t.Errorf("case %d: got %d, want %d", i, got, c.want)
		}
	}
}
`)
	if err != nil {
		t.Fatal(err)
	}
	if len(hidden.cases) != 3 {
		t.Fatalf("found %d hidden cases, want 3", len(hidden.cases))
	}
	if len(hidden.code) != 2 {
		t.Fatalf("found data code %q, want make and the element formula", hidden.code)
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
		"data built under other names": `package p
var nums = make([]int, 1e5)
func fill() {
	for j := range nums {
		nums[j] = j*2 - 100_000
	}
}`,
		"row with a variable under another name": `package p
func TestSample(t *testing.T) {
	if BinarySearch(input, 99998) != 99999 {
		t.Error("GET", 200)
	}
}`,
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
import "testing"
func TestSample(t *testing.T) {
	nums := make([]int, 10)
	for i := range nums {
		nums[i] = i * 3
	}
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
