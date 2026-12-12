package ontologydesign

import (
	"regexp"
	"strings"

	"dintal.io/ontology/schema"
)

// Column names are logical labels, not connection strings or SQL expressions.
var sourceColumn = regexp.MustCompile(`^[\p{L}\p{N}\p{M}_. ()（）%\-]{1,128}$`)

// Build all properties and mappings on the new entity before adding it to the
// tenant's draft. No actual source is opened and no record values are stored.
func initializeProperties(m *schema.OntologyModel, e *schema.EntityTypeDef, c Change) error {
	legacy := c.Properties == nil && c.PrimaryDisplay == "" && c.DataSource == ""
	if legacy {
		if c.PrimaryType == "" {
			c.PrimaryType = "string"
		}
		c.Properties = []Property{{Key: c.PrimaryKey, Label: c.PrimaryKey, Type: c.PrimaryType, Required: true}}
	}
	if c.DataSource != "" && !identifier.MatchString(c.DataSource) {
		return invalid("数据集标识无效")
	}
	binding := schema.SourceMappingDef{Key: c.DataSource, BindsEntity: c.Key, FieldMap: map[string]string{}}
	e.Properties = make(map[string]schema.PropertyDef, len(c.Properties))
	for _, p := range c.Properties {
		if !identifier.MatchString(p.Key) {
			return invalid("属性标识 %q 无效", p.Key)
		}
		if _, dup := e.Properties[p.Key]; dup {
			return invalid("属性标识 %q 重复", p.Key)
		}
		p.Label, p.Description = strings.TrimSpace(p.Label), strings.TrimSpace(p.Description)
		if p.Label == "" || !validText(p.Label, p.Description) {
			return invalid("请检查属性 %s 的名称与说明", p.Key)
		}
		if err := checkPropertyType(m, p.Type, p.StructRef); err != nil {
			return err
		}
		prop := schema.PropertyDef{Type: p.Type, StructRef: p.StructRef, Required: p.Required,
			Semantic: &schema.SemanticDef{Alias: p.Label, Description: p.Description}}
		if p.SourceColumn != "" {
			column := strings.TrimSpace(p.SourceColumn)
			if c.DataSource == "" || column == "" || !sourceColumn.MatchString(p.SourceColumn) {
				return invalid("请检查属性 %s 对应的数据集与源列名称", p.Key)
			}
			if _, dup := binding.FieldMap[column]; dup {
				return invalid("源列 %q 重复映射", column)
			}
			binding.FieldMap[column] = p.Key
			if p.Key == c.PrimaryKey {
				binding.IdentityMap = map[string]string{column: p.Key}
			}
			prop.Supply = schema.SupplyDef{Kind: schema.SupplySourced, Descriptor: map[string]string{"source_ref": c.DataSource}}
		}
		if len(p.SourceFields) > 0 {
			if c.DataSource == "" || p.Type != schema.ValueTypeStruct || p.SourceColumn != "" {
				return invalid("请为复合属性选择整列或子字段映射")
			}
			for path, src := range p.SourceFields {
				col := strings.TrimSpace(src)
				if !sourceColumn.MatchString(col) || path == "" {
					return invalid("无效的源列或子字段")
				}
				if _, dup := binding.FieldMap[col]; dup {
					return invalid("源列 %q 重复映射", col)
				}
				binding.FieldMap[col] = p.Key + "." + path
			}
			prop.Supply = schema.SupplyDef{Kind: schema.SupplySourced, Descriptor: map[string]string{"source_ref": c.DataSource}}
		}
		e.Properties[p.Key] = prop
	}
	pk, ok := e.Properties[c.PrimaryKey]
	if !ok || !pk.Required || (pk.Type != "string" && pk.Type != "int") || (c.PrimaryType != "" && c.PrimaryType != pk.Type) {
		return invalid("主键须为已声明的必填 string 或 int 属性，且类型与声明一致")
	}
	if !legacy {
		switch e.Properties[c.PrimaryDisplay].Type {
		case "string", "text", "int":
			e.PrimaryDisplay = c.PrimaryDisplay
		default:
			return invalid("请选择 string、text 或 int 属性作为显示标题")
		}
	}
	if c.DataSource != "" {
		if len(binding.IdentityMap) == 0 {
			return invalid("主键必须映射到数据集中的一列")
		}
		if err := m.CheckMappingPaths(*e, binding.FieldMap); err != nil {
			return invalid("%v", err)
		}
		e.BoundMappings = []schema.SourceMappingDef{binding}
	}
	return nil
}

// Project only unambiguous column mappings from a single logical source.
// Imported binding descriptors may contain deployment-specific information.
func entitySource(e schema.EntityTypeDef) (string, map[string]string) {
	if len(e.BoundMappings) != 1 || !identifier.MatchString(e.BoundMappings[0].Key) {
		return "", nil
	}
	mapping := e.BoundMappings[0]
	columns := make(map[string]string, len(mapping.FieldMap))
	for col, property := range mapping.FieldMap {
		if _, dup := columns[property]; dup || !sourceColumn.MatchString(col) {
			columns[property] = ""
			continue
		}
		columns[property] = col
	}
	return mapping.Key, columns
}

func sourceFields(e schema.EntityTypeDef, key string, columns map[string]string) map[string]string {
	if e.Properties[key].Type != schema.ValueTypeStruct {
		return nil
	}
	var out map[string]string
	for dst, col := range columns {
		if _, literal := e.Properties[dst]; literal || col == "" || !strings.HasPrefix(dst, key+".") {
			continue
		}
		if out == nil {
			out = map[string]string{}
		}
		out[strings.TrimPrefix(dst, key+".")] = col
	}
	return out
}
