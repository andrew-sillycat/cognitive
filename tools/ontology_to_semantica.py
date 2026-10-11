#!/usr/bin/env python3
"""
Cognitive Ontology → Semantica Converter

将 cognitive 项目的 YAML 本体转换为 Semantica 兼容的 OWL/RDF 格式。

转换映射：
- entities/*.yaml → OWL Classes + Data Properties
- relations.yaml → OWL Object Properties
- logic.yaml → SHACL Constraints + Rules
- actions.yaml → Capabilities (自定义 namespace)
- provenance.yaml → W3C PROV-O

输出：
- ontology.ttl (Turtle format)
- shacl_constraints.ttl
- provenance.ttl
"""

import os
import sys
import yaml
from pathlib import Path
from typing import Dict, List, Any, Optional
from dataclasses import dataclass, field
from rdflib import Graph, Namespace, RDF, RDFS, OWL, XSD, Literal, URIRef
from rdflib.namespace import SKOS, DCTERMS

# Semantica namespaces
PROV = Namespace("http://www.w3.org/ns/prov#")
SHACL = Namespace("http://www.w3.org/ns/shacl#")
COGNITIVE = Namespace("https://cognitive.ai/ontology/")
CAPABILITY = Namespace("https://cognitive.ai/capability/")


@dataclass
class ConversionContext:
    """转换上下文，跟踪命名空间和 URI 映射"""
    base_uri: str = "https://cognitive.ai/ontology/"
    model_pack: str = "futian-oa-drafting-v0.2"
    entities: Dict[str, Any] = field(default_factory=dict)
    relations: Dict[str, Any] = field(default_factory=dict)
    logic: List[Dict[str, Any]] = field(default_factory=list)
    actions: List[Dict[str, Any]] = field(default_factory=list)
    provenance: List[Dict[str, Any]] = field(default_factory=list)

    # RDF graphs
    ontology_graph: Graph = field(default_factory=Graph)
    shacl_graph: Graph = field(default_factory=Graph)
    prov_graph: Graph = field(default_factory=Graph)


class OntologyLoader:
    """加载 cognitive YAML 本体文件"""

    def __init__(self, model_pack_dir: Path):
        self.model_pack_dir = model_pack_dir
        self.ontology_dir = model_pack_dir / "ontology"

    def load_all(self, ctx: ConversionContext):
        """加载所有本体文件"""
        print(f"📂 Loading ontology from {self.ontology_dir}")

        # Load entities
        for entity_file in self.ontology_dir.glob("entities-*.yaml"):
            print(f"  📄 {entity_file.name}")
            with open(entity_file, 'r', encoding='utf-8') as f:
                data = yaml.safe_load(f)
                if data and 'entities' in data:
                    ctx.entities.update(data['entities'])

        # Load relations
        rel_file = self.ontology_dir / "relations.yaml"
        if rel_file.exists():
            print(f"  📄 relations.yaml")
            with open(rel_file, 'r', encoding='utf-8') as f:
                data = yaml.safe_load(f)
                if data and 'relations' in data:
                    ctx.relations = data['relations']

        # Load logic
        logic_file = self.ontology_dir / "logic.yaml"
        if logic_file.exists():
            print(f"  📄 logic.yaml")
            with open(logic_file, 'r', encoding='utf-8') as f:
                data = yaml.safe_load(f)
                if data and 'logic' in data:
                    ctx.logic = data['logic']

        # Load actions
        actions_file = self.ontology_dir / "actions.yaml"
        if actions_file.exists():
            print(f"  📄 actions.yaml")
            with open(actions_file, 'r', encoding='utf-8') as f:
                data = yaml.safe_load(f)
                if data and 'actions' in data:
                    ctx.actions = data['actions']

        # Load provenance
        prov_file = self.ontology_dir / "provenance.yaml"
        if prov_file.exists():
            print(f"  📄 provenance.yaml")
            with open(prov_file, 'r', encoding='utf-8') as f:
                data = yaml.safe_load(f)
                if data and 'provenance' in data:
                    ctx.provenance = data['provenance']

        print(f"✅ Loaded: {len(ctx.entities)} entities, {len(ctx.relations)} relations, "
              f"{len(ctx.logic)} logic rules, {len(ctx.actions)} actions")


