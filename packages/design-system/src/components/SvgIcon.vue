<template>
  <svg
    :class="svgClass"
    :style="svgStyle"
    :role="role"
    :aria-hidden="ariaHidden"
    :aria-label="ariaLabel"
    v-bind="$attrs"
  >
    <use :xlink:href="iconName" />
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { SvgIconProps } from './types'

const props = withDefaults(defineProps<SvgIconProps>(), {
  prefix: 'icon',
  role: 'img',
  ariaHidden: false
})

/**
 * 计算图标的完整 ID (格式: #prefix-name)
 */
const iconName = computed(() => `#${props.prefix}-${props.name}`)

/**
 * 计算 SVG 的 class (格式: svg-icon icon-{name})
 */
const svgClass = computed(() => `svg-icon icon-${props.name}`)

/**
 * 计算 SVG 的内联样式
 */
const svgStyle = computed(() => {
  const styles: Record<string, string> = {}

  // 处理 size
  if (props.size) {
    const sizeValue = typeof props.size === 'number' ? `${props.size}px` : props.size
    styles.width = sizeValue
    styles.height = sizeValue
    styles.fontSize = sizeValue
  }

  // 处理 color
  if (props.color) {
    styles.color = props.color
  }

  return styles
})
</script>

<style scoped>
/**
 * SvgIcon 基础样式
 *
 * 特性:
 * - 继承父元素颜色 (fill: currentColor)
 * - 默认 1em 尺寸 (可通过 size prop 覆盖)
 * - 防止收缩 (flex-shrink: 0)
 * - 垂直居中对齐 (vertical-align: -0.15em)
 */
.svg-icon {
  flex-shrink: 0;
  width: 1em;
  height: 1em;
  overflow: hidden;
  fill: currentColor;
  position: relative;
  vertical-align: -0.15em;
}
</style>
