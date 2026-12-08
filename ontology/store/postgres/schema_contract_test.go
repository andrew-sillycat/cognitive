package postgres

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"testing"
)

// This file makes the schema contract executable. It parses 02-architecture §3
// and schema.sql independently and fails the build when they drift, so nobody
// has to eyeball two SQL listings side by side.

type tableShape struct {
	columns     map[string]string // column -> normalized definition (type, CHECK, REFERENCES, GENERATED ...)
	constraints []string          // table-level PRIMARY KEY / UNIQUE / CHECK
	partition   string            // trailing PARTITION BY clause, normalized
}

type indexShape struct {
	table   string
	method  string
	columns []string
}

// Tables and indexes that exist in schema.sql on purpose but not in the spec.
var allowedExtra = map[string]string{
	"spatial_trajectories_default": "DEFAULT partition: the spec declares PARTITION BY RANGE without any partition, which is unwritable as-is",
}

var (
	tableRE     = regexp.MustCompile(`(?is)CREATE TABLE\s+(?:IF NOT EXISTS\s+)?([a-z_][a-z0-9_]*)\s*\(`)
	indexRE     = regexp.MustCompile(`(?is)CREATE INDEX\s+(?:IF NOT EXISTS\s+)?([a-z_][a-z0-9_]*)\s+ON\s+([a-z_][a-z0-9_]*)(?:\s+USING\s+([a-z]+))?\s*\(([^)]*)\)`)
	columnRE    = regexp.MustCompile(`^([a-z_][a-z0-9_]*)\s+(.+)$`)
	partitionRE = regexp.MustCompile(`(?is)^\s*PARTITION BY\s+(.+)$`)
	constraint  = regexp.MustCompile(`(?i)^(CONSTRAINT\b|PRIMARY KEY\b|UNIQUE\b|CHECK\b|FOREIGN KEY\b|EXCLUDE\b)`)
	sqlFenceRE  = regexp.MustCompile("(?s)```sql\\s*\\n(.*?)```")
)

func normalizeSQL(s string) string {
	s = strings.ReplaceAll(s, "IF NOT EXISTS ", "")
	s = strings.Join(strings.Fields(s), " ")
	return strings.ToLower(strings.TrimSpace(s))
}

// parseDDL walks CREATE TABLE / CREATE INDEX statements in text.
func parseDDL(text string) (map[string]*tableShape, map[string]indexShape) {
	tables := map[string]*tableShape{}
	indexes := map[string]indexShape{}

	for _, m := range tableRE.FindAllStringSubmatchIndex(text, -1) {
		name := strings.ToLower(text[m[2]:m[3]])
		shape := &tableShape{columns: map[string]string{}}
		rest := text[m[1]:]
		end := findClosingParen(rest)
		if end < 0 {
			continue
		}
		for _, line := range strings.Split(rest[:end], "\n") {
			body := strings.TrimSpace(strings.SplitN(line, "--", 2)[0])
			body = strings.TrimSuffix(body, ",")
			switch {
			case body == "":
			case constraint.MatchString(body):
				shape.constraints = append(shape.constraints, normalizeSQL(body))
			default:
				if col := columnRE.FindStringSubmatch(body); col != nil {
					shape.columns[strings.ToLower(col[1])] = normalizeSQL(col[2])
				}
			}
		}
		if part := partitionRE.FindStringSubmatch(rest[end:]); part != nil {
			shape.partition = normalizeSQL(part[1])
		}
		tables[name] = shape
	}

	for _, m := range indexRE.FindAllStringSubmatch(text, -1) {
		method := "btree"
		if m[3] != "" {
			method = strings.ToLower(m[3])
		}
		var columns []string
		for _, c := range strings.Split(m[4], ",") {
			columns = append(columns, normalizeSQL(c))
		}
		sort.Strings(columns)
		indexes[strings.ToLower(m[1])] = indexShape{
			table:   strings.ToLower(m[2]),
			method:  method,
			columns: columns,
		}
	}
	return tables, indexes
}