class EntityConverter:
    """将 entities 转换为 OWL Classes + Properties"""

    def __init__(self, ctx: ConversionContext):
        self.ctx = ctx
        self.g = ctx.ontology_graph

    def convert_all(self):
        """转换所有实体"""
        print(f"\n🔄 Converting {len(self.ctx.entities)} entities to OWL classes")
        for entity_name, entity_def in self.ctx.entities.items():
            self._convert_entity(entity_name, entity_def)

    def _convert_entity(self, name: str, defn: Dict[str, Any]):
        """转换单个实体为 OWL Class"""
        class_uri = COGNITIVE[name]

        # Create OWL Class
        self.g.add((class_uri, RDF.type, OWL.Class))
        self.g.add((class_uri, RDFS.label, Literal(defn.get('alias', name), lang='zh')))

        if 'natural_language_definition' in defn:
            self.g.add((class_uri, RDFS.comment, Literal(defn['natural_language_definition'], lang='zh')))

        if 'description' in defn:
            self.g.add((class_uri, DCTERMS.description, Literal(defn['description'], lang='zh')))

        # cognitive_domain as SKOS concept
        if 'cognitive_domain' in defn:
            domain_uri = COGNITIVE[f"domain/{defn['cognitive_domain']}"]
            self.g.add((class_uri, DCTERMS.subject, domain_uri))

        # Convert properties to data/object properties
        if 'properties' in defn:
            for prop_name, prop_def in defn['properties'].items():
                self._convert_property(class_uri, name, prop_name, prop_def)

    def _convert_property(self, class_uri, entity_name, prop_name, prop_def):
        """转换属性为 OWL Property"""
        prop_uri = COGNITIVE[f"{entity_name}.{prop_name}"]
        prop_type = prop_def.get('type', 'string')

        # Determine if object or data property
        if prop_type in ['string', 'text', 'integer', 'number', 'boolean', 'date', 'datetime']:
            self.g.add((prop_uri, RDF.type, OWL.DatatypeProperty))
            xsd_type = self._map_to_xsd(prop_type)
            self.g.add((prop_uri, RDFS.range, xsd_type))
        elif prop_type == 'list':
            self.g.add((prop_uri, RDF.type, OWL.DatatypeProperty))
            self.g.add((prop_uri, RDFS.range, RDF.List))
        else:
            # 未知类型，默认 string
            self.g.add((prop_uri, RDF.type, OWL.DatatypeProperty))
            self.g.add((prop_uri, RDFS.range, XSD.string))

        self.g.add((prop_uri, RDFS.domain, class_uri))
        self.g.add((prop_uri, RDFS.label, Literal(prop_name, lang='en')))

        if 'description' in prop_def:
            self.g.add((prop_uri, RDFS.comment, Literal(prop_def['description'], lang='zh')))

    def _map_to_xsd(self, cognitive_type: str) -> URIRef:
        """映射 cognitive 类型到 XSD 类型"""
        mapping = {
            'string': XSD.string,
            'text': XSD.string,
            'integer': XSD.integer,
            'number': XSD.decimal,
            'boolean': XSD.boolean,
            'date': XSD.date,
            'datetime': XSD.dateTime,
        }
        return mapping.get(cognitive_type, XSD.string)


class RelationConverter:
    """将 relations 转换为 OWL ObjectProperties"""

    def __init__(self, ctx: ConversionContext):
        self.ctx = ctx
        self.g = ctx.ontology_graph

    def convert_all(self):
        """转换所有关系"""
        print(f"\n🔗 Converting {len(self.ctx.relations)} relations to OWL object properties")
        for rel_name, rel_def in self.ctx.relations.items():
            self._convert_relation(rel_name, rel_def)

    def _convert_relation(self, name: str, defn: Dict[str, Any]):
        """转换单个关系为 ObjectProperty"""
        prop_uri = COGNITIVE[name]

        self.g.add((prop_uri, RDF.type, OWL.ObjectProperty))
        self.g.add((prop_uri, RDFS.label, Literal(defn.get('alias', name), lang='zh')))

        # Domain and Range from source/target entities
        if 'source_entity' in defn:
            source_uri = COGNITIVE[defn['source_entity']]
            self.g.add((prop_uri, RDFS.domain, source_uri))

        if 'target_entity' in defn:
            target_uri = COGNITIVE[defn['target_entity']]
            self.g.add((prop_uri, RDFS.range, target_uri))

        if 'description' in defn:
            self.g.add((prop_uri, RDFS.comment, Literal(defn['description'], lang='zh')))

        # Cardinality annotations
        if 'cardinality' in defn:
            card = defn['cardinality']
            self.g.add((prop_uri, COGNITIVE.cardinality, Literal(card)))


class LogicConverter:
    """将 logic rules 转换为 SHACL Constraints"""

    def __init__(self, ctx: ConversionContext):
        self.ctx = ctx
        self.g = ctx.shacl_graph

    def convert_all(self):
        """转换所有逻辑规则"""
        print(f"\n⚙️  Converting {len(self.ctx.logic)} logic rules to SHACL")
        for rule in self.ctx.logic:
            self._convert_rule(rule)

    def _convert_rule(self, rule: Dict[str, Any]):
        """转换单个规则为 SHACL Shape"""
        rule_id = rule['id']
        shape_uri = COGNITIVE[f"shape/{rule_id}"]

        self.g.add((shape_uri, RDF.type, SHACL.NodeShape))
        self.g.add((shape_uri, RDFS.label, Literal(rule.get('name', rule_id), lang='zh')))
        self.g.add((shape_uri, RDFS.comment, Literal(rule.get('description', ''), lang='zh')))

        # Target class from applies_to
        if 'applies_to' in rule:
            target_class = COGNITIVE[rule['applies_to']]
            self.g.add((shape_uri, SHACL.targetClass, target_class))

        # Severity based on strength
        strength = rule.get('strength', 'soft')
        severity = SHACL.Violation if strength == 'hard' else SHACL.Warning
        self.g.add((shape_uri, SHACL.severity, severity))

        # Priority
        if 'priority' in rule:
            self.g.add((shape_uri, COGNITIVE.priority, Literal(rule['priority'])))

        # Condition as SPARQL constraint (simplified)
        if 'condition' in rule:
            # 这里简化处理，实际需要完整的条件转 SPARQL
            condition_str = str(rule['condition'])
            self.g.add((shape_uri, SHACL.message, Literal(f"Rule: {rule_id}", lang='en')))


