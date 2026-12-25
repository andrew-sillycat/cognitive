package osdk

import (
	"regexp"
	"slices"
)

var toolName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

func (resolved *ResolvedApplication) validate() []string {
	app := &resolved.App
	catalog := resolved.Catalog
	var issues []string
	add := func(name, kind, desc, id, link, permission string) {
		if !toolName.MatchString(name) || slices.Contains(app.ToolNames, name) {
			issues = append(issues, "mcp:"+name)
		}
		app.ToolNames = append(app.ToolNames, name)
		resolved.Tools = append(resolved.Tools, Tool{name, kind, desc, true, id, link, permission})
	}
	objects, links, aliases, interfaces, actions, functions := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	if len(catalog.Objects) > 0 {
		add("oag_schema_query", "oag_schema", "通过 OAG 查询应用授权范围内的本体类型与属性契约", "", "", "objects:read")
		add("oag_object_query", "oag_object", "通过 OAG 按过滤条件与关键字检索已生效本体对象及特征", "", "", "objects:read")
	}
	for _, obj := range catalog.Objects {
		objects[obj.Key] = true
		add("get_"+obj.Key, "object", "读取"+obj.Name, obj.Key, "", "objects:read")
		add("list_"+obj.Key, "object", "列出"+obj.Name, obj.Key, "", "objects:read")
	}
	for _, item := range catalog.Interfaces {
		interfaces[item.Key] = true
	}
	if len(catalog.Links) > 0 {
		add("oag_graph_traverse", "oag_graph", "通过 OAG 执行受控邻居关系查询与多跳图谱穿透遍历", "", "", "objects:read")
		add("oag_evidence_explain", "oag_evidence", "通过 OAG 溯源关系原件证据定位与采信解释", "", "", "evidence:read")
	}
	for _, link := range catalog.Links {
		links[link.Key] = true
		links[link.Forward] = true
		names := []string{link.Key, link.Reverse}
		if link.Key != link.Forward {
			names = append(names, link.Forward)
		}
		for _, name := range names {
			if aliases[name] {
				issues = append(issues, "link:"+name)
			}
			aliases[name] = true
		}
		traverse := func(starts []string, name string) {
			for _, start := range starts {
				add("traverse_"+start+"__"+name, "link", "遍历"+link.Name, start, name, "objects:read")
			}
		}
		traverse(link.Sources, link.Forward)
		traverse(link.Targets, link.Reverse)
	}
	for _, fn := range catalog.Functions {
		functions[fn.ID+"@"+fn.Version] = true
		add("query_"+fn.API, "function", fn.Name, fn.API, "", "queries:execute")
	}
	for _, rule := range catalog.Rules {
		add("rule_"+rule.ID, "rule", rule.Name, rule.ID, "", "rules:evaluate")
	}
	check := func(kind string, expected []string, available map[string]bool) {
		seen := map[string]bool{}
		for _, key := range expected {
			if !available[key] || seen[key] {
				issues = append(issues, kind+":"+key)
			}
			seen[key] = true
		}
	}
	for _, action := range catalog.Actions {
		actions[action.ID] = true
		add("validate_"+action.ID, "action", action.Name, action.ID, "", "actions:validate")
		check("object", action.Objects, objects)
		check("link", action.Links, links)
	}
	check("object", app.Objects, objects)
	check("interface", app.Interfaces, interfaces)
	check("link", app.Links, links)
	check("action", app.Actions, actions)
	check("action", app.Policy.Actions, actions)
	seenFunctions := map[string]bool{}
	for _, fn := range app.Functions {
		key := fn.ID + "@" + fn.Version
		if !functions[key] || seenFunctions[fn.ID] {
			issues = append(issues, "function:"+key)
		}
		seenFunctions[fn.ID] = true
	}
	slices.Sort(app.ToolNames)
	return issues
}
