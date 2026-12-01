package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// rootPackage is how the module root package (ormshift) is named in the documentation.
const rootPackage = "."

// Package holds what the documentation needs to know about a Go package of the module.
type Package struct {
	Path      string   // path relative to the module, e.g. dialects/sqlite ("." for the root package)
	Imports   []string // imports inside the module, relative to the module and sorted
	SrcLines  int      // lines of the .go files, without tests
	TestLines int      // lines of the _test.go files
	HasTests  bool
	Coverage  *Coverage
}

type goListPackage struct {
	ImportPath   string
	Dir          string
	GoFiles      []string
	TestGoFiles  []string
	XTestGoFiles []string
	Imports      []string
}

func goModulePath(root string) (string, error) {
	out, err := goCommand(root, "list", "-m", "-f", "{{.Path}}")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func loadPackages(root, modulePath string, patterns []string) ([]Package, error) {
	args := append([]string{"list", "-json"}, patterns...)
	out, err := goCommand(root, args...)
	if err != nil {
		return nil, err
	}
	raw, err := decodeGoList(bytes.NewReader(out))
	if err != nil {
		return nil, err
	}
	pkgs := make([]Package, 0, len(raw))
	for _, r := range raw {
		p := Package{Path: relativePath(modulePath, r.ImportPath)}
		if isTool(p.Path) {
			continue
		}
		for _, imp := range r.Imports {
			if imp == modulePath || strings.HasPrefix(imp, modulePath+"/") {
				p.Imports = append(p.Imports, relativePath(modulePath, imp))
			}
		}
		sort.Strings(p.Imports)
		if p.SrcLines, err = countLines(r.Dir, r.GoFiles); err != nil {
			return nil, err
		}
		tests := append(append([]string{}, r.TestGoFiles...), r.XTestGoFiles...)
		if p.TestLines, err = countLines(r.Dir, tests); err != nil {
			return nil, err
		}
		p.HasTests = len(tests) > 0
		pkgs = append(pkgs, p)
	}
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].Path < pkgs[j].Path })
	return pkgs, nil
}

func isTool(path string) bool {
	return path == "tools" || strings.HasPrefix(path, "tools/")
}

func decodeGoList(r io.Reader) ([]goListPackage, error) {
	dec := json.NewDecoder(r)
	var pkgs []goListPackage
	for {
		var p goListPackage
		if err := dec.Decode(&p); err != nil {
			if errors.Is(err, io.EOF) {
				return pkgs, nil
			}
			return nil, fmt.Errorf("reading go list: %w", err)
		}
		pkgs = append(pkgs, p)
	}
}

func relativePath(modulePath, importPath string) string {
	rel := strings.TrimPrefix(strings.TrimPrefix(importPath, modulePath), "/")
	if rel == "" {
		return rootPackage
	}
	return rel
}

// countLines counts line breaks like wc -l, plus a last line without a break.
func countLines(dir string, files []string) (int, error) {
	total := 0
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			return 0, err
		}
		total += lineCount(data)
	}
	return total, nil
}

func lineCount(data []byte) int {
	n := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	return n
}

func runTestsWithCoverage(root, profile string, patterns []string) error {
	args := append([]string{"test", "-coverprofile=" + profile}, patterns...)
	_, err := goCommand(root, args...)
	return err
}

func goCommand(root string, args ...string) ([]byte, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go %s: %w\n%s%s", strings.Join(args, " "), err, out, stderr.String())
	}
	return out, nil
}

// layer returns the layer of a package. A package may only import packages of strictly
// lower layers, so packages of the same layer (e.g. two dialects, or internal and
// migrations) never import each other. See docs/architecture.md.
func layer(path string) (int, string) {
	switch {
	case path == "errs":
		return 0, "errors"
	case path == "schema":
		return 1, "schema model"
	case path == rootPackage:
		return 2, "core API"
	case path == "internal", path == "migrations":
		return 3, "generic builder and migrations"
	case strings.HasPrefix(path, "dialects/"):
		return 4, "dialects"
	case path == "internal/testutils":
		return 5, "test utilities"
	default:
		return -1, "unknown"
	}
}

// checkLayers checks that every package only imports packages of lower layers.
func checkLayers(pkgs []Package) []string {
	var violations []string
	for _, p := range pkgs {
		from, fromName := layer(p.Path)
		if from < 0 {
			violations = append(violations, fmt.Sprintf("%s has no layer (add it to layer() in tools/docgen and to docs/architecture.md)", p.Path))
			continue
		}
		for _, imp := range p.Imports {
			to, toName := layer(imp)
			if to < 0 || to >= from {
				violations = append(violations, fmt.Sprintf("%s (%s) imports %s (%s): a package may only import lower layers", p.Path, fromName, imp, toName))
			}
		}
	}
	return violations
}
