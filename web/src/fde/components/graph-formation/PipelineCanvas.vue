<template>
  <div
    ref="boardRef"
    :class="['pipeline-board', { 'is-empty': !nodes.length, 'is-drop-target': isDragOver }]"
    @dragenter.prevent="onDragEnter"
    @dragleave="onDragLeave"
    @dragover.prevent="onDragOver"
    @drop="onDrop">
    <svg
      ref="svgRef"
      class="pipeline-svg"
      viewBox="0 0 1000 560"
      preserveAspectRatio="xMidYMid meet"
      @pointermove="handlePointerMove"
      @pointerup="handlePointerUp">
      <defs>
        <pattern id="pipeline-grid" width="24" height="24" patternUnits="userSpaceOnUse">
          <path d="M24 0H0V24" class="grid-line" />
        </pattern>
        <marker id="arrow-flow" markerWidth="8" markerHeight="6" refX="8" refY="3" orient="auto">
          <path d="M0,0 L8,3 L0,6" fill="var(--graph)" />
        </marker>
      </defs>
      <rect width="1000" height="560" fill="url(#pipeline-grid)" />
      <rect width="1000" height="560" class="canvas-hit" @click="$emit('clear-selection')" />

      <g class="edges-layer">
        <g
          v-for="edge in edges"
          :key="edge.id"
          :class="['edge-group', { selected: selectedEdgeId === edge.id }]"
          @click.stop="$emit('select-edge', edge.id)">
          <path :d="edgePath(edge)" class="edge-hit" />
          <path :d="edgePath(edge)" class="edge-flow" marker-end="url(#arrow-flow)" />
        </g>
      </g>

      <g
        v-for="node in nodes"
        :key="node.id"
        :class="['node-group', node.kind, { selected: selectedNodeId === node.id }]">
        <rect
          :x="node.x - node.width / 2"
          :y="node.y - node.height / 2"
          :width="node.width"
          :height="node.height"
          rx="10"
          class="node-card"
          @pointerdown.stop="handlePointerDown($event, node)"
          @click.stop="$emit('select-node', node.id)" />
        <text :x="node.x - node.width / 2 + 12" :y="node.y - 10" class="node-kind">{{ kindLabel(node.kind) }}</text>
        <text :x="node.x - node.width / 2 + 12" :y="node.y + 10" class="node-label">{{ node.label }}</text>
        <text :x="node.x - node.width / 2 + 12" :y="node.y + 29" class="node-ref">{{ node.operatorRef }}</text>

        <g v-for="(port, index) in node.inputs" :key="`in-${port.name}`" class="port-group input-port" @click.stop="$emit('input-port', node.id, port.name)">
          <circle :cx="node.x - node.width / 2" :cy="portY(node, index, node.inputs.length)" r="6" class="port-dot" />
          <text :x="node.x - node.width / 2 + 10" :y="portY(node, index, node.inputs.length) + 3" class="port-label">{{ port.name }}</text>
        </g>
        <g v-for="(port, index) in node.outputs" :key="`out-${port.name}`" class="port-group output-port" @click.stop="$emit('output-port', node.id, port.name)">
          <circle
            :cx="node.x + node.width / 2"
            :cy="portY(node, index, node.outputs.length)"
            r="6"
            :class="['port-dot', { active: connectionSource?.node === node.id && connectionSource?.port === port.name }]" />
          <text :x="node.x + node.width / 2 - 10" :y="portY(node, index, node.outputs.length) + 3" class="port-label output-label">{{ port.name }}</text>
        </g>
      </g>

      <g v-if="!nodes.length" class="empty-copy">
        <text x="500" y="260" class="empty-title">从算子库拖入第一个算子</text>
        <text x="500" y="284" class="empty-sub">所有节点、端口、配置与布局都会保存进 PipelineDefinition</text>
      </g>
    </svg>
    <div v-if="isDragOver" class="drop-feedback" aria-live="polite">
      <strong>放到这里创建算子</strong>
      <span>节点会落在当前指针位置，随后可移动、连线和编辑</span>
    </div>
    <div v-if="connectionSource" class="connection-hint">
      已选择输出 {{ connectionSource.node }}.{{ connectionSource.port }}，点击目标输入端口完成连接
      <button type="button" @click="$emit('cancel-connection')">取消</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import type { PipelineEdge, PipelineNode } from '../../composables/usePipelineGraph'

