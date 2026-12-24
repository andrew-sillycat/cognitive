package ontologydesign

import (
	"context"
	"regexp"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

// Column names are logical labels, not connection strings or SQL expressions.
var sourceColumn = regexp.MustCompile(`^[\p{L}\p{N}\p{M}_. ()（）%\-]{1,128}$`)

// Build all properties and mappings on the new entity before adding it to the
// tenant's draft. No actual source is opened and no record values are stored.
func (s *Service) initializeProperties(ctx context.Context, m *schema.OntologyModel, e *schema.EntityTypeDef, c Change) error {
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
		if err := rejectRetiredValueTypeFields(p.ValueTypeRef, p.ValueTypeVersion); err != nil {
			return err
		}
		termRef, err := validateTermRef(p.TermRef)
		if err != nil {
			return err
		}
		prop := schema.PropertyDef{
			Type:      p.Type,
			StructRef: p.StructRef,
			TermRef:   termRef,
			Required:  p.Required,
			Semantic:  &schema.SemanticDef{Alias: p.Label, Description: p.Description},
		}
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
		e.BoundMappings = []schema.SourceMappingDef{binding}
	}
	return nil
}

// Project only unambiguous column mappings from a single logical table source.
// Document proof mappings (FieldProofs-only without FieldMap) do not obscure the table source.
func entitySource(e schema.EntityTypeDef) (string, map[string]string) {
	var tableMappings []schema.SourceMappingDef
	for _, bm := range e.BoundMappings {
		if len(bm.FieldMap) == 0 && len(bm.FieldProofs) > 0 {
			continue
		}
		tableMappings = append(tableMappings, bm)
	}
	if len(tableMappings) != 1 || !identifier.MatchString(tableMappings[0].Key) {
		return "", nil
	}
	mapping := tableMappings[0]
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
