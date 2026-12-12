import { computed, reactive, ref } from 'vue'
import type {
  OperatorDescriptorContract,
  OperatorPortContract,
  PipelineDefinitionContract,
  PipelineEdgeContract
} from '../api/graphFormation.api'

export interface PipelineNode {
  id: string
  operatorRef: string
  label: string
  kind: OperatorDescriptorContract['kind']
  x: number
  y: number
  width: number
  height: number
  config: Record<string, unknown>
  inputs: OperatorPortContract[]
  outputs: OperatorPortContract[]
  descriptor: OperatorDescriptorContract
}

export interface PipelineEdge extends PipelineEdgeContract {}

export interface ConnectResult {
  ok: boolean
  message: string
}

const NODE_WIDTH = 146
const NODE_HEIGHT = 76

function cloneDefinition(definition: PipelineDefinitionContract): PipelineDefinitionContract {
  return JSON.parse(JSON.stringify(definition)) as PipelineDefinitionContract
}

function typesCompatible(outputType: string, inputType: string) {
  const outputs = outputType.split('|').map(item => item.trim())
  const inputs = inputType.split('|').map(item => item.trim())
  return outputs.some(output => inputs.some(input => output === 'any' || input === 'any' || output === input))
}

function defaultConfig(descriptor: OperatorDescriptorContract) {
  return Object.fromEntries((descriptor.config_fields ?? []).filter(field => field.default !== undefined).map(field => [field.key, field.default]))
}

