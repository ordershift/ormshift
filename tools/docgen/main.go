// Command docgen regenerates the generated sections of the repository documentation.
//
// The sections live between markers in Markdown files:
//
//	<!-- docgen:NAME:start -->
//	...generated content...
//	<!-- docgen:NAME:end -->
//
// Usage (from the repository root):
//
//	go run ./tools/docgen                            # runs the tests to measure coverage
//	go run ./tools/docgen -coverprofile coverage.out # reuses an existing profile
//
// Besides generating the documentation, the command checks the dependency rules
// between layers and exits with a non-zero code when one is violated.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// patterns are the packages that get documented. Packages under tools/ are skipped by loadPackages.
var patterns = []string{"./..."}

func main() {
	root := flag.String("root", ".", "repository root")
	coverProfile := flag.String("coverprofile", "", "existing coverage profile; when empty, go test runs to create one")
	flag.Parse()

	if err := run(*root, *coverProfile); err != nil {
		fmt.Fprintln(os.Stderr, "docgen:", err)
		os.Exit(1)
	}
}

func run(root, coverProfile string) error {
	modulePath, err := goModulePath(root)
	if err != nil {
		return err
	}
	pkgs, err := loadPackages(root, modulePath, patterns)
	if err != nil {
		return err
	}

	if coverProfile == "" {
		tmp, err := os.CreateTemp("", "docgen-*.out")
		if err != nil {
			return err
		}
		_ = tmp.Close()
		defer func() { _ = os.Remove(tmp.Name()) }()
		if err := runTestsWithCoverage(root, tmp.Name(), patterns); err != nil {
			return err
		}
		coverProfile = tmp.Name()
	}
	profile, err := os.Open(coverProfile)
	if err != nil {
		return err
	}
	cov, err := parseCoverProfile(profile, modulePath)
	_ = profile.Close()
	if err != nil {
		return err
	}
	for i := range pkgs {
		if c, ok := cov[pkgs[i].Path]; ok {
			pkgs[i].Coverage = &c
		}
	}

	sections := map[string]string{
		"summary":  renderSummary(pkgs),
		"packages": renderPackageTable(pkgs),
		"graph":    renderGraph(pkgs),
	}

	files, err := markdownFiles(root)
	if err != nil {
		return err
	}
	for _, f := range files {
		changed, err := updateFile(f, sections)
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		if changed {
			rel, _ := filepath.Rel(root, f)
			fmt.Println("updated:", filepath.ToSlash(rel))
		}
	}

	if violations := checkLayers(pkgs); len(violations) > 0 {
		for _, v := range violations {
			fmt.Fprintln(os.Stderr, "layer violation:", v)
		}
		return errors.New("dependency rules between layers were violated")
	}
	return nil
}

// markdownFiles returns AGENTS.md and every .md file under docs/.
func markdownFiles(root string) ([]string, error) {
	var files []string
	agents := filepath.Join(root, "AGENTS.md")
	if _, err := os.Stat(agents); err == nil {
		files = append(files, agents)
	}
	docs := filepath.Join(root, "docs")
	err := filepath.WalkDir(docs, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return filepath.SkipDir
			}
			return err
		}
		if !d.IsDir() && filepath.Ext(p) == ".md" {
			files = append(files, p)
		}
		return nil
	})
	return files, err
}

func updateFile(path string, sections map[string]string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	out, err := replaceSections(string(data), sections)
	if err != nil {
		return false, err
	}
	if out == string(data) {
		return false, nil
	}
	return true, os.WriteFile(path, []byte(out), 0o644)
}
