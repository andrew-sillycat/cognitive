<template>
  <div
    ref="boardRef"
    class="pipeline-board"
    @dragover.prevent="onDragOver"
    @drop="onDrop">
    <svg
      ref="svgRef"
      class="pipeline-svg"
      viewBox="0 0 1000 480"
      preserveAspectRatio="xMidYMid meet"
      @pointermove="handlePointerMove"
      @pointerup="handlePointerUp">
      <defs>
        <marker id="arrow-flow" markerWidth="8" markerHeight="6" refX="8" refY="3" orient="auto">
          <path d="M0,0 L8,3 L0,6" fill="var(--graph)" />
        </marker>
        <marker id="arrow-merge" markerWidth="8" markerHeight="6" refX="8" refY="3" orient="auto">
          <path d="M0,0 L8,3 L0,6" fill="var(--faint)" />
        </marker>
      </defs>

      <!-- Edges -->
      <g class="edges-layer">
        <template v-for="edge in edges" :key="`${edge.from}-${edge.to}`">
          <line
            v-if="edge.style === 'flow'"
            :x1="edgeStart(edge).x" :y1="edgeStart(edge).y"
            :x2="edgeEnd(edge).x" :y2="edgeEnd(edge).y"
            class="edge-flow"
            marker-end="url(#arrow-flow)" />
          <path
            v-else
            :d="mergePath(edge)"
            class="edge-merge"
            marker-end="url(#arrow-merge)" />
        </template>
      </g>

      <!-- Nodes -->
      <g v-for="node in nodes" :key="node.id" class="node-group"
        @pointerdown.stop="handlePointerDown($event, node)"
        @click.stop="$emit('select-node', node.id)">
        <!-- Source: cylinder shape -->
        <template v-if="node.type === 'source'">
          <ellipse :cx="node.x" :cy="node.y - 20" :rx="26" :ry="10" class="src-top" />
          <rect :x="node.x - 26" :y="node.y - 20" width="52" height="40" class="src-body" />
          <ellipse :cx="node.x" :cy="node.y + 20" :rx="26" :ry="10" class="src-bottom" />
          <text :x="node.x" :y="node.y + 42" class="node-label">{{ node.label }}</text>
        </template>

        <!-- Target: circle -->
        <template v-else-if="node.type === 'target'">
          <circle :cx="node.x" :cy="node.y" r="30" class="target-circle" />
          <text :x="node.x" :y="node.y + 4" class="node-label target-label">{{ node.label }}</text>
        </template>

        <!-- Insert slot: dashed rect -->
        <template v-else-if="node.type === 'insert-slot'">
          <rect
            :x="node.x - node.width / 2" :y="node.y - node.height / 2"
            :width="node.width" :height="node.height"
            rx="8" class="slot-rect" />
          <text :x="node.x" :y="node.y + 4" class="slot-text">拖入 P2</text>
        </template>

        <!-- Operator: rounded rect -->
        <template v-else>
          <rect
            :x="node.x - node.width / 2" :y="node.y - node.height / 2"
            :width="node.width" :height="node.height"
            rx="10" :class="['op-rect', node.type, { selected: selectedNodeId === node.id }]" />
          <text :x="node.x" :y="node.y + 5" class="node-label op-label">{{ node.label }}</text>
        </template>
      </g>
    </svg>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import type { PipelineEdge, PipelineNode } from '../../composables/usePipelineGraph'

const props = defineProps<{
  nodes: PipelineNode[]
  edges: PipelineEdge[]
  selectedNodeId: string | null
}>()

const emit = defineEmits<{
  (e: 'select-node', nodeId: string): void
  (e: 'start-drag', nodeId: string, clientX: number, clientY: number): void
  (e: 'drag', clientX: number, clientY: number): void
  (e: 'end-drag'): void
  (e: 'drop-p2', opType: 'filter' | 'dedup'): void
}>()

const svgRef = ref<SVGSVGElement | null>(null)
const boardRef = ref<HTMLDivElement | null>(null)

