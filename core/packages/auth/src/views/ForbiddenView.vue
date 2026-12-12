<!--
  403 禁止访问页面
  参考: de-training keycloak.ts 中的 403 页面 DOM 渲染逻辑

  改进:
  - 使用 Vue 组件 (而非直接 DOM 操作)
  - 响应式设计 (支持 PC 和移动端)
  - 使用 UnoCSS 原子类 + design-system CSS 变量
-->
<template>
	<div
		class="flex items-center justify-center min-h-screen px-safe-20 py-safe-20 bg-[var(--color-bg-base)]">
		<div
			class="text-center w-full max-w-[610px] bg-[var(--color-bg-elevated)] rounded-xl px-20 py-10 md:px-10">
			<!-- 图标 -->
			<div class="mb-24">
				<svg
					class="w-[137px] h-[137px] mx-auto"
					viewBox="0 0 137 137"
					fill="none"
					xmlns="http://www.w3.org/2000/svg">
					<circle cx="68.5" cy="68.5" r="68.5" :fill="iconBgColor" />
					<path
						d="M68.5 100C86.45 100 101 85.45 101 67.5C101 49.55 86.45 35 68.5 35C50.55 35 36 49.55 36 67.5C36 85.45 50.55 100 68.5 100Z"
						:stroke="iconStrokeColor"
						stroke-width="3"
						stroke-linecap="round"
						stroke-linejoin="round" />
					<path
						d="M50 85L87 48"
						:stroke="iconStrokeColor"
						stroke-width="3"
						stroke-linecap="round" />
				</svg>
			</div>

			<!-- 标题 -->
			<h1 class="text-20 font-semibold text-[var(--color-text-primary)] mb-8">
				{{ t('Permission denied') }}
			</h1>

			<!-- 描述 -->
			<p class="text-16 text-[var(--color-text-secondary)] mb-32">
				{{ displayReason || t('auth.forbidden.description') }}
			</p>

			<!-- 操作按钮 -->
			<div class="flex gap-12 justify-center flex-wrap md:flex-row flex-col">
				<button
					class="px-16 py-8 text-14 border-none rounded-md cursor-pointer transition-all duration-300 font-medium text-white bg-[var(--color-primary)] hover:bg-[var(--color-primary-hover)] active:bg-[var(--color-primary-active)] md:w-auto w-full"
					@click="handleSwitchAccount">
					{{ t('auth.forbidden.switchAccount') }}
				</button>
				<button
					v-if="props.onGoBack"
					class="px-16 py-8 text-14 border-none rounded-md cursor-pointer transition-all duration-300 font-medium text-[var(--color-text-primary)] bg-[var(--color-bg-subtle)] hover:opacity-80 active:opacity-70 md:w-auto w-full"
					@click="handleGoBack">
					{{ t('Back') }}
				</button>
			</div>
		</div>
	</div>
</template>

<script setup lang="ts">
import { t } from '@dintal/i18n'
import { computed } from 'vue'
import { useRoute } from 'vue-router'

/**
 * Props 定义 (可选,各应用可自定义处理逻辑)
 */
interface Props {
  /** 错误原因 (优先级高于 query.reason) */
  reason?: string
  /** 自定义切换账号处理 */
  onSwitchAccount?: () => void | Promise<void>
  /** 自定义返回处理 */
  onGoBack?: () => void | Promise<void>
}

const props = defineProps<Props>()

/**
 * Emits 定义 (提供默认事件,各应用可监听处理)
 */
const emit = defineEmits<{
  switchAccount: []
  goBack: []
}>()

const route = useRoute()

// 错误原因优先级: props.reason > query.reason
const displayReason = computed(() => props.reason || (route.query.reason as string | undefined))

/**
 * 图标颜色 (响应式,跟随 CSS 变量变化,支持主题切换)
 */
const iconBgColor = computed(() => {
  // 使用淡化的警告色作为背景,柔和但醒目
  if (typeof window !== 'undefined') {
    const style = getComputedStyle(document.documentElement)
    // 尝试使用 CSS 变量,否则使用橙色系默认值
    return style.getPropertyValue('--color-bg-subtle').trim() || '#F5F5F5'
  }
  return '#F5F5F5'
})

const iconStrokeColor = computed(() => {
  if (typeof window !== 'undefined') {
    const style = getComputedStyle(document.documentElement)
    // 使用警告色作为描边,比红色更柔和
    return style.getPropertyValue('--color-text-primary').trim() || '#1F2937'
  }
  return '#1F2937'
})

/**
 * 切换账号 (优先使用 props 传入的处理函数,否则 emit 事件)
 */
async function handleSwitchAccount() {
  if (props.onSwitchAccount) {
    await props.onSwitchAccount()
  } else {
    emit('switchAccount')
  }
}

/**
 * 返回上一页 (优先使用 props 传入的处理函数,否则 emit 事件)
 */
async function handleGoBack() {
  if (props.onGoBack) {
    await props.onGoBack()
  } else {
    emit('goBack')
  }
}
</script>
