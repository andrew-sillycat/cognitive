<template>
	<n-config-provider :theme="isDark ? darkTheme : null" :theme-overrides="isDark ? naiveUIDarkTheme : naiveUILightTheme">
		<DebugPanelContainer v-slot="{ visible, debugInfo, onClose, onRefresh }">
			<n-drawer
			:show="visible"
			:width="400"
			placement="right"
			:trap-focus="false"
			:block-scroll="false"
			@update:show="(val: boolean) => !val && onClose()"
		>
			<n-drawer-content title="调试信息" closable>
				<template #header>
					<div style="display: flex; align-items: center; justify-content: space-between; width: 100%;">
						<span>调试信息</span>
						<n-button text @click="onRefresh">
							<template #icon>
								<n-icon>
									<svg
										xmlns="http://www.w3.org/2000/svg"
										width="16"
										height="16"
										viewBox="0 0 24 24"
										fill="none"
										stroke="currentColor"
										stroke-width="2"
										stroke-linecap="round"
										stroke-linejoin="round"
									>
										<path d="M21.5 2v6h-6M2.5 22v-6h6M2 11.5a10 10 0 0 1 18.8-4.3M22 12.5a10 10 0 0 1-18.8 4.2" />
									</svg>
								</n-icon>
							</template>
						</n-button>
					</div>
				</template>

				<n-tabs type="line" animated>
					<!-- 环境变量 -->
					<n-tab-pane name="env" tab="环境变量">
						<n-scrollbar style="max-height: calc(100vh - 180px)">
							<n-descriptions
								v-if="Object.keys(debugInfo.env).length > 0"
								label-placement="left"
								:column="1"
								bordered
							>
								<n-descriptions-item
									v-for="(value, key) in debugInfo.env"
									:key="key"
									:label="String(key)"
								>
									<n-text :code="true">{{ String(value) }}</n-text>
								</n-descriptions-item>
							</n-descriptions>
							<n-empty v-else description="无环境变量" />
						</n-scrollbar>
					</n-tab-pane>

					<!-- 运行时信息 -->
					<n-tab-pane name="runtime" tab="运行时">
						<n-scrollbar style="max-height: calc(100vh - 180px)">
							<n-space vertical :size="16">
								<!-- 平台信息 -->
								<n-card title="平台信息" size="small">
									<n-descriptions label-placement="left" :column="1" bordered>
										<n-descriptions-item label="构建目标">
											{{ debugInfo.runtime.platform.buildTarget }}
										</n-descriptions-item>
										<n-descriptions-item label="运行环境">
											{{ debugInfo.runtime.platform.runtime }}
										</n-descriptions-item>
										<n-descriptions-item label="是否原生">
											{{ debugInfo.runtime.platform.isNative ? '是' : '否' }}
										</n-descriptions-item>
									</n-descriptions>
								</n-card>

								<!-- 浏览器信息 -->
								<n-card title="浏览器信息" size="small">
									<n-descriptions label-placement="left" :column="1" bordered>
										<n-descriptions-item label="浏览器">
											{{ debugInfo.runtime.browser.name }}
										</n-descriptions-item>
										<n-descriptions-item label="版本">
											{{ debugInfo.runtime.browser.version }}
										</n-descriptions-item>
									</n-descriptions>
								</n-card>

								<!-- 设备信息 -->
								<n-card title="设备信息" size="small">
									<n-descriptions label-placement="left" :column="1" bordered>
										<n-descriptions-item label="User Agent">
											<n-text>{{ debugInfo.runtime.device.userAgent }}</n-text>
										</n-descriptions-item>
										<n-descriptions-item label="屏幕尺寸">
											{{ debugInfo.runtime.device.screenSize }}
										</n-descriptions-item>
										<n-descriptions-item label="视口尺寸">
											{{ debugInfo.runtime.device.viewportSize }}
										</n-descriptions-item>
										<n-descriptions-item label="设备像素比">
											{{ debugInfo.runtime.device.devicePixelRatio }}
										</n-descriptions-item>
										<n-descriptions-item label="语言">
											{{ debugInfo.runtime.device.language }}
										</n-descriptions-item>
										<n-descriptions-item label="时区">
											{{ debugInfo.runtime.device.timezone }}
										</n-descriptions-item>
									</n-descriptions>
								</n-card>
							</n-space>
						</n-scrollbar>
					</n-tab-pane>

					<!-- 构建信息 -->
					<n-tab-pane name="build" tab="构建信息">
						<n-scrollbar style="max-height: calc(100vh - 180px)">
							<n-descriptions label-placement="left" :column="1" bordered>
								<n-descriptions-item label="应用版本">
									{{ debugInfo.build.version }}
								</n-descriptions-item>
								<n-descriptions-item label="构建环境">
									<n-tag
										:type="
											debugInfo.build.buildEnv === 'prod'
												? 'success'
												: debugInfo.build.buildEnv === 'dev'
													? 'warning'
													: 'info'
										"
									>
										{{ debugInfo.build.buildEnv }}
									</n-tag>
								</n-descriptions-item>
								<n-descriptions-item label="构建目标">
									{{ debugInfo.build.buildTarget }}
								</n-descriptions-item>
							</n-descriptions>
						</n-scrollbar>
					</n-tab-pane>

					<!-- 设置 -->
					<n-tab-pane name="settings" tab="设置">
						<n-scrollbar style="max-height: calc(100vh - 180px)">
							<n-space vertical :size="16">
								<!-- 主题设置 -->
								<n-card title="主题设置" size="small">
									<n-space vertical>
										<n-button
											v-for="option in themeOptions"
											:key="option.value ? 'dark' : 'light'"
											:type="isDark === option.value ? 'primary' : 'default'"
											block
											@click="handleThemeChange(option.value)"
										>
											{{ option.label }}
											<n-tag v-if="isDark === option.value" size="small" style="margin-left: 8px">
												{{ currentLocale === 'zh-CN' ? '当前' : 'Current' }}
											</n-tag>
										</n-button>
									</n-space>
								</n-card>

								<!-- 语言设置 -->
								<n-card title="语言设置" size="small">
									<n-space vertical>
										<n-button
											v-for="option in localeOptions"
											:key="option.value"
											:type="currentLocale === option.value ? 'primary' : 'default'"
											block
											@click="handleLocaleChange(option.value)"
										>
											{{ option.label }}
											<n-tag v-if="currentLocale === option.value" size="small" style="margin-left: 8px">
												{{ option.value === 'zh-CN' ? '当前' : 'Current' }}
											</n-tag>
										</n-button>
									</n-space>
								</n-card>
							</n-space>
						</n-scrollbar>
					</n-tab-pane>
				</n-tabs>
			</n-drawer-content>
		</n-drawer>
		</DebugPanelContainer>
	</n-config-provider>