function edgeStart(edge: PipelineEdge) {
  const node = props.nodes.find(n => n.id === edge.from)
  if (!node) return { x: 0, y: 0 }
  if (node.type === 'source') return { x: node.x + 26, y: node.y }
  if (node.type === 'target') return { x: node.x + 30, y: node.y }
  return { x: node.x + node.width / 2, y: node.y }
}

function edgeEnd(edge: PipelineEdge) {
  const node = props.nodes.find(n => n.id === edge.to)
  if (!node) return { x: 0, y: 0 }
  if (node.type === 'source') return { x: node.x - 26, y: node.y }
  if (node.type === 'target') return { x: node.x - 30, y: node.y }
  return { x: node.x - node.width / 2, y: node.y }
}

function mergePath(edge: PipelineEdge) {
  const start = edgeStart(edge)
  const end = edgeEnd(edge)
  const cx = (start.x + end.x) / 2
  return `M${start.x},${start.y} C${cx},${start.y} ${cx},${end.y} ${end.x},${end.y}`
}

function handlePointerDown(e: PointerEvent, node: PipelineNode) {
  if (node.type === 'insert-slot') return
  emit('start-drag', node.id, e.clientX, e.clientY)
}

function handlePointerMove(e: PointerEvent) {
  emit('drag', e.clientX, e.clientY)
}

function handlePointerUp() {
  emit('end-drag')
}

function onDragOver(e: DragEvent) {
  if (e.dataTransfer?.types.includes('text/plain')) {
    e.dataTransfer.dropEffect = 'copy'
  }
}

function onDrop(e: DragEvent) {
  const opType = e.dataTransfer?.getData('text/plain')
  if (opType === 'filter' || opType === 'dedup') {
    emit('drop-p2', opType)
  }
}

defineExpose({ svgRef, boardRef })
</script>

<style lang="scss" scoped>
.pipeline-board {
  flex: 1;
  min-height: 400px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--paper-2);
  overflow: hidden;
  position: relative;
}

.pipeline-svg {
  width: 100%;
  height: 100%;
  min-height: 400px;
  cursor: default;
}

.edges-layer {
  pointer-events: none;
}

.edge-flow {
  stroke: var(--graph);
  stroke-width: 1.5;
  fill: none;
}

.edge-merge {
  stroke: var(--faint);
  stroke-width: 1.2;
  stroke-dasharray: 5 3;
  fill: none;
}

.node-group {
  cursor: pointer;
}

.src-top {
  fill: var(--panel);
  stroke: var(--graph);
  stroke-width: 1.2;
}

.src-body {
  fill: var(--panel);
  stroke: var(--graph);
  stroke-width: 1.2;
  stroke-dasharray: 0;
}

.src-bottom {
  fill: var(--panel);
  stroke: var(--graph);
  stroke-width: 1.2;
}

.target-circle {
  fill: rgba(181, 122, 78, 0.1);
  stroke: var(--graph);
  stroke-width: 2;
}

.target-label {
  font-weight: 700;
  fill: var(--graph);
}

.slot-rect {
  fill: none;
  stroke: var(--faint);
  stroke-width: 1.2;
  stroke-dasharray: 4 3;
}

.slot-text {
  font-size: 10px;
  fill: var(--faint);
  text-anchor: middle;
  dominant-baseline: middle;
}

.op-rect {
  fill: var(--panel);
  stroke: var(--line);
  stroke-width: 1.5;
  transition: stroke 0.12s;

  &.extract { stroke: var(--graph); }
  &.join { stroke: #A89B8C; }
  &.filter { stroke: var(--gap); }
  &.dedup { stroke: var(--gap); }
  &.map { stroke: var(--graph); }
  &.load { stroke: var(--good); }
  &.selected { stroke: var(--graph); stroke-width: 2.5; }
}

.node-label {
  font-size: 11px;
  fill: var(--ink);
  text-anchor: middle;
  dominant-baseline: middle;
  pointer-events: none;
}

.op-label {
  font-weight: 700;
  font-size: 11px;
}
</style>