const props = defineProps<{
  nodes: PipelineNode[]
  edges: PipelineEdge[]
  selectedNodeId: string | null
  selectedEdgeId: string | null
  connectionSource: { node: string; port: string } | null
}>()

const emit = defineEmits<{
  (e: 'select-node', nodeId: string): void
  (e: 'start-drag', nodeId: string, clientX: number, clientY: number): void
  (e: 'drag', clientX: number, clientY: number): void
  (e: 'end-drag'): void
  (e: 'drop-operator', operatorRef: string, x: number, y: number): void
  (e: 'output-port', nodeId: string, port: string): void
  (e: 'input-port', nodeId: string, port: string): void
  (e: 'select-edge', edgeId: string): void
  (e: 'clear-selection'): void
  (e: 'cancel-connection'): void
}>()

const svgRef = ref<SVGSVGElement | null>(null)
const boardRef = ref<HTMLDivElement | null>(null)
const isDragOver = ref(false)

function portY(node: PipelineNode, index: number, count: number) {
  return node.y + (index - (count - 1) / 2) * 18
}

function endpoint(nodeId: string, portName: string, output: boolean) {
  const node = props.nodes.find(item => item.id === nodeId)
  if (!node) return { x: 0, y: 0 }
  const ports = output ? node.outputs : node.inputs
  const index = Math.max(0, ports.findIndex(port => port.name === portName))
  return { x: node.x + (output ? node.width / 2 : -node.width / 2), y: portY(node, index, ports.length) }
}

function edgePath(edge: PipelineEdge) {
  const start = endpoint(edge.from.node, edge.from.port, true)
  const end = endpoint(edge.to.node, edge.to.port, false)
  const bend = Math.max(44, Math.abs(end.x - start.x) * 0.42)
  return `M${start.x},${start.y} C${start.x + bend},${start.y} ${end.x - bend},${end.y} ${end.x},${end.y}`
}

function kindLabel(kind: PipelineNode['kind']) {
  return ({ source: 'SOURCE', transform: 'TRANSFORM', mapping: 'KOS MAPPING', gate: 'QUALITY GATE', sink: 'WRITE SINK', quarantine: 'QUARANTINE' })[kind]
}

function handlePointerDown(event: PointerEvent, node: PipelineNode) {
  svgRef.value?.setPointerCapture(event.pointerId)
  emit('start-drag', node.id, event.clientX, event.clientY)
}

function handlePointerMove(event: PointerEvent) {
  emit('drag', event.clientX, event.clientY)
}

function handlePointerUp(event: PointerEvent) {
  if (svgRef.value?.hasPointerCapture(event.pointerId)) svgRef.value.releasePointerCapture(event.pointerId)
  emit('end-drag')
}

function onDragOver(event: DragEvent) {
  if (!event.dataTransfer?.types.includes('application/x-cognitive-operator')) return
  event.dataTransfer.dropEffect = 'copy'
  isDragOver.value = true
}

function onDragEnter(event: DragEvent) {
  if (event.dataTransfer?.types.includes('application/x-cognitive-operator')) isDragOver.value = true
}

function onDragLeave(event: DragEvent) {
  const next = event.relatedTarget as globalThis.Node | null
  if (!next || !boardRef.value?.contains(next)) isDragOver.value = false
}

function onDrop(event: DragEvent) {
  isDragOver.value = false
  const operatorRef = event.dataTransfer?.getData('application/x-cognitive-operator')
  const svg = svgRef.value
  if (!operatorRef || !svg) return
  const rect = svg.getBoundingClientRect()
  const x = ((event.clientX - rect.left) / rect.width) * 1000
  const y = ((event.clientY - rect.top) / rect.height) * 560
  emit('drop-operator', operatorRef, x, y)
}

