<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import {
  NButton,
  NButtonGroup,
  NCard,
  NEmpty,
  NIcon,
  NInput,
  NScrollbar,
  NSpace,
  NSwitch,
  NText,
  useMessage,
} from 'naive-ui'
import { Copy, Download, Search, Terminal } from 'lucide-vue-next'
import { useI18n } from '../i18n'
import { renderAnsiToHTML, stripAnsi } from '../utils/ansi'
import { copyText } from '../utils/format'

const props = defineProps<{
  title?: string
  content: string
  filename?: string
  height?: string
}>()

const message = useMessage()
const { t } = useI18n()
const keyword = ref('')
const autoScroll = ref(true)
const scrollbarRef = ref<InstanceType<typeof NScrollbar> | null>(null)

const filteredText = computed(() => {
  if (!props.content) return ''
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return props.content
  return props.content
    .split('\n')
    .filter((line) => stripAnsi(line).toLowerCase().includes(kw))
    .join('\n')
})

const renderedHTML = computed(() => renderAnsiToHTML(filteredText.value))

watch(
  () => props.content,
  async () => {
    if (!autoScroll.value) return
    await nextTick()
    scrollbarRef.value?.scrollTo({ top: 99999999, behavior: 'auto' })
  },
)

async function onCopy() {
  const ok = await copyText(stripAnsi(props.content || ''))
  if (ok) message.success(t('logViewer.copied'))
  else message.error(t('common.copyFailed'))
}

function onDownload() {
  const blob = new Blob([stripAnsi(props.content || '')], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = props.filename || 'deploy.log'
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
}
</script>

<template>
  <NCard size="small" :bordered="true" content-style="padding: 0;">
    <template #header>
      <NSpace align="center" :size="8">
        <NIcon :size="16"><Terminal /></NIcon>
        <span>{{ title || t('logViewer.defaultTitle') }}</span>
      </NSpace>
    </template>

    <template #header-extra>
      <NSpace align="center" :size="10">
        <NInput
          v-model:value="keyword"
          size="small"
          clearable
          :placeholder="t('logViewer.filterPlaceholder')"
          style="width: 180px"
        >
          <template #prefix>
            <NIcon :size="14"><Search /></NIcon>
          </template>
        </NInput>
        <NSpace align="center" :size="4">
          <NText depth="3" style="font-size: 12px">{{ t('logViewer.autoScroll') }}</NText>
          <NSwitch v-model:value="autoScroll" size="small" />
        </NSpace>
        <NButtonGroup size="small">
          <NButton @click="onCopy">
            <template #icon><NIcon :size="14"><Copy /></NIcon></template>
            {{ t('common.copy') }}
          </NButton>
          <NButton @click="onDownload">
            <template #icon><NIcon :size="14"><Download /></NIcon></template>
            {{ t('common.download') }}
          </NButton>
        </NButtonGroup>
      </NSpace>
    </template>

    <div
      style="background-color: #0b1120; color: #e2e8f0; border-radius: 0 0 10px 10px; padding: 12px 14px;"
    >
      <NScrollbar ref="scrollbarRef" :style="{ maxHeight: height || '540px', minHeight: '320px' }">
        <pre v-if="filteredText" class="terminal-pre" v-html="renderedHTML"></pre>
        <div v-else class="py-16">
          <NEmpty :description="keyword ? t('logViewer.emptyFiltered') : t('logViewer.empty')" />
        </div>
      </NScrollbar>
    </div>
  </NCard>
</template>
