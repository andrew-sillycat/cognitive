package cognitive

import (
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

// MarketPackage 是资产市场(外部目录)中一个提供商包的只读摘要。
// 内容来自外部解决方案目录(cognitive-solutions)的 solution.yaml,
// 对企业一律视为未验证资产;导入动作由验证推演 + fork 流程承担。
type MarketPackage struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Version   string   `json:"version"`
	Status    string   `json:"status"`
	Summary   string   `json:"summary"`
	Industry  string   `json:"industry,omitempty"`
	Scenarios []string `json:"scenarios,omitempty"`
	Owners    []string `json:"owners,omitempty"`
	Tags      []string `json:"tags,omitempty"`
	Domains   []string `json:"domains,omitempty"`
	Path      string   `json:"path"`
}

// MarketCatalog 是外部目录源的整体视图。
type MarketCatalog struct {
	Provider string          `json:"provider"`
	Packages []MarketPackage `json:"packages"`
}

type marketSolutionManifest struct {
	Metadata struct {
		ID        string   `yaml:"id"`
		Name      string   `yaml:"name"`
		Version   string   `yaml:"version"`
		Status    string   `yaml:"status"`
		Summary   string   `yaml:"summary"`
		Industry  string   `yaml:"industry"`
		Scenarios []string `yaml:"scenarios"`
		Owners    []string `yaml:"owners"`
		Tags      []string `yaml:"tags"`
	} `yaml:"metadata"`
	Spec struct {
		Domains []struct {
			Ref string `yaml:"ref"`
		} `yaml:"domains"`
	} `yaml:"spec"`
}

type marketCatalogDocument struct {
	Metadata struct {
		ID   string `yaml:"id"`
		Name string `yaml:"name"`
	} `yaml:"metadata"`
}

// MarketCatalogService 只读扫描外部解决方案目录,不持有凭证、不写文件。
type MarketCatalogService struct {
	root string
}

func NewMarketCatalogService(root string) *MarketCatalogService {
	return &MarketCatalogService{root: root}
}

// Configured 报告外部目录源是否已配置。
func (s *MarketCatalogService) Configured() bool {
	return s != nil && s.root != ""
}

// Catalog 读取 catalog.yaml 的提供方信息并扫描 solutions/ 下的 solution.yaml 清单。
// 单个包解析失败时跳过该包而不是整体失败,保证目录的其余部分仍可见。
func (s *MarketCatalogService) Catalog() (*MarketCatalog, error) {
	if !s.Configured() {
		return &MarketCatalog{}, nil
	}
	catalog := &MarketCatalog{Provider: filepath.Clean(s.root)}
	if raw, err := os.ReadFile(filepath.Join(s.root, "catalog.yaml")); err == nil {
		var doc marketCatalogDocument
		if yamlErr := yaml.Unmarshal(raw, &doc); yamlErr == nil && doc.Metadata.Name != "" {
			catalog.Provider = doc.Metadata.Name
		}
	}
	entries, err := os.ReadDir(filepath.Join(s.root, "solutions"))
	if err != nil {
		if os.IsNotExist(err) {
			return catalog, nil
		}
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		raw, readErr := os.ReadFile(filepath.Join(s.root, "solutions", entry.Name(), "solution.yaml"))
		if readErr != nil {
			continue
		}
		var manifest marketSolutionManifest
		if yamlErr := yaml.Unmarshal(raw, &manifest); yamlErr != nil {
			continue
		}
		pkg := MarketPackage{
			ID:        manifest.Metadata.ID,
			Name:      manifest.Metadata.Name,
			Version:   manifest.Metadata.Version,
			Status:    manifest.Metadata.Status,
			Summary:   manifest.Metadata.Summary,
			Industry:  manifest.Metadata.Industry,
			Scenarios: manifest.Metadata.Scenarios,
			Owners:    manifest.Metadata.Owners,
			Tags:      manifest.Metadata.Tags,
			Path:      filepath.Join("solutions", entry.Name()),
		}
		if pkg.ID == "" {
			pkg.ID = entry.Name()
		}
		if pkg.Name == "" {
			pkg.Name = entry.Name()
		}
		for _, domain := range manifest.Spec.Domains {
			if domain.Ref != "" {
				pkg.Domains = append(pkg.Domains, domain.Ref)
			}
		}
		catalog.Packages = append(catalog.Packages, pkg)
	}
	sort.Slice(catalog.Packages, func(i, j int) bool { return catalog.Packages[i].ID < catalog.Packages[j].ID })
	return catalog, nil
}
