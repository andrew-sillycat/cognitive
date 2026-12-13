import type { InstanceGraphContract, InstanceGraphNode, InstanceGraphNodeRelation as Edge } from '../types'

// The type list and the graph can come from separate reads. Never join on a bare business ID.
export function withVisibleRelations(rows: InstanceGraphNode[], graph: InstanceGraphContract, allowed: Set<string>) {
  const byId = new Map<string, InstanceGraphNode | null>()
  for (const node of graph.nodes) {
    if (node.type !== 'inst') continue
    byId.set(node.id, byId.has(node.id) ? null : node)
  }
  const edges = new Map<string, Edge[]>()
  function add(id: string, other: string, direction: Edge['direction'], name: string) {
    const target = byId.get(other)
    if (!target?.instance_id || !target.entity_type_key || !allowed.has(target.entity_type_key)) return
    const list = edges.get(id) || []
    list.push({ direction, name, target: target.label, targetId: target.instance_id, targetType: target.entity_type_key })
    edges.set(id, list)
  }
  for (const link of graph.links || []) {
    if (link.kind !== 'relation') continue
    if (link.source === link.target) {
      const node = byId.get(link.source)
      if (node) {
        const list = edges.get(link.source) || []
        list.push({ direction: 'outgoing', name: link.label || '关联', target: node.label })
        edges.set(link.source, list)
      }
      continue
    }
    add(link.source, link.target, 'outgoing', link.label || '关联')
    add(link.target, link.source, 'incoming', link.label || '关联')
  }
  return rows.map(node => {
    const source = byId.get(node.id)
    if (!source || source.entity_type_key !== node.entity_type_key || source.instance_id !== node.instance_id || !allowed.has(source.entity_type_key || '')) return node
    return { ...node, relations: edges.get(node.id) ?? node.relations }
  })
}
