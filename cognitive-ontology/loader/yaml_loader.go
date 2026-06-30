package loader

import (
	"fmt"
	"os"

	"dintal.io/ontology/schema"
	"gopkg.in/yaml.v3"
)

// LoadYAML 从文件路径加载本体模型
func LoadYAML(path string) (*schema.OntologyModel, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read ontology file: %w", err)
	}
	return Parse(data)
}

// Parse 从字节流解析本体模型
func Parse(data []byte) (*schema.OntologyModel, error) {
	var model schema.OntologyModel
	if err := yaml.Unmarshal(data, &model); err != nil {
		return nil, fmt.Errorf("parse ontology yaml: %w", err)
	}
	normalizeModel(&model)
	if err := validate(&model); err != nil {
		return nil, err
	}
	return &model, nil
}

// normalizeModel 加载后归一：把零散的检索开关（Vectorized/Searchable）收敛到 semantic_role，
// 向后兼容旧 pack。map 值是拷贝，归一后写回。
func normalizeModel(m *schema.OntologyModel) {
	for etName, et := range m.EntityTypes {
		et.NormalizeLifecycleState()
		for pName, prop := range et.Properties {
			prop.NormalizeSemanticRole()
			if prop.Semantic != nil {
				prop.Semantic.NormalizeSemanticState()
			}
			et.Properties[pName] = prop
		}
		m.EntityTypes[etName] = et
	}
	normalizeDictionaries(m)
}

// normalizeDictionaries 归一字典值状态：空或非法 state 一律归 active。
func normalizeDictionaries(m *schema.OntologyModel) {
	for di := range m.Dictionaries {
		for ei := range m.Dictionaries[di].Entries {
			switch m.Dictionaries[di].Entries[ei].State {
			case schema.DictEntryActive, schema.DictEntryDeprecated:
				// 合法值保留
			default:
				m.Dictionaries[di].Entries[ei].State = schema.DictEntryActive
			}
		}
	}
}

// validate 校验模型包自身的合法性
func validate(m *schema.OntologyModel) error {
	if m.Version == "" {
		return fmt.Errorf("ontology: version is required")
	}
	if m.Domain == "" {
		return fmt.Errorf("ontology: domain is required")
	}
	if len(m.EntityTypes) == 0 {
		return fmt.Errorf("ontology: at least one entity_type is required")
	}
	for name, et := range m.EntityTypes {
		if err := validateEntityType(name, &et); err != nil {
			return err
		}
	}
	if err := validateDictionaries(m); err != nil {
		return err
	}
	return nil
}

// validateDictionaries 校验字典：key 必填、字典内 code 唯一。
func validateDictionaries(m *schema.OntologyModel) error {
	seenDict := map[string]struct{}{}
	for _, d := range m.Dictionaries {
		if d.Key == "" {
			return fmt.Errorf("dictionary: key is required")
		}
		if _, dup := seenDict[d.Key]; dup {
			return fmt.Errorf("dictionary %q: duplicate dictionary key", d.Key)
		}
		seenDict[d.Key] = struct{}{}
		seenCode := map[string]struct{}{}
		for _, e := range d.Entries {
			if e.Code == "" {
				return fmt.Errorf("dictionary %q: entry code is required", d.Key)
			}
			if _, dup := seenCode[e.Code]; dup {
				return fmt.Errorf("dictionary %q: duplicate code %q", d.Key, e.Code)
			}
			seenCode[e.Code] = struct{}{}
		}
	}
	return nil
}

func validateEntityType(name string, et *schema.EntityTypeDef) error {
	if len(et.IdentityFields) == 0 {
		return fmt.Errorf("entity_type %s: identity_fields is required", name)
	}
	for _, field := range et.IdentityFields {
		if _, ok := et.Properties[field]; !ok {
			return fmt.Errorf("entity_type %s: identity_field %q not found in properties", name, field)
		}
	}
	// cognitive_domain 合法值校验由 checkCognitiveDomains 对照 manifest 做，此处不再硬编码。
	return nil
}
