package ontologydesign

import (
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type Struct struct {
	Key         string        `json:"key"`
	Label       string        `json:"label"`
	Description string        `json:"description"`
	Fields      []StructField `json:"fields"`
	References  []string      `json:"references"`
	Builtin     bool          `json:"builtin"`
	Changed     bool          `json:"changed"`
}

type StructField struct {
	Key         string `json:"key"`
	Type        string `json:"type"`
	StructRef   string `json:"struct_ref,omitempty"`
	TermRef     string `json:"term_ref,omitempty"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

func checkStructRef(m *schema.OntologyModel, typ, ref string) error {
	if schema.IsStructTypeRef(typ) {
		if _, ok := schema.ResolveStructType(m.StructTypes, ref); !ok {
			return invalid("请选择已定义的结构体，未找到 %q", ref)
		}
	} else if ref != "" {
		return invalid("只有结构体类型才能指定引用")
	}
	return nil
}

func structUsers(m *schema.OntologyModel) map[string][]string {
	result := map[string][]string{}
	add := func(ref, owner, field string) {
		if ref != "" {
			result[ref] = append(result[ref], owner+"."+field)
		}
	}
	for key, e := range m.EntityTypes {
		for name, p := range e.Properties {
			add(p.StructRef, "对象 "+key, name)
		}
	}
	for _, r := range m.Relations {
		for _, p := range r.Properties {
			add(p.StructRef, "关系 "+r.Type, p.Name)
		}
	}
	for _, i := range m.Interfaces {
		for _, p := range i.SharedProperties {
			add(p.StructRef, "接口 "+i.Name, p.Name)
		}
	}
	for _, defs := range []map[string]schema.StructTypeDef{m.StructTypes, schema.BuiltinStructTypes()} {
		for key, def := range defs {
			for name, f := range def.Fields {
				add(f.StructRef, "结构体 "+key, name)
			}
		}
	}
	for _, list := range result {
		slices.Sort(list)
	}
	return result
}

func (d *draft) describeStructs(doc *Document) {
	refs := structUsers(d.model)
	doc.RemovedStructs = []string{}
	for key := range d.published.StructTypes {
		if _, ok := d.model.StructTypes[key]; !ok {
			doc.RemovedStructs = append(doc.RemovedStructs, key)
		}
	}
	slices.Sort(doc.RemovedStructs)
	doc.Dirty = doc.Dirty || len(doc.RemovedStructs) > 0
	for _, defs := range []map[string]schema.StructTypeDef{d.model.StructTypes, schema.BuiltinStructTypes()} {
		for key, def := range defs {
			orig, exists := d.published.StructTypes[key]
			item := Struct{Key: key, Label: nonempty(def.Alias, key), Description: def.Description, Builtin: def.Builtin,
				Fields: []StructField{}, References: append([]string{}, refs[key]...), Changed: !def.Builtin && (!exists || !sameDefinition(orig, def))}
			doc.Dirty = doc.Dirty || item.Changed
			for name, f := range def.Fields {
				item.Fields = append(item.Fields, StructField{Key: name, Type: f.Type, StructRef: f.StructRef, TermRef: f.TermRef, Required: f.Required, Description: f.Description})
			}
			sort.Slice(item.Fields, func(i, j int) bool { return item.Fields[i].Key < item.Fields[j].Key })
			doc.Structs = append(doc.Structs, item)
		}
	}
	sort.Slice(doc.Structs, func(i, j int) bool {
		a, b := doc.Structs[i], doc.Structs[j]
		if a.Builtin != b.Builtin {
			return !a.Builtin
		}
		return a.Key < b.Key
	})
}

func changeStruct(m *schema.OntologyModel, c Change) error {
	if _, ok := schema.BuiltinStructTypes()[c.Key]; ok {
		return invalid("平台内置结构体只读")
	}
	current, exists := m.StructTypes[c.Key]
	if err := checkExistence(c, exists); err != nil {
		return err
	}
	users := structUsers(m)[c.Key]
	if c.Action == "delete" {
		if len(users) > 0 {
			return invalid("结构体 %s 仍被 %s 引用", c.Key, users[0])
		}
		delete(m.StructTypes, c.Key)
		return nil
	}
	if len(c.Fields) == 0 {
		return invalid("结构体至少需要一个字段")
	}
	fields := make(map[string]schema.StructFieldDef, len(c.Fields))
	for _, f := range c.Fields {
		name := strings.TrimSpace(f.Key)
		if !identifier.MatchString(name) {
			return invalid("字段标识 %q 无效", name)
		}
		if _, dup := fields[name]; dup {
			return invalid("字段标识 %q 重复", name)
		}
		if !schema.ValidStructFieldType(f.Type) {
			return invalid("字段 %s 的类型无效", name)
		}
		if err := checkStructRef(m, f.Type, f.StructRef); err != nil {
			return err
		}
		if strings.ContainsRune(f.Description, 0) || utf8.RuneCountInString(f.Description) > 8192 {
			return invalid("字段 %s 的说明过长或包含非法字符", name)
		}
		prev, had := current.Fields[name]
		// Keep imported validation contracts intact on edits to other fields.
		changed := prev.Type != f.Type || prev.StructRef != f.StructRef
		if changed && prev.Validation != nil {
			return invalid("字段 %s 含有校验规则，不能直接修改类型", name)
		}
		if len(users) > 0 && (had && (changed || prev.Required != f.Required) || !had && f.Required) {
			return invalid("结构体仍被 %s 引用，只能补充可选字段或编辑说明", users[0])
		}
		termRef, err := validateTermRef(f.TermRef)
		if err != nil {
			return err
		}
		if had && termRef == "" && f.TermRef == "" {
			termRef = prev.TermRef
		}
		fields[name] = schema.StructFieldDef{Type: f.Type, StructRef: f.StructRef, TermRef: termRef, Description: strings.TrimSpace(f.Description), Required: f.Required, Validation: prev.Validation}
	}
	if len(users) > 0 {
		for key := range current.Fields {
			if _, exists := fields[key]; !exists {
				return invalid("结构体仍被 %s 引用，不能删除字段 %s", users[0], key)
			}
		}
	}
	if m.StructTypes == nil {
		m.StructTypes = make(map[string]schema.StructTypeDef)
	}
	m.StructTypes[c.Key] = schema.StructTypeDef{Alias: c.Label, Description: c.Description, Fields: fields}
	return nil
}
