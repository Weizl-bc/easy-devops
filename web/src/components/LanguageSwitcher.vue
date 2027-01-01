<script setup lang="ts">
import { computed, h } from 'vue'
import { NButton, NDropdown, NIcon, NSpace, type DropdownOption } from 'naive-ui'
import { Check, Languages } from 'lucide-vue-next'
import { SUPPORTED_LOCALES, currentLocaleConfig, locale, setLocale, type LocaleCode } from '../i18n'

defineProps<{
  dark?: boolean
}>()

const options = computed<DropdownOption[]>(() =>
  SUPPORTED_LOCALES.map((item) => ({
    label: item.label,
    key: item.code,
    icon:
      item.code === locale.value
        ? () => h(NIcon, { size: 14, color: '#2563eb' }, { default: () => h(Check) })
        : () => h('span', { style: 'display:inline-block;width:14px;' }),
  })),
)

function onSelect(key: string) {
  setLocale(key as LocaleCode)
}
</script>

<template>
  <NDropdown :options="options" trigger="click" @select="onSelect">
    <NButton
      quaternary
      size="small"
      :style="dark ? { color: '#e2e8f0' } : undefined"
    >
      <NSpace align="center" :size="6">
        <NIcon :size="15"><Languages /></NIcon>
        <span>{{ currentLocaleConfig.label }}</span>
      </NSpace>
    </NButton>
  </NDropdown>
</template>
