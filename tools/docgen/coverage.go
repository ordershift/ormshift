package main

import (
	"bufio"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"
)

// Coverage is the statement coverage of a package.
type Coverage struct {
	Statements int
	Covered    int
}

// Percent returns the coverage as a percentage. Without statements, coverage is 100%.
func (c Coverage) Percent() float64 {
	if c.Statements == 0 {
		return 100
	}
	return float64(c.Covered) * 100 / float64(c.Statements)
}

// parseCoverProfile reads a go test coverage profile and aggregates coverage per package,
// keyed by the path relative to the module. Repeated blocks count once.
func parseCoverProfile(r io.Reader, modulePath string) (map[string]Coverage, error) {
	type block struct {
		stmts   int
		covered bool
	}
	blocks := map[string]block{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}
		// format: path/file.go:l.c,l.c numStmts count
		fields := strings.Fields(line)
		if len(fields) != 3 {
			return nil, fmt.Errorf("coverage profile, line %d: unexpected format", lineNo)
		}
		stmts, err1 := strconv.Atoi(fields[1])
		count, err2 := strconv.Atoi(fields[2])
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("coverage profile, line %d: invalid numbers", lineNo)
		}
		b := blocks[fields[0]]
		b.stmts = stmts
		b.covered = b.covered || count > 0
		blocks[fields[0]] = b
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	result := map[string]Coverage{}
	for key, b := range blocks {
		colon := strings.LastIndex(key, ":")
		if colon < 0 {
			return nil, fmt.Errorf("coverage profile: block without position: %s", key)
		}
		pkg := relativePath(modulePath, path.Dir(key[:colon]))
		c := result[pkg]
		c.Statements += b.stmts
		if b.covered {
			c.Covered += b.stmts
		}
		result[pkg] = c
	}
	return result, nil
}
