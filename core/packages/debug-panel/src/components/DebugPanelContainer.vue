<template>
	<div class="debug-panel-container">
		<!-- 悬浮按钮 -->
		<div
			ref="buttonRef"
			class="debug-panel-button"
			:class="{ 'is-loading': isLoading }"
			:style="buttonStyle"
			@click="togglePanel"
		>
			<svg
				xmlns="http://www.w3.org/2000/svg"
				width="24"
				height="24"
				viewBox="0 0 24 24"
				fill="none"
				stroke="currentColor"
				stroke-width="2"
				stroke-linecap="round"
				stroke-linejoin="round"
			>
				<circle cx="12" cy="12" r="10" />
				<line x1="12" y1="8" x2="12" y2="12" />
				<line x1="12" y1="16" x2="12.01" y2="16" />
			</svg>
		</div>

		<!-- 调试面板（由 UI 适配器实现） -->
		<slot
			:visible="visible"
			:debugInfo="debugInfo"
			:onClose="hide"
			:onRefresh="refresh"
		/>
	</div>
</template>

<script setup lang="ts">
import { computed, onUnmounted, watch } from 'vue'
import { useDebugInfo } from '../composables/useDebugInfo'
import { useDebugPanel } from '../composables/useDebugPanel'
import { useDraggable } from '../composables/useDraggable'

// 拖动逻辑
const { buttonRef, x, y, isDragging, isLoading } = useDraggable()

// 面板状态
const { visible, toggle, hide } = useDebugPanel()

// 调试信息
const { debugInfo, refresh } = useDebugInfo()

// 按钮样式
const buttonStyle = computed(() => {
  return {
    position: 'fixed' as const,
    left: `${x.value}px`,
    top: `${y.value}px`,
    zIndex: 9999
  }
})

// 记录拖动起始位置
let startX = x.value
let startY = y.value

// 记录拖动过程中是否真正移动了
let hasActuallyMoved = false

// 拖拽结束标志位(用于防止拖拽后立即触发点击)
let justFinishedDragging = false
let dragEndTimer: number | null = null

// 监听位置变化,检测是否真正移动了
watch([x, y], () => {
  if (isDragging.value) {
    // 在拖动过程中,检查是否移动超过阈值
    const movedDistance = Math.sqrt((x.value - startX) ** 2 + (y.value - startY) ** 2)
    if (movedDistance > 5) {
      hasActuallyMoved = true
    }
  } else {
    // 拖动结束后,更新起始位置
    startX = x.value
    startY = y.value
  }
})

// 监听拖动状态
watch(isDragging, dragging => {
  if (dragging) {
    // 拖动开始,记录起始位置
    startX = x.value
    startY = y.value
    hasActuallyMoved = false // 重置移动标志

    // 清除可能存在的定时器
    if (dragEndTimer) {
      clearTimeout(dragEndTimer)
      dragEndTimer = null
    }
  } else {
    // 拖动结束,检查是否真正移动了
    const movedDistance = Math.sqrt((x.value - startX) ** 2 + (y.value - startY) ** 2)

    // 只有真正移动了(超过5px)才设置防抖标志
    if (hasActuallyMoved || movedDistance > 5) {
      justFinishedDragging = true
      // 100ms 后清除标志位
      dragEndTimer = window.setTimeout(() => {
        justFinishedDragging = false
        dragEndTimer = null
      }, 100)
    }
  }
})

function togglePanel() {
  // 如果刚结束拖拽,不触发点击
  if (justFinishedDragging) {
    return
  }

  toggle()
}

// 组件卸载时清理定时器
onUnmounted(() => {
  if (dragEndTimer) {
    clearTimeout(dragEndTimer)
  }
})
</script>

<style scoped>
.debug-panel-button {
	width: 56px;
	height: 56px;
	border-radius: 50%;
	background: var(--color-primary);
	color: var(--color-text-inverse);
	display: flex;
	align-items: center;
	justify-content: center;
	cursor: move;
	box-shadow: var(--shadow-md);
	transition: background-color var(--duration-normal) var(--ease-in-out);
	user-select: none;
	-webkit-user-select: none;
	touch-action: none;
}

.debug-panel-button:hover {
	background: var(--color-primary-hover);
}

.debug-panel-button:active {
	background: var(--color-primary-active);
}

.debug-panel-button.is-loading {
	opacity: 0;
	pointer-events: none;
}
</style>
