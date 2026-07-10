import { computed, reactive, ref } from 'vue'
import type { GraphFormationConfigContract, GraphFormationOperator, GraphFormationSource } from '../api/graphFormation.api'

export type PipelineNodeType = 'source' | 'extract' | 'join' | 'filter' | 'dedup' | 'map' | 'load' | 'target' | 'insert-slot'

export interface PipelineNode {
  id: string
  type: PipelineNodeType
  label: string
  x: number
  y: number
  width: number
  height: number
  config: Record<string, unknown>
}

export interface PipelineEdge {
  from: string
  to: string
  style: 'flow' | 'merge'
}

const NODE_DEFAULTS: Record<PipelineNodeType, { width: number; height: number }> = {
  source: { width: 60, height: 70 },
  extract: { width: 90, height: 50 },
  join: { width: 90, height: 50 },
  filter: { width: 90, height: 50 },
  dedup: { width: 90, height: 50 },
  map: { width: 90, height: 50 },
  load: { width: 90, height: 50 },
  target: { width: 64, height: 64 },
  'insert-slot': { width: 80, height: 44 }
}

export function usePipelineGraph() {
  const nodes = ref<PipelineNode[]>([])
  const edges = ref<PipelineEdge[]>([])
  const selectedNodeId = ref<string | null>(null)
  const installedP2 = ref<'filter' | 'dedup' | null>(null)
  const dragging = reactive<{ nodeId: string | null; offsetX: number; offsetY: number }>({ nodeId: null, offsetX: 0, offsetY: 0 })

  const selectedNode = computed(() => nodes.value.find(n => n.id === selectedNodeId.value) ?? null)

  function buildNewTaskGraph(targetType: 'entity' | 'relation', targetName: string) {
    const baseY = 200
    nodes.value = [
      { id: 'join', type: 'join', label: 'Join', x: 300, y: baseY, ...NODE_DEFAULTS.join, config: {} },
      { id: 'insert-slot', type: 'insert-slot', label: '', x: 440, y: baseY, ...NODE_DEFAULTS['insert-slot'], config: {} },
      { id: 'map', type: 'map', label: 'Map', x: 570, y: baseY, ...NODE_DEFAULTS.map, config: {} },
      { id: 'load', type: 'load', label: 'Load', x: 700, y: baseY, ...NODE_DEFAULTS.load, config: {} },
      { id: 'target', type: 'target', label: targetName, x: 850, y: baseY, ...NODE_DEFAULTS.target, config: { target_type: targetType } }
    ]
    edges.value = [
      { from: 'join', to: 'insert-slot', style: 'flow' },
      { from: 'insert-slot', to: 'map', style: 'flow' },
      { from: 'map', to: 'load', style: 'flow' },
      { from: 'load', to: 'target', style: 'flow' }
    ]
    installedP2.value = null
  }

  function buildFromConfig(config: GraphFormationConfigContract) {
    const baseY = 200
    const newNodes: PipelineNode[] = []
    const newEdges: PipelineEdge[] = []

    let x = 80
    const sourceSpacing = 80

    config.sources.forEach((src: GraphFormationSource, i: number) => {
      const srcId = `source-${src.id}`
      const extractId = `extract-${src.id}`
      const yOff = baseY + (i - (config.sources.length - 1) / 2) * sourceSpacing
      newNodes.push({ id: srcId, type: 'source', label: src.name, x, y: yOff, ...NODE_DEFAULTS.source, config: { ...src } })
      newNodes.push({ id: extractId, type: 'extract', label: 'Extract', x: x + 100, y: yOff, ...NODE_DEFAULTS.extract, config: {} })
      newEdges.push({ from: srcId, to: extractId, style: 'flow' })
      newEdges.push({ from: extractId, to: 'join', style: config.sources.length > 1 ? 'merge' : 'flow' })
    })

    x = 320
    newNodes.push({ id: 'join', type: 'join', label: 'Join', x, y: baseY, ...NODE_DEFAULTS.join, config: { join_keys: config.join_keys } })

    const p2Op = config.operators.find((op: GraphFormationOperator) => op.type === 'filter' || op.type === 'dedup')
    if (p2Op) {
      x += 140
      newNodes.push({ id: p2Op.id, type: p2Op.type as PipelineNodeType, label: p2Op.type === 'filter' ? 'Filter' : 'Dedup', x, y: baseY, ...NODE_DEFAULTS[p2Op.type], config: p2Op.config })
      newEdges.push({ from: 'join', to: p2Op.id, style: 'flow' })
      installedP2.value = p2Op.type as 'filter' | 'dedup'

      x += 140
      newNodes.push({ id: 'map', type: 'map', label: 'Map', x, y: baseY, ...NODE_DEFAULTS.map, config: { field_map: config.field_map } })
      newEdges.push({ from: p2Op.id, to: 'map', style: 'flow' })
    } else {
      newNodes.push({ id: 'insert-slot', type: 'insert-slot', label: '', x: x + 130, y: baseY, ...NODE_DEFAULTS['insert-slot'], config: {} })
      newEdges.push({ from: 'join', to: 'insert-slot', style: 'flow' })

      x += 260
      newNodes.push({ id: 'map', type: 'map', label: 'Map', x, y: baseY, ...NODE_DEFAULTS.map, config: { field_map: config.field_map } })
      newEdges.push({ from: 'insert-slot', to: 'map', style: 'flow' })
      installedP2.value = null
    }

    x += 140
    newNodes.push({ id: 'load', type: 'load', label: 'Load', x, y: baseY, ...NODE_DEFAULTS.load, config: { load_strategy: config.load_strategy } })
    newEdges.push({ from: 'map', to: 'load', style: 'flow' })

    x += 150
    newNodes.push({ id: 'target', type: 'target', label: config.target, x, y: baseY, ...NODE_DEFAULTS.target, config: { target_type: config.target_type } })
    newEdges.push({ from: 'load', to: 'target', style: 'flow' })

    nodes.value = newNodes
    edges.value = newEdges
  }

  function installP2(opType: 'filter' | 'dedup') {
    if (installedP2.value) return

    const slotIdx = nodes.value.findIndex(n => n.id === 'insert-slot')
    if (slotIdx < 0) return

    const slot = nodes.value[slotIdx]!
    const newNode: PipelineNode = {
      id: `p2-${opType}`,
      type: opType,
      label: opType === 'filter' ? 'Filter' : 'Dedup',
      x: slot.x,
      y: slot.y,
      ...NODE_DEFAULTS[opType],
      config: {}
    }

    nodes.value.splice(slotIdx, 1, newNode)
    edges.value = edges.value.map(e => {
      if (e.from === 'insert-slot') return { ...e, from: newNode.id }
      if (e.to === 'insert-slot') return { ...e, to: newNode.id }
      return e
    })
    installedP2.value = opType
  }

  function removeP2() {
    if (!installedP2.value) return

    const p2Id = `p2-${installedP2.value}`
    const p2Idx = nodes.value.findIndex(n => n.id === p2Id)
    if (p2Idx < 0) return

    const p2Node = nodes.value[p2Idx]!
    const slotNode: PipelineNode = {
      id: 'insert-slot',
      type: 'insert-slot',
      label: '',
      x: p2Node.x,
      y: p2Node.y,
      ...NODE_DEFAULTS['insert-slot'],
      config: {}
    }

    nodes.value.splice(p2Idx, 1, slotNode)
    edges.value = edges.value.map(e => {
      if (e.from === p2Id) return { ...e, from: 'insert-slot' }
      if (e.to === p2Id) return { ...e, to: 'insert-slot' }
      return e
    })
    installedP2.value = null
  }

  function addSource(source: { id: string; name: string; type: string; row_count: number }) {
    const srcId = `source-${source.id}`
    const extractId = `extract-${source.id}`

    const existingSources = nodes.value.filter(n => n.type === 'source')
    const yOff = 200 + existingSources.length * 80

    nodes.value.push(
      { id: srcId, type: 'source', label: source.name, x: 80, y: yOff, ...NODE_DEFAULTS.source, config: { ...source } },
      { id: extractId, type: 'extract', label: 'Extract', x: 180, y: yOff, ...NODE_DEFAULTS.extract, config: {} }
    )
    edges.value.push(
      { from: srcId, to: extractId, style: 'flow' },
      { from: extractId, to: 'join', style: 'merge' }
    )
  }

  function selectNode(nodeId: string | null) {
    selectedNodeId.value = nodeId
  }

  function startDrag(nodeId: string, clientX: number, clientY: number, svgRect: DOMRect) {
    const node = nodes.value.find(n => n.id === nodeId)
    if (!node) return
    dragging.nodeId = nodeId
    dragging.offsetX = clientX - svgRect.left - node.x
    dragging.offsetY = clientY - svgRect.top - node.y
  }

  function onDrag(clientX: number, clientY: number, svgRect: DOMRect) {
    if (!dragging.nodeId) return
    const node = nodes.value.find(n => n.id === dragging.nodeId)
    if (!node) return
    node.x = clientX - svgRect.left - dragging.offsetX
    node.y = clientY - svgRect.top - dragging.offsetY
  }

  function endDrag() {
    dragging.nodeId = null
  }

  return {
    nodes,
    edges,
    selectedNodeId,
    selectedNode,
    installedP2,
    buildNewTaskGraph,
    buildFromConfig,
    installP2,
    removeP2,
    addSource,
    selectNode,
    startDrag,
    onDrag,
    endDrag
  }
}