export function usePipelineGraph() {
  const nodes = ref<PipelineNode[]>([])
  const edges = ref<PipelineEdge[]>([])
  const selectedNodeId = ref<string | null>(null)
  const selectedEdgeId = ref<string | null>(null)
  const dirty = ref(false)
  const dragging = reactive<{ nodeId: string | null; offsetX: number; offsetY: number; moved: boolean }>({ nodeId: null, offsetX: 0, offsetY: 0, moved: false })
  let nodeSequence = 0

  const selectedNode = computed(() => nodes.value.find(node => node.id === selectedNodeId.value) ?? null)

  function buildFromDefinition(definition: PipelineDefinitionContract, registry: OperatorDescriptorContract[]) {
    const byRef = new Map(registry.map(operator => [operator.ref, operator]))
    nodes.value = definition.spec.nodes.map(node => {
      const descriptor = byRef.get(node.operator_ref) ?? {
        ref: node.operator_ref,
        name: node.operator_ref,
        kind: 'transform' as const,
        category: '未解析',
        description: '当前 Registry 未解析这个算子引用。',
        implementation: '',
        schema_ref: '',
        inputs: [],
        outputs: [],
        config_fields: []
      }
      return {
        id: node.id,
        operatorRef: node.operator_ref,
        label: descriptor.name,
        kind: descriptor.kind,
        x: node.position.x,
        y: node.position.y,
        width: NODE_WIDTH,
        height: NODE_HEIGHT,
        config: { ...node.config },
        inputs: descriptor.inputs,
        outputs: descriptor.outputs,
        descriptor
      }
    })
    edges.value = definition.spec.edges.map(edge => ({ ...edge, from: { ...edge.from }, to: { ...edge.to } }))
    selectedNodeId.value = null
    selectedEdgeId.value = null
    dirty.value = false
    nodeSequence = nodes.value.length
  }

	function createBlankDefinition(targetKind: 'entity' | 'relation', targetRef: string, profile: 'structured' | 'document' = 'structured', targetDomain = '', modelVersion = ''): PipelineDefinitionContract {
    return {
      api_version: 'cognitive.pipeline/v1',
      kind: 'PipelineDefinition',
      metadata: { id: 'pipeline://draft/new', name: '未命名知识管线', revision: 0, status: 'draft' },
	  spec: { profile, target: { kind: targetKind, ref: targetRef, domain: targetDomain || undefined, model_version: modelVersion || undefined }, nodes: [], edges: [] }
    }
  }

  function toDefinition(base: PipelineDefinitionContract): PipelineDefinitionContract {
    const definition = cloneDefinition(base)
    definition.spec.nodes = nodes.value.map(node => ({
      id: node.id,
      operator_ref: node.operatorRef,
      config: { ...node.config },
      position: { x: Math.round(node.x), y: Math.round(node.y) }
    }))
    definition.spec.edges = edges.value.map(edge => ({ ...edge, from: { ...edge.from }, to: { ...edge.to } }))
    definition.metadata.status = 'draft'
    return definition
  }

  function addOperator(descriptor: OperatorDescriptorContract, position?: { x: number; y: number }) {
    nodeSequence += 1
    const idBase = descriptor.ref.split('@')[0]?.replaceAll('.', '-') || 'operator'
    let id = `${idBase}-${nodeSequence}`
    while (nodes.value.some(node => node.id === id)) {
      nodeSequence += 1
      id = `${idBase}-${nodeSequence}`
    }
    const index = nodes.value.length
    const node: PipelineNode = {
      id,
      operatorRef: descriptor.ref,
      label: descriptor.name,
      kind: descriptor.kind,
      x: position?.x ?? 120 + (index % 4) * 210,
      y: position?.y ?? 120 + Math.floor(index / 4) * 130,
      width: NODE_WIDTH,
      height: NODE_HEIGHT,
      config: defaultConfig(descriptor),
      inputs: descriptor.inputs,
      outputs: descriptor.outputs,
      descriptor
    }
    nodes.value.push(node)
    selectedNodeId.value = node.id
    selectedEdgeId.value = null
    dirty.value = true
    return node
  }

  function duplicateNode(nodeId: string) {
    const source = nodes.value.find(node => node.id === nodeId)
    if (!source) return null
    const duplicate = addOperator(source.descriptor, {
      x: Math.min(1000 - source.width / 2, source.x + 36),
      y: Math.min(560 - source.height / 2, source.y + 36)
    })
    duplicate.label = source.label
    duplicate.config = JSON.parse(JSON.stringify(source.config)) as Record<string, unknown>
    return duplicate
  }

  function removeNode(nodeId: string) {
    const before = nodes.value.length
    nodes.value = nodes.value.filter(node => node.id !== nodeId)
    if (nodes.value.length === before) return
    edges.value = edges.value.filter(edge => edge.from.node !== nodeId && edge.to.node !== nodeId)
    if (selectedNodeId.value === nodeId) selectedNodeId.value = null
    dirty.value = true
  }

  function updateNodeConfig(nodeId: string, config: Record<string, unknown>) {
    const node = nodes.value.find(item => item.id === nodeId)
    if (!node) return
    node.config = { ...config }
    dirty.value = true
  }

  function connect(fromNode: string, fromPort: string, toNode: string, toPort: string): ConnectResult {
    if (fromNode === toNode) return { ok: false, message: '节点不能连接自身' }
    const source = nodes.value.find(node => node.id === fromNode)
    const target = nodes.value.find(node => node.id === toNode)
    if (!source || !target) return { ok: false, message: '连接节点不存在' }
    const output = source.outputs.find(port => port.name === fromPort)
    const input = target.inputs.find(port => port.name === toPort)
    if (!output || !input) return { ok: false, message: '端口不存在' }
    if (!typesCompatible(output.type, input.type)) return { ok: false, message: `端口不兼容：${output.type} → ${input.type}` }
    if (edges.value.some(edge => edge.from.node === fromNode && edge.from.port === fromPort && edge.to.node === toNode && edge.to.port === toPort)) {
      return { ok: false, message: '这条连线已经存在' }
    }
    if (!input.multiple && edges.value.some(edge => edge.to.node === toNode && edge.to.port === toPort)) {
      return { ok: false, message: `输入端口 ${toPort} 只允许一条连线` }
    }
    const id = `edge-${fromNode}-${fromPort}-${toNode}-${toPort}`
    edges.value.push({ id, from: { node: fromNode, port: fromPort }, to: { node: toNode, port: toPort } })
    selectedEdgeId.value = id
    dirty.value = true
    return { ok: true, message: '连线已加入当前草稿' }
  }

  function removeEdge(edgeId: string) {
    const before = edges.value.length
    edges.value = edges.value.filter(edge => edge.id !== edgeId)
    if (edges.value.length !== before) {
      if (selectedEdgeId.value === edgeId) selectedEdgeId.value = null
      dirty.value = true
    }
  }

  function selectNode(nodeId: string | null) {
    selectedNodeId.value = nodeId
    if (nodeId) selectedEdgeId.value = null
  }

  function selectEdge(edgeId: string | null) {
    selectedEdgeId.value = edgeId
    if (edgeId) selectedNodeId.value = null
  }

  function clearSelection() {
    selectedNodeId.value = null
    selectedEdgeId.value = null
  }

  function startDrag(nodeId: string, clientX: number, clientY: number, svgRect: DOMRect) {
    const node = nodes.value.find(item => item.id === nodeId)
    if (!node) return
    const scaleX = 1000 / svgRect.width
    const scaleY = 560 / svgRect.height
    dragging.nodeId = nodeId
    dragging.offsetX = (clientX - svgRect.left) * scaleX - node.x
    dragging.offsetY = (clientY - svgRect.top) * scaleY - node.y
    dragging.moved = false
  }

  function onDrag(clientX: number, clientY: number, svgRect: DOMRect) {
    if (!dragging.nodeId) return
    const node = nodes.value.find(item => item.id === dragging.nodeId)
    if (!node) return
    const scaleX = 1000 / svgRect.width
    const scaleY = 560 / svgRect.height
    const nextX = Math.max(node.width / 2, Math.min(1000 - node.width / 2, (clientX - svgRect.left) * scaleX - dragging.offsetX))
    const nextY = Math.max(node.height / 2 + 20, Math.min(560 - node.height / 2, (clientY - svgRect.top) * scaleY - dragging.offsetY))
    if (Math.abs(nextX - node.x) > 1 || Math.abs(nextY - node.y) > 1) dragging.moved = true
    node.x = nextX
    node.y = nextY
  }

  function endDrag() {
    if (dragging.moved) dirty.value = true
    dragging.nodeId = null
    dragging.moved = false
  }

  function markSaved(definition: PipelineDefinitionContract, registry: OperatorDescriptorContract[]) {
    buildFromDefinition(definition, registry)
  }

  return {
    nodes,
    edges,
    dirty,
    selectedNodeId,
    selectedEdgeId,
    selectedNode,
    buildFromDefinition,
    createBlankDefinition,
    toDefinition,
    addOperator,
    duplicateNode,
    removeNode,
    updateNodeConfig,
    connect,
    removeEdge,
    selectNode,
    selectEdge,
    clearSelection,
    startDrag,
    onDrag,
    endDrag,
    markSaved
  }
}
