<template>
  <n-config-provider
    :theme="isDark ? darkTheme : null"
    :theme-overrides="isDark ? naiveUIDarkTheme : naiveUILightTheme">
    <n-message-provider>
      <n-dialog-provider>
        <n-global-style />
        <router-view />
      </n-dialog-provider>
    </n-message-provider>
  </n-config-provider>
</template>

<script setup lang="ts">
import { naiveUIDarkTheme, naiveUILightTheme, useTheme } from '@dintal/design-system'
import { darkTheme, NConfigProvider, NDialogProvider, NGlobalStyle, NMessageProvider } from 'naive-ui'

const { isDark } = useTheme()
</script>