defineExpose({ svgRef, boardRef })
</script>

<style lang="scss" scoped>
.pipeline-board {
  position: relative;
  min-height: 520px;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: #fbfaf7;
  transition: border-color 0.14s ease, box-shadow 0.14s ease, background 0.14s ease;
}

.pipeline-board.is-drop-target {
  border-color: var(--graph);
  background: #FFFFFF;
  box-shadow: inset 0 0 0 2px rgba(181, 122, 78, 0.12);
}

.pipeline-svg {
  display: block;
  width: 100%;
  min-width: 760px;
  height: clamp(520px, 66vh, 760px);
  touch-action: none;
}

.grid-line {
  fill: none;
  stroke: rgba(137, 120, 104, 0.1);
  stroke-width: 1;
}

.canvas-hit { fill: transparent; }

.edge-group { cursor: pointer; }
.edge-hit { fill: none; stroke: transparent; stroke-width: 14; }
.edge-flow { fill: none; stroke: var(--graph); stroke-width: 1.5; opacity: 0.72; pointer-events: none; }
.edge-group:hover .edge-flow { stroke-width: 2.4; opacity: 1; }
.edge-group.selected .edge-flow { stroke: var(--danger); stroke-width: 2.6; opacity: 1; }

.node-card {
  fill: var(--panel);
  stroke: var(--line);
  stroke-width: 1.4;
  filter: drop-shadow(0 5px 10px rgba(55, 43, 35, 0.08));
  cursor: grab;
}
.node-card:active { cursor: grabbing; }
.node-group.source .node-card { stroke: #667d93; }
.node-group.mapping .node-card { stroke: var(--graph); }
.node-group.gate .node-card { stroke: #a97938; }
.node-group.sink .node-card { stroke: var(--good); }
.node-group.quarantine .node-card { stroke: var(--danger); fill: #fffafa; }
.node-group.selected .node-card { stroke-width: 2.8; }

.node-kind { fill: var(--faint); font-size: 8px; font-weight: 800; letter-spacing: 0.1em; pointer-events: none; }
.node-label { fill: var(--ink); font-size: 13px; font-weight: 800; pointer-events: none; }
.node-ref { fill: var(--faint); font-size: 8px; font-family: 'SF Mono', Menlo, monospace; pointer-events: none; }

.port-group { cursor: crosshair; }
.port-dot { fill: var(--panel); stroke: var(--graph); stroke-width: 1.6; transition: r 0.12s, fill 0.12s; }
.port-group:hover .port-dot, .port-dot.active { r: 8; fill: var(--graph); }
.port-label { fill: var(--muted); font-size: 7px; pointer-events: none; }
.output-label { text-anchor: end; }

.empty-copy { text-anchor: middle; pointer-events: none; }
.empty-title { fill: var(--ink); font-size: 17px; font-family: system-ui, sans-serif; font-weight: 700; }
.empty-sub { fill: var(--faint); font-size: 10px; }

.drop-feedback {
  position: absolute;
  inset: 16px;
  z-index: 4;
  display: grid;
  align-content: center;
  justify-items: center;
  border: 1px dashed rgba(181, 122, 78, 0.72);
  border-radius: 10px;
  background: rgba(255, 250, 244, 0.86);
  color: var(--graph);
  pointer-events: none;

  strong { font-size: 13px; }
  span { margin-top: 5px; color: var(--muted); font-size: 9px; }
}

.connection-hint {
  position: absolute;
  left: 50%;
  bottom: 16px;
  display: flex;
  align-items: center;
  gap: 10px;
  transform: translateX(-50%);
  border: 1px solid rgba(181, 122, 78, 0.38);
  border-radius: 8px;
  padding: 8px 12px;
  background: rgba(255, 252, 247, 0.96);
  box-shadow: 0 8px 22px rgba(69, 52, 39, 0.14);
  color: var(--muted);
  font-size: 10px;
  white-space: nowrap;

  button { border: 0; background: none; color: var(--graph); font-weight: 800; cursor: pointer; }
}
</style>
