<template>
	<DebugPanelContainer v-slot="{ visible, debugInfo, onClose, onRefresh }">
		<van-popup
			:show="visible"
			position="bottom"
			:style="{ height: '80vh' }"
			round
			closeable
			close-icon-position="top-right"
			:close-on-click-overlay="false"
			@update:show="(val: boolean) => !val && onClose()"
		>
			<div class="vant-debug-panel">
				<div class="vant-debug-panel__header">
					<h2>调试信息</h2>
					<van-button type="primary" size="mini" plain icon="replay" @click="onRefresh" />
				</div>

				<van-tabs v-model:active="activeTab" animated swipeable class="safe-area-bottom">
					<!-- 环境变量 -->
					<van-tab title="环境变量" name="env">
						<div class="vant-debug-panel__content">
							<van-cell-group v-if="Object.keys(debugInfo.env).length > 0" inset>
								<van-cell
									v-for="(value, key) in debugInfo.env"
									:key="key"
									:title="key"
									:label="String(value)"
									class="vant-debug-panel__cell"
								/>
							</van-cell-group>
							<van-empty v-else description="无环境变量" />
						</div>
					</van-tab>

					<!-- 运行时信息 -->
					<van-tab title="运行时" name="runtime">
						<div class="vant-debug-panel__content">
							<!-- 平台信息 -->
							<van-cell-group title="平台信息" inset>
								<van-cell title="构建目标" :value="debugInfo.runtime.platform.buildTarget" />
								<van-cell title="运行环境" :value="debugInfo.runtime.platform.runtime" />
								<van-cell
									title="是否原生"
									:value="debugInfo.runtime.platform.isNative ? '是' : '否'"
								/>
							</van-cell-group>

							<!-- 浏览器信息 -->
							<van-cell-group title="浏览器信息" inset>
								<van-cell title="浏览器" :value="debugInfo.runtime.browser.name" />
								<van-cell title="版本" :value="debugInfo.runtime.browser.version" />
							</van-cell-group>

							<!-- 设备信息 -->
							<van-cell-group title="设备信息" inset>
								<van-cell
									title="User Agent"
									:value="debugInfo.runtime.device.userAgent"
									class="vant-debug-panel__cell"
								/>
								<van-cell title="屏幕尺寸" :value="debugInfo.runtime.device.screenSize" />
								<van-cell title="视口尺寸" :value="debugInfo.runtime.device.viewportSize" />
								<van-cell
									title="设备像素比"
									:value="String(debugInfo.runtime.device.devicePixelRatio)"
								/>
								<van-cell title="语言" :value="debugInfo.runtime.device.language" />
								<van-cell title="时区" :value="debugInfo.runtime.device.timezone" />
							</van-cell-group>

							<!-- 状态栏和安全区域 (仅在有值时显示) -->
							<van-cell-group
								v-if="debugInfo.runtime.device.statusBarHeight !== undefined || debugInfo.runtime.device.safeArea"
								title="状态栏与安全区域"
								inset
							>
								<van-cell
									v-if="debugInfo.runtime.device.statusBarHeight !== undefined"
									title="状态栏高度"
									:value="`${debugInfo.runtime.device.statusBarHeight}px`"
								/>
								<van-cell
									v-if="debugInfo.runtime.device.safeArea"
									title="安全区域 - 顶部"
									:value="`${debugInfo.runtime.device.safeArea.top}px`"
								/>
								<van-cell
									v-if="debugInfo.runtime.device.safeArea"
									title="安全区域 - 右侧"
									:value="`${debugInfo.runtime.device.safeArea.right}px`"
								/>
								<van-cell
									v-if="debugInfo.runtime.device.safeArea"
									title="安全区域 - 底部"
									:value="`${debugInfo.runtime.device.safeArea.bottom}px`"
								/>
								<van-cell
									v-if="debugInfo.runtime.device.safeArea"
									title="安全区域 - 左侧"
									:value="`${debugInfo.runtime.device.safeArea.left}px`"
								/>
							</van-cell-group>
						</div>
					</van-tab>

					<!-- 构建信息 -->
					<van-tab title="构建信息" name="build">
						<div class="vant-debug-panel__content">
							<van-cell-group inset>
								<van-cell title="应用版本" :value="debugInfo.build.version" />
								<van-cell title="构建环境">
									<template #value>
										<van-tag
											:type="
												debugInfo.build.buildEnv === 'prod'
													? 'success'
													: debugInfo.build.buildEnv === 'dev'
														? 'warning'
														: 'primary'
											"
										>
											{{ debugInfo.build.buildEnv }}
										</van-tag>
									</template>
								</van-cell>
								<van-cell title="构建目标" :value="debugInfo.build.buildTarget" />
							</van-cell-group>
						</div>
					</van-tab>

					<!-- 设置 -->
					<van-tab title="设置" name="settings">
						<div class="vant-debug-panel__content">
							<!-- 主题设置 -->
							<van-cell-group title="主题设置" inset>
								<van-cell
									v-for="option in themeOptions"
									:key="option.value ? 'dark' : 'light'"
									:title="option.label"
									is-link
									:clickable="true"
									@click="handleThemeChange(option.value)"
								>
									<template #value>
										<van-tag v-if="isDark === option.value" type="primary">
											{{ currentLocale === 'zh-CN' ? '当前' : 'Current' }}
										</van-tag>
									</template>
								</van-cell>
							</van-cell-group>

							<!-- 语言设置 -->
							<van-cell-group title="语言设置" inset>
								<van-cell
									v-for="supportedLocale in SUPPORTED_LOCALES"
									:key="supportedLocale"
									:title="supportedLocale === 'zh-CN' ? '简体中文' : 'English (US)'"
									is-link
									:clickable="true"
									@click="handleLocaleChange(supportedLocale)"
								>
									<template #value>
										<van-tag v-if="currentLocale === supportedLocale" type="primary">
											{{ supportedLocale === 'zh-CN' ? '当前' : 'Current' }}
										</van-tag>
									</template>
								</van-cell>
							</van-cell-group>
						</div>
					</van-tab>
				</van-tabs>
			</div>
		</van-popup>
	</DebugPanelContainer>
