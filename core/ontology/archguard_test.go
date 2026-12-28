package integration_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// A separate module cannot import ontology/internal or rely on the server's
// go.work. The local replacement is only in the disposable consumer module.
func TestStandaloneOntologyConsumer(t *testing.T) {
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOPROXY=off")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go %v: %v\n%s", args, err, out)
		}
	}
	run("mod", "init", "example.org/consumer")
	run("mod", "edit", "-require="+ontologyModulePrefix+"@v0.0.0", "-replace="+ontologyModulePrefix+"="+root)
	run("run", "-mod=mod", filepath.Join(root, "testdata", "consumer", "main.go"))
}

const ontologyModulePrefix = "github.com/andrew-sillycat/cognitive/core/ontology"

// approvedExternalPrefixes lists the exact third-party module prefixes allowed
// in the mechanical transitive import closure of the standalone ontology kernel.
// Any newly introduced SDK (desktop shell, cloud storage, HTTP router, or host
// harvest package) causes TestOntologyImportClosureWhitelist to fail closed.
var approvedExternalPrefixes = []string{
	"github.com/dustin/go-humanize",
	"github.com/google/uuid",
	"github.com/jackc/pgpassfile",
	"github.com/jackc/pgservicefile",
	"github.com/jackc/pgx/v5",
	"github.com/jackc/puddle/v2",
	"github.com/mattn/go-isatty",
	"github.com/ncruces/go-strftime",
	"github.com/remyoudompheng/bigfft",
	"golang.org/x/crypto",
	"golang.org/x/sync",
	"golang.org/x/sys",
	"golang.org/x/text",
	"gopkg.in/yaml.v3",
	"modernc.org/libc",
	"modernc.org/mathutil",
	"modernc.org/memory",
	"modernc.org/sqlite",
}

func matchesApprovedPrefix(importPath string, prefixes []string) bool {
	for _, p := range prefixes {
		if importPath == p || strings.HasPrefix(importPath, p+"/") {
			return true
		}
	}
	return false
}

func evaluateOntologyClosureViolations(nonStdImports []string) []string {
	var violations []string
	for _, imp := range nonStdImports {
		imp = strings.TrimSpace(imp)
		if imp == "" {
			continue
		}
		if imp == ontologyModulePrefix || strings.HasPrefix(imp, ontologyModulePrefix+"/") {
			continue
		}
		if strings.HasPrefix(imp, "dintal.io/") {
			violations = append(violations, "reverse application import forbidden in ontology kernel: "+imp)
			continue
		}
		if !matchesApprovedPrefix(imp, approvedExternalPrefixes) {
			violations = append(violations, "unapproved external dependency in ontology closure: "+imp)
		}
	}
	sort.Strings(violations)
	return violations
}

func evaluateDomainLeafViolations(leafPkg string, nonStdImports []string) []string {
	forbiddenStorageTokens := []string{
		ontologyModulePrefix + "/store/",
		ontologyModulePrefix + "/oag",
		"github.com/jackc/pgx",
		"modernc.org/sqlite",
	}
	var violations []string
	for _, imp := range nonStdImports {
		imp = strings.TrimSpace(imp)
		if imp == "" {
			continue
		}
		for _, bad := range forbiddenStorageTokens {
			if imp == bad || strings.HasPrefix(imp, bad) {
				violations = append(violations, leafPkg+" must stay storage-agnostic, found import: "+imp)
				break
			}
		}
	}
	sort.Strings(violations)
	return violations
}

func listNonStandardDeps(t *testing.T, patterns ...string) []string {
	t.Helper()
	args := append([]string{"list", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", "-deps"}, patterns...)
	cmd := exec.Command("go", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list %v failed: %v\n%s", patterns, err, string(out))
	}
	var lines []string
	seen := make(map[string]bool)
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !seen[line] {
			seen[line] = true
			lines = append(lines, line)
		}
	}
	sort.Strings(lines)
	return lines
}

func TestOntologyImportClosureWhitelist(t *testing.T) {
	deps := listNonStandardDeps(t, "./...")
	if len(deps) == 0 {
		t.Fatal("expected non-empty ontology package list")
	}
	if violations := evaluateOntologyClosureViolations(deps); len(violations) > 0 {
		t.Fatalf("ontology kernel closure guard failed:\n- %s", strings.Join(violations, "\n- "))
	}
}

func TestOntologyCoreDomainLeavesStayStorageFree(t *testing.T) {
	leaves := []string{"./schema", "./fact", "./derivation", "./overlay", "./action", "./eval"}
	for _, leaf := range leaves {
		deps := listNonStandardDeps(t, leaf)
		if violations := evaluateDomainLeafViolations(leaf, deps); len(violations) > 0 {
			t.Fatalf("domain leaf purity guard failed for %s:\n- %s", leaf, strings.Join(violations, "\n- "))
		}
	}
}

func TestPublicOntologyImports(t *testing.T) {
	deps := listNonStandardDeps(t, "./loader", "./modelcheck", "./runtime", "./query", "./oag", "./action", "./fact", "./logobject")
	for _, imp := range deps {
		if matchesApprovedPrefix(imp, []string{
			ontologyModulePrefix + "/operational",
			ontologyModulePrefix + "/store/supabase",
			ontologyModulePrefix + "/store/sqlite",
			ontologyModulePrefix + "/store/testsupabase",
		}) {
			t.Fatalf("public packages must not pull host adapters: %s", imp)
		}
	}
}

func TestEvaluateOntologyClosureRejectsLeakedPackages(t *testing.T) {
	violations := evaluateOntologyClosureViolations([]string{
		ontologyModulePrefix + "/schema",
		"github.com/jackc/pgx/v5/pgconn",
		"dintal.io/harvest/aip/harness",
		"mvdan.cc/sh/v3/syntax",
		"github.com/aws/aws-sdk-go-v2/service/s3",
	})
	if len(violations) != 3 {
		t.Fatalf("expected 3 closure violations, got %d: %v", len(violations), violations)
	}

	leafViolations := evaluateDomainLeafViolations("./schema", []string{
		ontologyModulePrefix + "/schema",
		ontologyModulePrefix + "/store/sqlite",
		"github.com/jackc/pgx/v5",
	})
	if len(leafViolations) != 2 {
		t.Fatalf("expected 2 leaf storage violations, got %d: %v", len(leafViolations), leafViolations)
	}
}