</template>

<script setup lang="ts">
import { naiveUIDarkTheme, naiveUILightTheme, useTheme } from '@dintal/design-system'
import { useLanguage } from '@dintal/i18n'
import {
  darkTheme,
  NButton,
  NCard,
  NConfigProvider,
  NDescriptions,
  NDescriptionsItem,
  NDrawer,
  NDrawerContent,
  NEmpty,
  NIcon,
  NScrollbar,
  NSpace,
  NTabPane,
  NTabs,
  NTag,
  NText,
  useMessage
} from 'naive-ui'
import { computed } from 'vue'
import DebugPanelContainer from '../components/DebugPanelContainer.vue'

// 使用主题
const { isDark, toggleDark } = useTheme()

// 主题选项
const themeOptions = computed(() => [
  { label: currentLocale.value === 'zh-CN' ? '浅色主题' : 'Light Theme', value: false },
  { label: currentLocale.value === 'zh-CN' ? '深色主题' : 'Dark Theme', value: true }
])

// 语言切换
const message = useMessage()
const { locale, setLocale } = useLanguage()
const currentLocale = computed(() => locale.value)

function handleThemeChange(dark: boolean) {
  if (isDark.value !== dark) {
    toggleDark()
    message.success(
      dark
        ? currentLocale.value === 'zh-CN'
          ? '已切换到深色主题'
          : 'Switched to dark theme'
        : currentLocale.value === 'zh-CN'
          ? '已切换到浅色主题'
          : 'Switched to light theme'
    )
  }
}

async function handleLocaleChange(newLocale: string) {
  try {
    await setLocale(newLocale as 'zh-CN' | 'en-US')
    message.success(newLocale === 'zh-CN' ? '已切换到中文' : 'Switched to English')
  } catch (error) {
    message.error('语言切换失败 / Language switch failed')
  }
}

// 语言选项
const localeOptions = computed(() => [
  { label: '简体中文', value: 'zh-CN' },
  { label: 'English (US)', value: 'en-US' }
])
</script>
