<script setup lang="ts">
import {
  NConfigProvider,
  NDialogProvider,
  NLoadingBarProvider,
  NMessageProvider,
  NNotificationProvider,
  dateZhCN,
  zhCN,
  type GlobalThemeOverrides,
} from 'naive-ui'

const themeOverrides: GlobalThemeOverrides = {
  common: {
    primaryColor: '#2563eb',
    primaryColorHover: '#3b82f6',
    primaryColorPressed: '#1d4ed8',
    primaryColorSuppl: '#3b82f6',
    borderRadius: '8px',
    fontSize: '14px',
  },
  Card: {
    borderRadius: '10px',
  },
  Layout: {
    color: '#f4f6f9',
    siderColor: '#0f172a',
    headerColor: '#ffffff',
  },
  Menu: {
    itemColorActiveInverted: 'rgba(59, 130, 246, 0.22)',
    itemColorActiveHoverInverted: 'rgba(59, 130, 246, 0.28)',
    itemTextColorActiveInverted: '#60a5fa',
    itemIconColorActiveInverted: '#60a5fa',
    itemTextColorHoverInverted: '#f8fafc',
    itemIconColorHoverInverted: '#f8fafc',
    itemTextColorInverted: '#cbd5e1',
    itemIconColorInverted: '#94a3b8',
  },
}
</script>

<template>
  <NConfigProvider :locale="zhCN" :date-locale="dateZhCN" :theme-overrides="themeOverrides">
    <NLoadingBarProvider>
      <NDialogProvider>
        <NNotificationProvider>
          <NMessageProvider>
            <router-view />
          </NMessageProvider>
        </NNotificationProvider>
      </NDialogProvider>
    </NLoadingBarProvider>
  </NConfigProvider>
</template>
