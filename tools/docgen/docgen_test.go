package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestReplaceSections(t *testing.T) {
	sections := map[string]string{"a": "new A\n", "b": "new B"}

	tests := []struct {
		name    string
		input   string
		want    string
		wantErr string
	}{
		{
			name:  "replaces the content between markers",
			input: "before\n<!-- docgen:a:start -->\nold\n<!-- docgen:a:end -->\nafter\n",
			want:  "before\n<!-- docgen:a:start -->\n\nnew A\n\n<!-- docgen:a:end -->\nafter\n",
		},
		{
			name:  "several sections in the same file",
			input: "<!-- docgen:a:start --><!-- docgen:a:end -->\n<!-- docgen:b:start -->x<!-- docgen:b:end -->",
			want:  "<!-- docgen:a:start -->\n\nnew A\n\n<!-- docgen:a:end -->\n<!-- docgen:b:start -->\n\nnew B\n\n<!-- docgen:b:end -->",
		},
		{
			name:  "keeps CRLF",
			input: "x\r\n<!-- docgen:b:start -->\r\nold\r\n<!-- docgen:b:end -->\r\n",
			want:  "x\r\n<!-- docgen:b:start -->\r\n\r\nnew B\r\n\r\n<!-- docgen:b:end -->\r\n",
		},
		{
			name:  "file without markers is unchanged",
			input: "nothing here",
			want:  "nothing here",
		},
		{
			name:    "unknown section",
			input:   "<!-- docgen:zzz:start --><!-- docgen:zzz:end -->",
			wantErr: "unknown section",
		},
		{
			name:    "marker without end",
			input:   "<!-- docgen:a:start -->",
			wantErr: "without end",
		},
		{
			name:    "end without start",
			input:   "<!-- docgen:a:end -->",
			wantErr: "end marker without start",
		},
		{
			name:    "end of another section",
			input:   "<!-- docgen:a:start --><!-- docgen:b:end -->",
			wantErr: "expected docgen:a:end",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := replaceSections(tt.input, sections)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want one containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("result:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestReplaceSectionsIsIdempotent(t *testing.T) {
	sections := map[string]string{"a": "content"}
	once, err := replaceSections("<!-- docgen:a:start -->\n<!-- docgen:a:end -->", sections)
	if err != nil {
		t.Fatal(err)
	}
	twice, err := replaceSections(once, sections)
	if err != nil {
		t.Fatal(err)
	}
	if once != twice {
		t.Errorf("second run changed the file:\n%q\n%q", once, twice)
	}
}

func TestParseCoverProfile(t *testing.T) {
	profile := `mode: set
example.com/m/dialects/a/x.go:1.1,2.2 3 1
example.com/m/dialects/a/x.go:3.1,4.2 2 0
example.com/m/dialects/a/y.go:1.1,2.2 5 0
example.com/m/dialects/a/y.go:1.1,2.2 5 1
example.com/m/root.go:1.1,2.2 1 0
`
	got, err := parseCoverProfile(strings.NewReader(profile), "example.com/m")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Coverage{
		"dialects/a": {Statements: 10, Covered: 8},
		".":          {Statements: 1, Covered: 0},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestParseCoverProfileErrors(t *testing.T) {
	for _, input := range []string{"a.go:1.1,2.2 1", "a.go:1.1,2.2 x 1", "noposition 1 1"} {
		if _, err := parseCoverProfile(strings.NewReader(input), "m"); err == nil {
			t.Errorf("expected an error for %q", input)
		}
	}
}

func TestCoveragePercent(t *testing.T) {
	if got := (Coverage{}).Percent(); got != 100 {
		t.Errorf("without statements = %v, want 100", got)
	}
	if got := (Coverage{Statements: 4, Covered: 1}).Percent(); got != 25 {
		t.Errorf("got %v, want 25", got)
	}
}

func TestTransitiveReduction(t *testing.T) {
	edges := map[string][]string{
		"dialect": {"core", "errs", "schema"},
		"core":    {"schema", "errs"},
		"schema":  {"errs"},
	}
	got := transitiveReduction(edges)
	want := map[string][]string{
		"dialect": {"core"},
		"core":    {"schema"},
		"schema":  {"errs"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFormatting(t *testing.T) {
	ints := map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -1500: "-1,500"}
	for in, want := range ints {
		if got := formatInt(in); got != want {
			t.Errorf("formatInt(%d) = %q, want %q", in, got, want)
		}
	}
	if got := formatPercent(93.456); got != "93.5%" {
		t.Errorf("formatPercent = %q", got)
	}
}

func TestLineCount(t *testing.T) {
	cases := map[string]int{"": 0, "a": 1, "a\n": 1, "a\nb": 2, "a\r\nb\r\n": 2}
	for in, want := range cases {
		if got := lineCount([]byte(in)); got != want {
			t.Errorf("lineCount(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestRelativePath(t *testing.T) {
	if got := relativePath("example.com/m", "example.com/m"); got != "." {
		t.Errorf("root = %q, want \".\"", got)
	}
	if got := relativePath("example.com/m", "example.com/m/schema"); got != "schema" {
		t.Errorf("schema = %q", got)
	}
}

func TestIsTool(t *testing.T) {
	if !isTool("tools/docgen") || isTool("schema") || isTool("toolsx") {
		t.Error("isTool does not match only tools/")
	}
}

func TestCheckLayers(t *testing.T) {
	tests := []struct {
		name string
		pkg  Package
		want string
	}{
		{"core imports schema and errs", Package{Path: ".", Imports: []string{"errs", "schema"}}, ""},
		{"dialect imports core, internal and schema", Package{Path: "dialects/sqlite", Imports: []string{".", "internal", "schema"}}, ""},
		{"testutils imports a dialect and migrations", Package{Path: "internal/testutils", Imports: []string{"dialects/sqlite", "migrations"}}, ""},
		{"schema imports core", Package{Path: "schema", Imports: []string{"."}}, "schema (schema model) imports . (core API)"},
		{"dialect imports another dialect", Package{Path: "dialects/sqlite", Imports: []string{"dialects/postgresql"}}, "dialects/sqlite (dialects) imports dialects/postgresql"},
		{"migrations imports a dialect", Package{Path: "migrations", Imports: []string{"dialects/sqlite"}}, "migrations"},
		{"migrations imports internal", Package{Path: "migrations", Imports: []string{"internal"}}, "migrations"},
		{"core imports testutils", Package{Path: ".", Imports: []string{"internal/testutils"}}, "imports internal/testutils"},
		{"unknown package", Package{Path: "foo"}, "foo has no layer"},
		{"import of unknown package", Package{Path: "dialects/x", Imports: []string{"foo"}}, "imports foo (unknown)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkLayers([]Package{tt.pkg})
			if tt.want == "" {
				if len(got) != 0 {
					t.Errorf("unexpected violations: %v", got)
				}
				return
			}
			if len(got) != 1 || !strings.Contains(got[0], tt.want) {
				t.Errorf("violations = %v, want one containing %q", got, tt.want)
			}
		})
	}
}

func TestRenderers(t *testing.T) {
	cov := Coverage{Statements: 10, Covered: 9}
	untested := Coverage{Statements: 90, Covered: 0}
	pkgs := []Package{
		{Path: ".", Imports: []string{"errs"}, SrcLines: 1200, TestLines: 30, HasTests: true, Coverage: &cov},
		{Path: "errs", SrcLines: 10, TestLines: 5, HasTests: true},
		{Path: "internal/testutils", SrcLines: 7, Coverage: &untested},
	}

	summary := renderSummary(pkgs)
	for _, want := range []string{"| Go packages | 3 |", "| Lines of code (without tests) | 1,217 |", "| Statement coverage of tested packages | 90.0% |", "`internal/testutils`"} {
		if !strings.Contains(summary, want) {
			t.Errorf("summary without %q:\n%s", want, summary)
		}
	}

	table := renderPackageTable(pkgs)
	for _, want := range []string{
		"| `ormshift` | 1,200 | 30 | 90.0% | errs | — |",
		"| `errs` | 10 | 5 | — | — | ormshift |",
		"| `internal/testutils` | 7 | 0 | no tests | — | — |",
	} {
		if !strings.Contains(table, want) {
			t.Errorf("table without %q:\n%s", want, table)
		}
	}

	graph := renderGraph(pkgs)
	for _, want := range []string{"```mermaid", "subgraph g0[\"test utilities\"]", "subgraph g2[\"errors\"]", "p0[\"ormshift<br/>1,200 lines\"]", "p0 --> p1"} {
		if !strings.Contains(graph, want) {
			t.Errorf("graph without %q:\n%s", want, graph)
		}
	}
}

func TestShortNamesWithDuplicates(t *testing.T) {
	names := shortNames([]Package{{Path: "a/builder"}, {Path: "b/builder"}, {Path: "dialects/sqlite"}, {Path: "."}})
	if names["a/builder"] != "a/builder" || names["dialects/sqlite"] != "sqlite" || names["."] != "ormshift" {
		t.Errorf("names = %v", names)
	}
}