// findClosingParen returns the offset of the closing paren that ends the first
// CREATE TABLE body, ignoring parens inside CHECK expressions.
func findClosingParen(body string) int {
	depth := 0
	for i, r := range body {
		switch r {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return -1
}

func specSQL(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the contract test source file")
	}
	path := filepath.Join(filepath.Dir(file), "..", "..", "..", "docs", "specs", "cognitive-kernel", "02-architecture.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the spec: %v", err)
	}
	doc := string(raw)
	start := strings.Index(doc, "\n## 3.")
	end := strings.Index(doc, "\n## 4.")
	if start < 0 || end < 0 || end <= start {
		t.Fatalf("could not isolate §3 of %s", path)
	}
	var blocks []string
	for _, block := range sqlFenceRE.FindAllStringSubmatch(doc[start:end], -1) {
		blocks = append(blocks, block[1])
	}
	if len(blocks) == 0 {
		t.Fatalf("§3 of %s contains no ```sql blocks", path)
	}
	return strings.Join(blocks, "\n")
}

func TestSchemaMatchesArchitectureSpec(t *testing.T) {
	specTables, specIndexes := parseDDL(specSQL(t))
	implTables, implIndexes := parseDDL(schemaSQL)

	if len(specTables) != 10 {
		t.Fatalf("parsed %d tables from the spec, want 10 — the spec block format changed and this test can no longer see it", len(specTables))
	}

	for name, spec := range specTables {
		impl, ok := implTables[name]
		if !ok {
			t.Errorf("table %s is in the spec but not in schema.sql", name)
			continue
		}
		compareColumns(t, name, spec, impl)
		compareConstraints(t, name, spec, impl)
		if spec.partition != impl.partition {
			t.Errorf("table %s partition clause: spec %q, schema.sql %q", name, spec.partition, impl.partition)
		}
	}

	for name := range implTables {
		if _, ok := specTables[name]; ok {
			continue
		}
		if reason, allowed := allowedExtra[name]; allowed {
			t.Logf("extra table %s allowed: %s", name, reason)
			continue
		}
		t.Errorf("table %s exists in schema.sql but not in the spec", name)
	}

	for name, spec := range specIndexes {
		impl, ok := implIndexes[name]
		if !ok {
			t.Errorf("index %s is in the spec but not in schema.sql", name)
			continue
		}
		if spec.table != impl.table || spec.method != impl.method || strings.Join(spec.columns, ",") != strings.Join(impl.columns, ",") {
			t.Errorf("index %s drift: spec %s ON %s USING %s(%v), schema.sql %s ON %s USING %s(%v)",
				name, name, spec.table, spec.method, spec.columns, name, impl.table, impl.method, impl.columns)
		}
	}
	for name := range implIndexes {
		if _, ok := specIndexes[name]; !ok {
			t.Errorf("index %s exists in schema.sql but not in the spec", name)
		}
	}
}

func compareColumns(t *testing.T, table string, spec, impl *tableShape) {
	t.Helper()
	for column, want := range spec.columns {
		got, ok := impl.columns[column]
		if !ok {
			t.Errorf("%s: column %s is in the spec but missing from schema.sql", table, column)
			continue
		}
		if got != want {
			t.Errorf("%s.%s definition drift:\n  spec:       %s\n  schema.sql: %s", table, column, want, got)
		}
	}
	for column := range impl.columns {
		if _, ok := spec.columns[column]; !ok {
			t.Errorf("%s: column %s exists in schema.sql but not in the spec", table, column)
		}
	}
}

func compareConstraints(t *testing.T, table string, spec, impl *tableShape) {
	t.Helper()
	want := append([]string(nil), spec.constraints...)
	got := append([]string(nil), impl.constraints...)
	sort.Strings(want)
	sort.Strings(got)
	if strings.Join(want, "|") != strings.Join(got, "|") {
		t.Errorf("%s: table-level constraints drift:\n  spec:       %v\n  schema.sql: %v", table, want, got)
	}
}