class ProvenanceConverter:
    """将 provenance 转换为 W3C PROV-O"""

    def __init__(self, ctx: ConversionContext):
        self.ctx = ctx
        self.g = ctx.prov_graph

    def convert_all(self):
        """转换所有溯源记录"""
        print(f"\n📜 Converting {len(self.ctx.provenance)} provenance entries to PROV-O")
        for prov_entry in self.ctx.provenance:
            self._convert_provenance(prov_entry)

    def _convert_provenance(self, entry: Dict[str, Any]):
        """转换单个溯源记录"""
        ref = entry.get('ref', '')
        entity_uri = COGNITIVE[f"prov/{ref}"]

        self.g.add((entity_uri, RDF.type, PROV.Entity))

        if 'rule_id' in entry:
            rule_uri = COGNITIVE[f"shape/{entry['rule_id']}"]
            self.g.add((entity_uri, PROV.wasDerivedFrom, rule_uri))

        if 'source_files' in entry:
            for source_file in entry['source_files']:
                source_uri = COGNITIVE[f"source/{source_file}"]
                self.g.add((source_uri, RDF.type, PROV.Entity))
                self.g.add((entity_uri, PROV.hadPrimarySource, source_uri))

        if 'universality' in entry:
            self.g.add((entity_uri, COGNITIVE.universality, Literal(entry['universality'], lang='zh')))

        if 'variant_note' in entry:
            self.g.add((entity_uri, RDFS.comment, Literal(entry['variant_note'], lang='zh')))


def init_namespaces(ctx: ConversionContext):
    """初始化 RDF namespace bindings"""
    for g in [ctx.ontology_graph, ctx.shacl_graph, ctx.prov_graph]:
        g.bind('cognitive', COGNITIVE)
        g.bind('capability', CAPABILITY)
        g.bind('owl', OWL)
        g.bind('rdfs', RDFS)
        g.bind('xsd', XSD)
        g.bind('skos', SKOS)
        g.bind('dcterms', DCTERMS)
        g.bind('prov', PROV)
        g.bind('sh', SHACL)


def main():
    """主转换流程"""
    print("=" * 60)
    print("Cognitive Ontology → Semantica Converter")
    print("=" * 60)

    # 路径设置
    project_root = Path(__file__).parent.parent
    model_pack_dir = project_root / "model_packs" / "futian-oa-drafting-v0.2"
    output_dir = project_root / "output" / "semantica"
    output_dir.mkdir(parents=True, exist_ok=True)

    # 初始化上下文
    ctx = ConversionContext(
        model_pack=model_pack_dir.name,
        ontology_graph=Graph(),
        shacl_graph=Graph(),
        prov_graph=Graph()
    )
    init_namespaces(ctx)

    # 加载 YAML 本体
    loader = OntologyLoader(model_pack_dir)
    loader.load_all(ctx)

    # 转换各个组件
    EntityConverter(ctx).convert_all()
    RelationConverter(ctx).convert_all()
    LogicConverter(ctx).convert_all()
    ProvenanceConverter(ctx).convert_all()

    # 序列化输出
    print(f"\n💾 Saving to {output_dir}")
    ontology_file = output_dir / "ontology.ttl"
    shacl_file = output_dir / "shacl_constraints.ttl"
    prov_file = output_dir / "provenance.ttl"

    ctx.ontology_graph.serialize(destination=str(ontology_file), format='turtle')
    print(f"  ✅ {ontology_file.name} ({len(ctx.ontology_graph)} triples)")

    ctx.shacl_graph.serialize(destination=str(shacl_file), format='turtle')
    print(f"  ✅ {shacl_file.name} ({len(ctx.shacl_graph)} triples)")

    ctx.prov_graph.serialize(destination=str(prov_file), format='turtle')
    print(f"  ✅ {prov_file.name} ({len(ctx.prov_graph)} triples)")

    print(f"\n✨ Conversion complete!")
    print(f"\n📋 Next steps:")
    print(f"  1. cd /Users/andredw/workspace/semantica")
    print(f"  2. python -c \"from semantica.ontology import ingest_ontology; "
          f"data = ingest_ontology('{ontology_file}'); print(data)\"")
    print(f"  3. Explore in Semantica Knowledge Explorer")


if __name__ == '__main__':
    main()

