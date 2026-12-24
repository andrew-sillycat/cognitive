package ontologydesign

import (
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/andrew-sillycat/cognitive/core/ontology/schema"
)

type SharedProperty struct {
	Key        string                `json:"key"`
	Type       string                `json:"type"`
	StructRef  string                `json:"struct_ref,omitempty"`
	TermRef    string                `json:"term_ref,omitempty"`
	Validation *schema.ValidationDef `json:"validation,omitempty"`
	Required   bool                  `json:"required"`
}

type InterfaceImplementation struct {
	EntityType       string            `json:"entity_type"`
	PropertyBindings map[string]string `json:"property_bindings,omitempty"`
}

type Interface struct {
	Key              string                    `json:"key"`
	Label            string                    `json:"label"`
	Description      string                    `json:"description"`
	SharedProperties []SharedProperty          `json:"shared_properties"`
	Implementations  []InterfaceImplementation `json:"implementations"`
	References       []string                  `json:"references"`
	Changed          bool                      `json:"changed"`
}

type EntityInterfaceBinding struct {
	Key              string            `json:"key"`
	Label            string            `json:"label"`
	PropertyBindings map[string]string `json:"property_bindings"`
}

func nonNilInterfaces(list []schema.InterfaceDef) []schema.InterfaceDef {
	if list == nil {
		return []schema.InterfaceDef{}
	}
	return list
}

func findInterface(m *schema.OntologyModel, key string) int {
	for i, iface := range m.Interfaces {
		if iface.Name == key {
			return i
		}
	}
	return -1
}

func interfaceUsers(m *schema.OntologyModel) map[string][]string {
	out := map[string][]string{}
	add := func(ifaceKey, ref string) {
		if ifaceKey == "" || ref == "" {
			return
		}
		if !slices.Contains(out[ifaceKey], ref) {
			out[ifaceKey] = append(out[ifaceKey], ref)
		}
	}
	for _, iface := range m.Interfaces {
		for _, impl := range iface.Implementations {
			add(iface.Name, "对象实现 "+impl.EntityType)
		}
	}
	for _, r := range m.Relations {
		if _, isIface := m.InterfaceByName(r.SourceEntity); isIface {
			add(r.SourceEntity, "关系 "+r.Type)
		}
		if _, isIface := m.InterfaceByName(r.TargetEntity); isIface {
			add(r.TargetEntity, "关系 "+r.Type)
		}
		for _, st := range r.SourceTypes {
			if _, isIface := m.InterfaceByName(st); isIface {
				add(st, "关系 "+r.Type)
			}
		}
		for _, tt := range r.TargetTypes {
			if _, isIface := m.InterfaceByName(tt); isIface {
				add(tt, "关系 "+r.Type)
			}
		}
	}
	for _, l := range m.Logic {
		if _, isIface := m.InterfaceByName(l.AppliesTo); isIface {
			add(l.AppliesTo, "逻辑 "+l.ID)
		}
	}
	for _, a := range m.Actions {
		if _, isIface := m.InterfaceByName(a.TargetEntity); isIface {
			add(a.TargetEntity, "动作 "+a.ID)
		}
	}
	for _, j := range m.Journeys {
		if _, isIface := m.InterfaceByName(j.SubjectType); isIface {
			add(j.SubjectType, "业务流程 "+j.ID)
		}
		if _, isIface := m.InterfaceByName(j.TrackedObjectType); isIface {
			add(j.TrackedObjectType, "业务流程 "+j.ID)
		}
	}
	for _, list := range out {
		slices.Sort(list)
	}
	return out
}

func effectiveInterfaceBindings(iface schema.InterfaceDef, et schema.EntityTypeDef, raw map[string]string) map[string]string {
	resolved := map[string]string{}
	for _, sp := range iface.SharedProperties {
		if sp.Name == "" {
			continue
		}
		target := strings.TrimSpace(raw[sp.Name])
		if target == "" {
			if _, ok := et.Properties[sp.Name]; ok {
				target = sp.Name
			}
		}
		if target != "" {
			resolved[sp.Name] = target
		}
	}
	return resolved
}

