// Package eval runs pinned business acceptance cases in disposable databases.
package eval

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dintal.io/harvest/foundry/snapshot"
	"github.com/andrew-sillycat/cognitive/core/ontology/loader"
	"github.com/andrew-sillycat/cognitive/core/ontology/operational"
	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

// The first line checks the remaining bytes against the reviewed
// suite digest. A package is a sibling ontology YAML, never a SQL script.
type Suite struct {
	Digest        string `yaml:"suite_digest"`
	Package       string `yaml:"package"`
	PackageDigest string `yaml:"package_digest"`
	AsOf          string `yaml:"as_of"`
	Actor         struct{ Tenant, Org, User, Role, Reviewer string }
	Fixture       Fixture
	Cases         []Case `yaml:"eval_cases"`
	model         *schema.OntologyModel
	at            time.Time
}
type Fixture struct {
	Rules    []struct{ ID, Version, Host, Field, Expression string }
	Entities []struct {
		ID, Type, Name, Start string
		Amount                int64
	}
	Relations []struct {
		ID, Type, From, To, Start string
		Share                     int64
		Amount                    int64
	}
	Cases  map[string]string
	Canvas []string
}
type Case struct {
	schema.EvaluationCase `yaml:",inline"`
	Group                 string
	Fanout                int
	Steps                 []Step
}

// Targets refer to fixture identities. The runner never accepts executable code, SQL,
// arbitrary tool names, storage URIs or endpoint credentials from a suite.
type Step struct {
	Op            string
	Target        string
	Case          string
	Action        string
	AsOf          string `yaml:"as_of"`
	End           string
	Expect        int
	Fault         string
	Protect       []string
	Cycles        *int
	Members       []string
	From, To      string
	Contributors  []string
	Amount        *int64
	Field         string
	Before, After any
	Holder        string
	Rule          string
	Version       string
	Verdict       string
	BPS           *int64
	Paths         *int
	Question      string
	SnapshotID    string `yaml:"snapshot_id"`
	Scope         string
}

var (
	ErrEmpty      = errors.New("EMPTY_SUITE")
	ErrDigest     = errors.New("DIGEST_MISMATCH")
	ErrIncomplete = errors.New("INCOMPLETE_RESULT")
	ErrSnapshot   = errors.New("INVALID_SNAPSHOT")
	ErrInvalid    = errors.New("INVALID_SUITE")
	ErrMissing    = errors.New("MISSING_EXECUTION")
)

func digest(b []byte) string { return fmt.Sprintf("sha256:%x", sha256.Sum256(b)) }
func Load(path string) (*Suite, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var s Suite
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err = dec.Decode(&s); errors.Is(err, io.EOF) {
		return nil, ErrEmpty
	} else if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	if dec.Decode(new(any)) != io.EOF {
		return nil, ErrInvalid
	}
	if len(s.Cases) == 0 {
		return nil, ErrEmpty
	}
	head, body, ok := bytes.Cut(raw, []byte("\n"))
	if !ok || string(head) != "suite_digest: "+s.Digest || digest(body) != s.Digest {
		return nil, fmt.Errorf("%w: suite", ErrDigest)
	}
	if !filepath.IsLocal(s.Package) || filepath.Base(s.Package) != s.Package {
		return nil, ErrInvalid
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	defer root.Close()
	model, err := root.ReadFile(s.Package)
	if err != nil {
		return nil, err
	}
	if digest(model) != s.PackageDigest {
		return nil, fmt.Errorf("%w: package", ErrDigest)
	}
	s.model, err = loader.Parse(model)
	if err != nil {
		return nil, fmt.Errorf("load package: %w", err)
	}
	for _, r := range s.model.Relations {
		if r.Mapping != nil && r.Mapping.Mode == "backing_object" {
			if err = snapshot.ValidateBackingObject(s.model, r); err != nil {
				return nil, err
			}
		}
	}
	s.at, err = operational.ParseEnd(s.AsOf)
	if err != nil {
		return nil, err
	}
	a := s.Actor
	if a.Tenant == "" || a.Org == "" || a.User == "" || a.Role != "case_owner" || a.Reviewer == "" || a.User == a.Reviewer || len(s.Fixture.Entities) == 0 {
		return nil, fmt.Errorf("%w: identity or fixture", ErrInvalid)
	}
	ids := map[string]bool{}
	groups := map[string][]string{"commit": {"cycles", "terminate", "reject", "fold", "pending"}, "preview": {"cycles", "fold", "fork", "self_check", "restore", "paths", "penetrate", "rule"}, "model": {"model_cycles"}}
	for _, c := range s.Cases {
		// Only typed, executable steps can serve as expectations here.
		if len(c.Given)+len(c.Expect)+len(c.EvidenceRefs) > 0 {
			return nil, fmt.Errorf("%w: case %q has unexecutable assertions", ErrInvalid, c.ID)
		}
		if c.ID == "" || ids[c.ID] || len(c.Steps) == 0 {
			return nil, fmt.Errorf("%w: missing, duplicate or empty case %q", ErrInvalid, c.ID)
		}
		ids[c.ID] = true
		for _, step := range c.Steps {
			if !slices.Contains(groups[c.Group], step.Op) {
				return nil, fmt.Errorf("%w: %s/%s", ErrInvalid, c.Group, step.Op)
			}
			if step.Scope != "" && !(c.Group == "preview" && step.Op == "cycles" && step.Scope == "tenant") {
				return nil, ErrInvalid
			}
			if step.Op == "restore" && step.SnapshotID == "" || step.SnapshotID != "" && c.Group != "preview" {
				return nil, ErrInvalid
			}
			if (step.Op == "reject") != (step.Fault != "") {
				return nil, ErrInvalid
			}
			if step.AsOf != "" {
				if _, err := operational.ParseEnd(step.AsOf); err != nil {
					return nil, err
				}
			}
		}
	}
	return &s, nil
}

func suitePaths(root string) ([]string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return []string{root}, nil
	}
	var paths []string
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || strings.HasSuffix(name, ".ontology.yaml") {
			continue
		}
		if strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
			paths = append(paths, filepath.Join(root, name))
		}
	}
	if len(paths) == 0 {
		return nil, ErrEmpty
	}
	return paths, nil
}
