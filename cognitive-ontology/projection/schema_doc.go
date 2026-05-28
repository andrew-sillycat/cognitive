package projection

import (
	"fmt"
	"sort"
	"strings"
)

const schemaDocQueryTypes = "object_lookup, object_search, relation_lookup, neighborhood, evidence_lookup, review_query, explain"

type KnowledgeReportObject struct {
	ObjectID   string
	ObjectType string
	Summary    string
}

type KnowledgeReportOptions struct {
	MaxObjects int
	MaxChars   int
}

func (p *Projector) OAGSchemaDoc() string {
	var b strings.Builder
	b.WriteString("# ONTOLOGY_SCHEMA\n\n")
	b.WriteString("## Query Types\n\n")
	b.WriteString(schemaDocQueryTypes)
	b.WriteString("\n\n")

	entityTypes := make([]string, 0, len(p.ontology.EntityTypes))
	for entityType := range p.ontology.EntityTypes {
		entityTypes = append(entityTypes, entityType)
	}
	sort.Strings(entityTypes)

	b.WriteString("## Entity Types\n\n")
	for _, entityType := range entityTypes {
		view := p.QueryView(entityType)
		b.WriteString("### ")
		b.WriteString(entityType)
		b.WriteString("\n\n")
		writeQueryFields(&b, "Searchable", view.SearchableFields)
		writeQueryFields(&b, "Filterable", view.FilterableFields)
		writeQueryFields(&b, "Vectorized", view.VectorizedFields)
		writeStrings(&b, "Sortable", view.SortableFields)
		writeRelationViews(&b, p.RelationViews(entityType))
		b.WriteString("\n")
	}
	return b.String()
}

func KnowledgeReport(objects []KnowledgeReportObject, options KnowledgeReportOptions) string {
	maxObjects := options.MaxObjects
	if maxObjects <= 0 || maxObjects > len(objects) {
		maxObjects = len(objects)
	}
	var b strings.Builder
	b.WriteString("# KNOWLEDGE_REPORT\n\n")
	b.WriteString(fmt.Sprintf("omitted_objects: %d\n\n", len(objects)-maxObjects))
	for _, object := range objects[:maxObjects] {
		line := fmt.Sprintf("- %s (%s): %s\n", object.ObjectID, object.ObjectType, object.Summary)
		if options.MaxChars > 0 && b.Len()+len(line) > options.MaxChars {
			break
		}
		b.WriteString(line)
	}
	return b.String()
}

func writeQueryFields(b *strings.Builder, title string, fields []QueryField) {
	b.WriteString("- ")
	b.WriteString(title)
	b.WriteString(": ")
	if len(fields) == 0 {
		b.WriteString("none\n")
		return
	}
	values := make([]string, 0, len(fields))
	for _, field := range fields {
		value := field.Name
		if field.VectorIndex != "" {
			value += " (" + field.VectorIndex + ")"
		}
		values = append(values, value)
	}
	sort.Strings(values)
	b.WriteString(strings.Join(values, ", "))
	b.WriteString("\n")
}

func writeStrings(b *strings.Builder, title string, values []string) {
	b.WriteString("- ")
	b.WriteString(title)
	b.WriteString(": ")
	if len(values) == 0 {
		b.WriteString("none\n")
		return
	}
	values = append([]string(nil), values...)
	sort.Strings(values)
	b.WriteString(strings.Join(values, ", "))
	b.WriteString("\n")
}

func writeRelationViews(b *strings.Builder, views []RelationViewDef) {
	b.WriteString("- Relations: ")
	if len(views) == 0 {
		b.WriteString("none\n")
		return
	}
	values := make([]string, 0, len(views))
	for _, view := range views {
		values = append(values, fmt.Sprintf("%s %s->%s (%s)", view.RelationType, view.SourceEntity, view.TargetEntity, view.DerivationMode))
	}
	sort.Strings(values)
	b.WriteString(strings.Join(values, ", "))
	b.WriteString("\n")
}
