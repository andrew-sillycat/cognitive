package sceneview

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
	"gopkg.in/yaml.v3"
)

type SolutionViewDiagnostic struct {
	APIVersion       string   `json:"api_version"`
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	SolutionRef      string   `json:"solution_ref"`
	Version          string   `json:"version"`
	DefinitionStatus string   `json:"definition_status"`
	Status           string   `json:"status"`
	PrimaryObject    string   `json:"primary_object"`
	PerspectiveCount int      `json:"perspective_count"`
	DrillPaths       []string `json:"drill_paths"`
	Controls         []string `json:"controls"`
	Diagnostics      []string `json:"diagnostics"`
}

func solutionViews(model *schema.OntologyModel) []SolutionViewDiagnostic {
	out := []SolutionViewDiagnostic{}
	for _, root := range []string{".", "..", "../..", "../../.."} {
		files, _ := filepath.Glob(filepath.Join(root, "solutions/solutions/*/views/*.yaml"))
		if len(files) == 0 {
			continue
		}
		for _, path := range files {
			var doc struct {
				APIVersion string `yaml:"api_version"`
				Kind       string
				Metadata   struct {
					ID, Name, Version, Status string
					SolutionRef               string `yaml:"solution_ref"`
				}
				Spec struct {
					Primary      string `yaml:"primary_object"`
					Perspectives []struct {
						ID, Name, Description, Via string
						Objects                    []string
					}
					DrillPaths []string `yaml:"drill_paths"`
					Controls   []string
				}
			}
			raw, err := os.ReadFile(path)
			if err != nil || yaml.Unmarshal(raw, &doc) != nil || doc.Kind != "ViewDefinition" {
				continue
			}
			meta, spec := doc.Metadata, doc.Spec
			result := SolutionViewDiagnostic{APIVersion: doc.APIVersion, ID: meta.ID, Name: meta.Name, Version: meta.Version, SolutionRef: meta.SolutionRef, DefinitionStatus: meta.Status, Status: "compiled", PrimaryObject: spec.Primary, PerspectiveCount: len(spec.Perspectives), Controls: append([]string{}, spec.Controls...), DrillPaths: append([]string{}, spec.DrillPaths...), Diagnostics: []string{}}
			var manifest struct {
				Spec struct{ Domains []struct{ Ref string } }
			}
			domains := []string{}
			if data, err := os.ReadFile(filepath.Join(filepath.Dir(path), "../solution.yaml")); err == nil && yaml.Unmarshal(data, &manifest) == nil {
				for _, domain := range manifest.Spec.Domains {
					domains = append(domains, strings.TrimPrefix(domain.Ref, "domain://"))
				}
			}
			if len(domains) > 0 && !slices.Contains(domains, model.Domain) {
				result.Status = "domain_mismatch"
				result.Diagnostics = append(result.Diagnostics, fmt.Sprintf("当前域 %s 与方案域 %s 不一致", model.Domain, strings.Join(domains, "、")))
			}
			if _, ok := model.EntityTypes[spec.Primary]; !ok {
				result.Status = "domain_mismatch"
				result.Diagnostics = append(result.Diagnostics, "当前模型缺少主对象 "+spec.Primary)
			}
			primary := Entity{Key: spec.Primary}
			primary.options(model)
			for _, perspective := range spec.Perspectives {
				missing := []string{}
				for _, object := range perspective.Objects {
					if object != spec.Primary && !slices.ContainsFunc(primary.Relations, func(option EntityRelationOption) bool {
						return option.Relation == perspective.Via && option.TargetEntity == object
					}) {
						missing = append(missing, object)
					}
				}
				if len(missing) > 0 {
					if result.Status == "compiled" {
						result.Status = "needs_relation_binding"
					}
					result.Diagnostics = append(result.Diagnostics, perspective.ID+" 需显式声明 via 关联路径："+strings.Join(missing, "、"))
				}
			}
			out = append(out, result)
		}
		break
	}
	return out
}