</template>

<script setup lang="ts">
import {
  showToast,
  Button as VanButton,
  Cell as VanCell,
  CellGroup as VanCellGroup,
  Empty as VanEmpty,
  Popup as VanPopup,
  Tab as VanTab,
  Tabs as VanTabs,
  Tag as VanTag
} from 'vant'
import { computed, ref } from 'vue'
import 'vant/lib/index.css'
import { useTheme } from '@dintal/design-system'
import { useLanguage } from '@dintal/i18n'
import DebugPanelContainer from '../components/DebugPanelContainer.vue'

const activeTab = ref('env')

// 主题切换
const { isDark, toggleDark } = useTheme()

// 主题选项
const themeOptions = computed(() => [
  { label: currentLocale.value === 'zh-CN' ? '浅色主题' : 'Light Theme', value: false },
  { label: currentLocale.value === 'zh-CN' ? '深色主题' : 'Dark Theme', value: true }
])

function handleThemeChange(dark: boolean) {
  if (isDark.value !== dark) {
    toggleDark()
    showToast({
      message: dark
        ? currentLocale.value === 'zh-CN'
          ? '已切换到深色主题'
          : 'Switched to dark theme'
        : currentLocale.value === 'zh-CN'
          ? '已切换到浅色主题'
          : 'Switched to light theme',
      position: 'top'
    })
  }
}

// 语言切换
const { locale, setLocale, SUPPORTED_LOCALES } = useLanguage()
const currentLocale = computed(() => locale.value)

async function handleLocaleChange(newLocale: string) {
  try {
    await setLocale(newLocale as 'zh-CN' | 'en-US')
    showToast({
      message: newLocale === 'zh-CN' ? '已切换到中文' : 'Switched to English',
      position: 'top'
    })
  } catch (error) {
    showToast({
      message: '语言切换失败 / Language switch failed',
      position: 'top'
    })
  }
}
</script>

<style scoped>
.vant-debug-panel {
	height: 100%;
	display: flex;
	flex-direction: column;
}

.vant-debug-panel :deep(.van-tabs) {
	flex: 1;
	display: flex;
	flex-direction: column;
	overflow: hidden;
}

.vant-debug-panel :deep(.van-tabs__wrap) {
	flex-shrink: 0;
}

.vant-debug-panel :deep(.van-tabs__content) {
	flex: 1;
	overflow: hidden;
}

.vant-debug-panel :deep(.van-tab__panel) {
	height: 100%;
	overflow-y: auto;
	-webkit-overflow-scrolling: touch;
}

.vant-debug-panel__header {
	display: flex;
	align-items: center;
	justify-content: space-between;
	padding: var(--spacing-md) 48px var(--spacing-md) var(--spacing-md);
	border-bottom: 1px solid var(--color-border-default);
	flex-shrink: 0;
}

.vant-debug-panel__header h2 {
	margin: 0;
	font-size: var(--font-size-18);
	font-weight: var(--font-weight-semibold);
	color: var(--color-text-primary);
	flex: 1;
}

.vant-debug-panel__content {
	padding: var(--spacing-12) 0;
}

.vant-debug-panel__cell :deep(.van-cell__value) {
	max-width: 60%;
	word-break: break-all;
	text-align: right;
	color: var(--color-text-secondary);
}

.vant-debug-panel__cell :deep(.van-cell__label) {
	max-width: 100%;
	word-break: break-all;
	font-family: monospace;
	font-size: var(--font-size-12);
	color: var(--color-text-tertiary);
	margin-top: var(--spacing-4);
}
</style>