func (d *draft) describeInterfaces(doc *Document) {
	doc.Interfaces = []Interface{}
	doc.RemovedInterfaces = []string{}
	origByKey := map[string]schema.InterfaceDef{}
	for _, iface := range d.published.Interfaces {
		origByKey[iface.Name] = iface
	}
	curKeys := map[string]bool{}
	for _, iface := range d.model.Interfaces {
		curKeys[iface.Name] = true
	}
	for key := range origByKey {
		if !curKeys[key] {
			doc.RemovedInterfaces = append(doc.RemovedInterfaces, key)
		}
	}
	slices.Sort(doc.RemovedInterfaces)
	doc.Dirty = doc.Dirty || len(doc.RemovedInterfaces) > 0

	refs := interfaceUsers(d.model)
	byEntity := map[string][]EntityInterfaceBinding{}

	for _, def := range d.model.Interfaces {
		orig, exists := origByKey[def.Name]
		item := Interface{
			Key:              def.Name,
			Label:            nonempty(def.Alias, def.Name),
			Description:      def.Description,
			SharedProperties: []SharedProperty{},
			Implementations:  []InterfaceImplementation{},
			References:       append([]string{}, refs[def.Name]...),
			Changed:          !exists || !sameDefinition(orig, def),
		}
		doc.Dirty = doc.Dirty || item.Changed
		for _, sp := range def.SharedProperties {
			item.SharedProperties = append(item.SharedProperties, SharedProperty{
				Key:        sp.Name,
				Type:       sp.Type,
				StructRef:  sp.StructRef,
				TermRef:    sp.TermRef,
				Validation: sp.Validation,
				Required:   sp.Required,
			})
		}
		for _, impl := range def.Implementations {
			copied := map[string]string{}
			maps.Copy(copied, impl.PropertyBindings)
			item.Implementations = append(item.Implementations, InterfaceImplementation{
				EntityType:       impl.EntityType,
				PropertyBindings: copied,
			})
			if et, ok := d.model.EntityTypes[impl.EntityType]; ok {
				byEntity[impl.EntityType] = append(byEntity[impl.EntityType], EntityInterfaceBinding{
					Key:              def.Name,
					Label:            nonempty(def.Alias, def.Name),
					PropertyBindings: effectiveInterfaceBindings(def, et, impl.PropertyBindings),
				})
			}
		}
		sort.Slice(item.Implementations, func(i, j int) bool {
			return item.Implementations[i].EntityType < item.Implementations[j].EntityType
		})
		doc.Interfaces = append(doc.Interfaces, item)
	}
	sort.Slice(doc.Interfaces, func(i, j int) bool { return doc.Interfaces[i].Key < doc.Interfaces[j].Key })

	for i := range doc.Entities {
		bindings := byEntity[doc.Entities[i].Key]
		if len(bindings) > 0 {
			sort.Slice(bindings, func(a, b int) bool { return bindings[a].Key < bindings[b].Key })
			doc.Entities[i].Implements = bindings
		}
	}
}

func validateEntityInterfaceBinding(m *schema.OntologyModel, iface schema.InterfaceDef, entityKey string, raw map[string]string) (map[string]string, error) {
	et, exists := m.EntityTypes[entityKey]
	if !exists {
		return nil, fmt.Errorf("%w: 对象 %s", ErrNotFound, entityKey)
	}
	sharedByKey := make(map[string]schema.InterfacePropDef, len(iface.SharedProperties))
	for _, sp := range iface.SharedProperties {
		sharedByKey[sp.Name] = sp
	}
	for k, v := range raw {
		if strings.TrimSpace(v) == "" {
			continue
		}
		if _, ok := sharedByKey[k]; !ok {
			return nil, invalid("接口 %s 未声明共享属性 %q", iface.Name, k)
		}
	}
	cleaned := map[string]string{}
	for _, sp := range iface.SharedProperties {
		explicit, provided := raw[sp.Name]
		target := strings.TrimSpace(explicit)
		if !provided && target == "" {
			if sameProp, ok := et.Properties[sp.Name]; ok && schema.CompatibleInterfacePropertyTypes(sp.Type, sp.StructRef, sameProp.Type, sameProp.StructRef) {
				target = sp.Name
			}
		}
		if target == "" {
			if sp.Required {
				return nil, invalid("对象 %s 必须绑定接口 %s 的必填共享属性 %s", entityKey, iface.Name, sp.Name)
			}
			// Guard against modelcheck's implicit same-name fallback on incompatible optional properties.
			if sameProp, ok := et.Properties[sp.Name]; ok && !schema.CompatibleInterfacePropertyTypes(sp.Type, sp.StructRef, sameProp.Type, sameProp.StructRef) {
				return nil, invalid("对象 %s 存在同名但类型不兼容的属性 %s（%s vs %s），请显式绑定兼容属性", entityKey, sp.Name, sameProp.Type, sp.Type)
			}
			continue
		}
		prop, ok := et.Properties[target]
		if !ok {
			return nil, invalid("对象 %s 中不存在属性 %q", entityKey, target)
		}
		if !schema.CompatibleInterfacePropertyTypes(sp.Type, sp.StructRef, prop.Type, prop.StructRef) {
			return nil, invalid("对象属性 %s.%s（%s）与接口共享属性 %s.%s（%s）类型不兼容", entityKey, target, prop.Type, iface.Name, sp.Name, sp.Type)
		}
		cleaned[sp.Name] = target
	}
	return cleaned, nil
}

