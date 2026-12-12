package pipeline

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	OperatorPackAPIVersion = "cognitive.operator/v1"
	OperatorPackKind       = "OperatorDescriptor"
)

var operatorRefPattern = regexp.MustCompile(`^[a-z][a-z0-9_.-]*@[0-9][a-z0-9.-]*$`)

// OperatorPack 是可声明式加载的单个版本化算子契约。它只授权 Registry 可见性，
// 不因 YAML 中出现 implementation 就授予代码执行能力；运行适配器必须由宿主显式注入。
type OperatorPack struct {
	APIVersion string             `yaml:"api_version"`
	Kind       string             `yaml:"kind"`
	Descriptor OperatorDescriptor `yaml:"descriptor"`
}

// ComposeOperatorRegistries 合并多个已发布 Registry，并拒绝覆盖同一版本引用。
// 因而扩展包不能静默替换平台内置算子，也不能用加载顺序改变 Definition 语义。
func ComposeOperatorRegistries(registries ...OperatorRegistry) (*StaticOperatorRegistry, error) {
	items := make([]OperatorDescriptor, 0)
	seen := map[string]struct{}{}
	for _, registry := range registries {
		if registry == nil {
			continue
		}
		for _, descriptor := range registry.List() {
			if err := ValidateOperatorDescriptor(descriptor); err != nil {
				return nil, err
			}
			if _, exists := seen[descriptor.Ref]; exists {
				return nil, fmt.Errorf("duplicate operator ref %q", descriptor.Ref)
			}
			seen[descriptor.Ref] = struct{}{}
			items = append(items, descriptor)
		}
	}
	return NewStaticOperatorRegistry(items), nil
}

// LoadOperatorPacks 加载目录下的 *.yaml / *.yml。未知字段、重复引用或无版本引用
// 都会使整个快照加载失败，避免只加载半套扩展后继续运行。
func LoadOperatorPacks(dir string) (*StaticOperatorRegistry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read operator_packs dir %s: %w", dir, err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	descriptors := make([]OperatorDescriptor, 0, len(entries))
	seen := map[string]string{}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".yaml" && ext != ".yml" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read operator pack %s: %w", path, err)
		}
		var pack OperatorPack
		decoder := yaml.NewDecoder(bytes.NewReader(data))
		decoder.KnownFields(true)
		if err := decoder.Decode(&pack); err != nil {
			return nil, fmt.Errorf("parse operator pack %s: %w", path, err)
		}
		if pack.APIVersion != OperatorPackAPIVersion {
			return nil, fmt.Errorf("operator pack %s: api_version must be %q", path, OperatorPackAPIVersion)
		}
		if pack.Kind != OperatorPackKind {
			return nil, fmt.Errorf("operator pack %s: kind must be %q", path, OperatorPackKind)
		}
		if err := ValidateOperatorDescriptor(pack.Descriptor); err != nil {
			return nil, fmt.Errorf("operator pack %s: %w", path, err)
		}
		if previous, exists := seen[pack.Descriptor.Ref]; exists {
			return nil, fmt.Errorf("operator pack %s: duplicate ref %q already declared by %s", path, pack.Descriptor.Ref, previous)
		}
		seen[pack.Descriptor.Ref] = path
		descriptors = append(descriptors, pack.Descriptor)
	}
	return NewStaticOperatorRegistry(descriptors), nil
}

// ValidateOperatorDescriptor 校验设计器和编译器共同依赖的稳定契约。
func ValidateOperatorDescriptor(descriptor OperatorDescriptor) error {
	if !operatorRefPattern.MatchString(descriptor.Ref) {
		return fmt.Errorf("operator ref %q must be namespace.name@version", descriptor.Ref)
	}
	if strings.TrimSpace(descriptor.Name) == "" || strings.TrimSpace(descriptor.Category) == "" {
		return fmt.Errorf("operator %s: name and category are required", descriptor.Ref)
	}
	validKinds := map[string]bool{"source": true, "transform": true, "mapping": true, "gate": true, "sink": true, "quarantine": true}
	if !validKinds[descriptor.Kind] {
		return fmt.Errorf("operator %s: unsupported kind %q", descriptor.Ref, descriptor.Kind)
	}
	implementationParts := strings.SplitN(descriptor.Implementation, "://", 2)
	validSchemes := map[string]bool{"runtime": true, "adapter": true, "api": true, "mcp": true, "skill": true}
	if len(implementationParts) != 2 || !validSchemes[implementationParts[0]] || strings.TrimSpace(implementationParts[1]) == "" {
		return fmt.Errorf("operator %s: implementation must use runtime://, adapter://, api://, mcp:// or skill://", descriptor.Ref)
	}
	if parts := strings.SplitN(descriptor.SchemaRef, "://", 2); len(parts) != 2 || strings.TrimSpace(parts[1]) == "" {
		return fmt.Errorf("operator %s: schema_ref must be a versioned resource URI", descriptor.Ref)
	}
	if len(descriptor.Profiles) == 0 {
		return fmt.Errorf("operator %s: at least one profile is required", descriptor.Ref)
	}
	profiles := map[string]struct{}{}
	for _, profile := range descriptor.Profiles {
		if profile != "structured" && profile != "document" {
			return fmt.Errorf("operator %s: unsupported profile %q", descriptor.Ref, profile)
		}
		if _, duplicate := profiles[profile]; duplicate {
			return fmt.Errorf("operator %s: duplicate profile %q", descriptor.Ref, profile)
		}
		profiles[profile] = struct{}{}
	}
	if len(descriptor.Outputs) == 0 {
		return fmt.Errorf("operator %s: at least one output port is required", descriptor.Ref)
	}
	if err := validatePortSet(descriptor.Ref, "input", descriptor.Inputs); err != nil {
		return err
	}
	if err := validatePortSet(descriptor.Ref, "output", descriptor.Outputs); err != nil {
		return err
	}
	configKeys := map[string]struct{}{}
	validConfigTypes := map[string]bool{"text": true, "textarea": true, "resource": true, "select": true, "number": true, "boolean": true}
	for _, field := range descriptor.ConfigFields {
		if strings.TrimSpace(field.Key) == "" || strings.TrimSpace(field.Label) == "" || !validConfigTypes[field.Type] {
			return fmt.Errorf("operator %s: invalid config field %q", descriptor.Ref, field.Key)
		}
		if _, duplicate := configKeys[field.Key]; duplicate {
			return fmt.Errorf("operator %s: duplicate config field %q", descriptor.Ref, field.Key)
		}
		if field.Type == "select" && len(field.Options) == 0 {
			return fmt.Errorf("operator %s: select field %q requires options", descriptor.Ref, field.Key)
		}
		configKeys[field.Key] = struct{}{}
	}
	return nil
}

func validatePortSet(ref, direction string, ports []PortDef) error {
	seen := map[string]struct{}{}
	for _, port := range ports {
		if strings.TrimSpace(port.Name) == "" || strings.TrimSpace(port.Type) == "" {
			return fmt.Errorf("operator %s: %s port name and type are required", ref, direction)
		}
		if _, duplicate := seen[port.Name]; duplicate {
			return fmt.Errorf("operator %s: duplicate %s port %q", ref, direction, port.Name)
		}
		seen[port.Name] = struct{}{}
	}
	return nil
}
