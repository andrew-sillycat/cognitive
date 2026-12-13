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
	for _, obj := range catalog.Objects {
		objects[obj.Key] = true
		add("get_"+obj.Key, "object", "读取"+obj.Name, obj.Key, "", "objects:read")
		add("list_"+obj.Key, "object", "列出"+obj.Name, obj.Key, "", "objects:read")
	}
	for _, item := range catalog.Interfaces {
		interfaces[item.Key] = true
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