func changeInterface(m *schema.OntologyModel, c Change) error {
	idx := findInterface(m, c.Key)
	if err := checkExistence(c, idx >= 0); err != nil {
		return err
	}
	if c.Action == "delete" {
		users := interfaceUsers(m)[c.Key]
		if len(users) > 0 {
			return invalid("接口 %s 仍被 %s 引用，请先解除绑定", c.Key, users[0])
		}
		m.Interfaces = slices.Delete(m.Interfaces, idx, idx+1)
		return nil
	}
	if _, shadows := m.EntityTypes[c.Key]; shadows {
		return invalid("接口标识 %s 不能与已有对象类型重名", c.Key)
	}
	if len(c.SharedProperties) == 0 {
		return invalid("接口至少需要声明一个共享属性")
	}
	prevProps := map[string]schema.InterfacePropDef{}
	var prevImpls []schema.InterfaceImplDef
	if idx >= 0 {
		for _, sp := range m.Interfaces[idx].SharedProperties {
			prevProps[sp.Name] = sp
		}
		prevImpls = slices.Clone(m.Interfaces[idx].Implementations)
	}
	seen := map[string]bool{}
	props := make([]schema.InterfacePropDef, 0, len(c.SharedProperties))
	for _, sp := range c.SharedProperties {
		name := strings.TrimSpace(sp.Key)
		if !identifier.MatchString(name) {
			return invalid("共享属性标识 %q 无效", name)
		}
		if seen[name] {
			return invalid("共享属性标识 %q 重复", name)
		}
		seen[name] = true
		if err := checkPropertyType(m, sp.Type, sp.StructRef); err != nil {
			return err
		}
		termRef, err := validateTermRef(sp.TermRef)
		if err != nil {
			return err
		}
		prev := prevProps[name]
		if termRef == "" && sp.TermRef == "" {
			termRef = prev.TermRef
		}
		valDef := sp.Validation
		if valDef == nil {
			valDef = prev.Validation
		}
		if err := schema.ValidateValidationDef(valDef); err != nil {
			return invalid("共享属性 %s 校验规则无效: %v", name, err)
		}
		props = append(props, schema.InterfacePropDef{
			Name:         name,
			Type:         sp.Type,
			StructRef:    sp.StructRef,
			TermRef:      termRef,
			Validation:   valDef,
			SemanticRole: prev.SemanticRole,
			Required:     sp.Required,
		})
	}
	next := schema.InterfaceDef{
		Name:             c.Key,
		Alias:            c.Label,
		Description:      c.Description,
		SharedProperties: props,
	}
	if len(prevImpls) > 0 {
		updatedImpls := make([]schema.InterfaceImplDef, 0, len(prevImpls))
		for _, impl := range prevImpls {
			 pruned := map[string]string{}
			 for k, v := range impl.PropertyBindings {
				 if seen[k] {
					 pruned[k] = v
				 }
			 }
			 cleaned, err := validateEntityInterfaceBinding(m, next, impl.EntityType, pruned)
			 if err != nil {
				 return err
			 }
			 updatedImpls = append(updatedImpls, schema.InterfaceImplDef{
				 EntityType:       impl.EntityType,
				 PropertyBindings: cleaned,
			 })
		}
		next.Implementations = updatedImpls
	}
	if idx < 0 {
		m.Interfaces = append(m.Interfaces, next)
	} else {
		m.Interfaces[idx] = next
	}
	return nil
}

func changeEntityInterface(m *schema.OntologyModel, c Change) error {
	if _, exists := m.EntityTypes[c.Owner]; !exists {
		return fmt.Errorf("%w: 对象 %s", ErrNotFound, c.Owner)
	}
	idx := findInterface(m, c.Key)
	if idx < 0 {
		return fmt.Errorf("%w: 接口 %s", ErrNotFound, c.Key)
	}
	iface := m.Interfaces[idx]
	implIdx := -1
	for i, impl := range iface.Implementations {
		if impl.EntityType == c.Owner {
			implIdx = i
			break
		}
	}
	if err := checkExistence(c, implIdx >= 0); err != nil {
		return err
	}
	if c.Action == "delete" {
		iface.Implementations = slices.Delete(iface.Implementations, implIdx, implIdx+1)
		m.Interfaces[idx] = iface
		return nil
	}
	cleaned, err := validateEntityInterfaceBinding(m, iface, c.Owner, c.PropertyBindings)
	if err != nil {
		return err
	}
	impl := schema.InterfaceImplDef{
		EntityType:       c.Owner,
		PropertyBindings: cleaned,
	}
	if implIdx < 0 {
		iface.Implementations = append(iface.Implementations, impl)
	} else {
		iface.Implementations[implIdx] = impl
	}
	m.Interfaces[idx] = iface
	return nil
}
