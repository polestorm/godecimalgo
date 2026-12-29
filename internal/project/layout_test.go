package project

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// REQ: API-002
func TestLayout(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if !e.IsDir() && !strings.HasPrefix(e.Name(), ".") && !slices.Contains([]string{"LICENSE", "NOTICE", "README.md", "go.mod"}, e.Name()) {
			t.Errorf("file %s does not belong in the repository root", e.Name())
		}
	}
	mod := readFile(t, "go.mod")
	if !strings.Contains(mod, "\ngo 1.26\n") || strings.Contains(mod, "require") || strings.Contains(mod, "replace") {
		t.Errorf("go.mod: want go 1.26 and no dependencies:\n%s", mod)
	}
}

// sources returns the files of the package, without the tests.
func sources(t *testing.T) []string {
	files, _ := filepath.Glob("decimal/*.go")
	files = slices.DeleteFunc(files, func(f string) bool { return strings.HasSuffix(f, "_test.go") })
	if len(files) == 0 {
		t.Fatal("no library files found")
	}
	return files
}

// REQ: API-003
func TestImports(t *testing.T) {
	for _, p := range sources(t) {
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			first, _, _ := strings.Cut(path, "/")
			if strings.Contains(first, ".") || slices.Contains([]string{"C", "os", "net", "syscall", "unsafe", "plugin"}, first) {
				t.Errorf("%s imports %s", p, path)
			}
		}
	}
}

// REQ: API-004
func TestCodesDocumented(t *testing.T) {
	doc := readFile(t, "docs/errors.md")
	n := 0
	for _, p := range sources(t) {
		for _, m := range regexp.MustCompile(`errors\.New\("(decimal\.[a-z-]+):`).FindAllStringSubmatch(readFile(t, p), -1) {
			n++
			if !strings.Contains(doc, "`"+m[1]+"`") {
				t.Errorf("%s is not described in docs/errors.md", m[1])
			}
		}
	}
	if n == 0 {
		t.Error("no codes found")
	}
}
