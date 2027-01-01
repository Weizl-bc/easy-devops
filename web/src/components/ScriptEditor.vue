<script setup lang="ts">
import { ref } from 'vue'
import { NAlert, NButton, NCard, NInput, NSpace, NTabPane, NTabs, NTag, NText } from 'naive-ui'
import { useI18n } from '../i18n'

const { t } = useI18n()

const props = defineProps<{
  scriptDefault: string
  scriptLinux: string
  scriptDarwin: string
  scriptWindows: string
  paramKeys?: string[]
  hasArtifacts?: boolean
}>()

const emit = defineEmits<{
  'update:scriptDefault': [v: string]
  'update:scriptLinux': [v: string]
  'update:scriptDarwin': [v: string]
  'update:scriptWindows': [v: string]
}>()

const activeTab = ref<'default' | 'linux' | 'darwin' | 'windows'>('default')

const builtinVars = [
  'EASY_RUN_ID',
  'EASY_JOB_NAME',
  'EASY_NODE_NAME',
  'EASY_SERVER_URL',
]

function emitScript(ev: 'update:scriptDefault' | 'update:scriptLinux' | 'update:scriptDarwin' | 'update:scriptWindows', val: string) {
  switch (ev) {
    case 'update:scriptDefault':
      emit('update:scriptDefault', val)
      break
    case 'update:scriptLinux':
      emit('update:scriptLinux', val)
      break
    case 'update:scriptDarwin':
      emit('update:scriptDarwin', val)
      break
    case 'update:scriptWindows':
      emit('update:scriptWindows', val)
      break
  }
}

function insertVar(token: string) {
  const map = {
    default: { val: props.scriptDefault, ev: 'update:scriptDefault' as const },
    linux: { val: props.scriptLinux, ev: 'update:scriptLinux' as const },
    darwin: { val: props.scriptDarwin, ev: 'update:scriptDarwin' as const },
    windows: { val: props.scriptWindows, ev: 'update:scriptWindows' as const },
  }
  const cur = map[activeTab.value]
  emitScript(cur.ev, (cur.val || '') + token)
}

function handleTabKey(
  e: KeyboardEvent,
  val: string,
  ev: 'update:scriptDefault' | 'update:scriptLinux' | 'update:scriptDarwin' | 'update:scriptWindows',
) {
  if (e.key === 'Tab') {
    e.preventDefault()
    const target = e.target as HTMLTextAreaElement
    const start = target.selectionStart
    const end = target.selectionEnd
    const next = val.slice(0, start) + '  ' + val.slice(end)
    emitScript(ev, next)
    requestAnimationFrame(() => {
      target.selectionStart = target.selectionEnd = start + 2
    })
  }
}
</script>

<template>
  <NCard size="small" :bordered="true" :title="t('scriptEditor.title')">
    <template #header-extra>
      <NText depth="3" style="font-size: 12px">
        {{ t('scriptEditor.hint') }}
      </NText>
    </template>

    <NSpace vertical :size="10">
      <NSpace align="center" :size="6" wrap>
        <NText depth="3" style="font-size: 12px">{{ t('scriptEditor.insertVar') }}</NText>
        <NTag
          v-for="k in paramKeys || []"
          :key="k"
          size="small"
          type="primary"
          :bordered="false"
          class="cursor-pointer"
          @click="insertVar(`{{.${k}}}`)"
        >
          {{ `\{\{.${k}\}\}` }}
        </NTag>
        <NButton
          v-for="v in builtinVars"
          :key="v"
          size="tiny"
          secondary
          @click="insertVar(activeTab === 'windows' ? `%${v}%` : `$${v}`)"
        >
          {{ v }}
        </NButton>
        <template v-if="hasArtifacts">
          <NButton
            size="tiny"
            type="success"
            secondary
            @click="insertVar(activeTab === 'windows' ? '%EASY_ARTIFACT_BASE_URL%' : '$EASY_ARTIFACT_BASE_URL')"
          >
            EASY_ARTIFACT_BASE_URL
          </NButton>
          <NButton
            size="tiny"
            type="success"
            secondary
            @click="insertVar(activeTab === 'windows' ? '%EASY_ARTIFACTS%' : '$EASY_ARTIFACTS')"
          >
            EASY_ARTIFACTS
          </NButton>
        </template>
      </NSpace>

      <NTabs v-model:value="activeTab" type="segment" animated>
        <NTabPane name="default" :tab="t('scriptEditor.tabDefault')">
          <NInput
            type="textarea"
            :value="scriptDefault"
            :autosize="{ minRows: 10, maxRows: 24 }"
            class="mono-font"
            :placeholder="t('scriptEditor.placeholderDefault')"
            @update:value="emit('update:scriptDefault', $event)"
            @keydown="(e: KeyboardEvent) => handleTabKey(e, scriptDefault, 'update:scriptDefault')"
          />
        </NTabPane>

        <NTabPane name="linux" tab="Linux (sh/bash)">
          <NInput
            type="textarea"
            :value="scriptLinux"
            :autosize="{ minRows: 10, maxRows: 24 }"
            class="mono-font"
            :placeholder="t('scriptEditor.placeholderLinux')"
            @update:value="emit('update:scriptLinux', $event)"
            @keydown="(e: KeyboardEvent) => handleTabKey(e, scriptLinux, 'update:scriptLinux')"
          />
        </NTabPane>

        <NTabPane name="darwin" tab="macOS (sh/zsh)">
          <NInput
            type="textarea"
            :value="scriptDarwin"
            :autosize="{ minRows: 10, maxRows: 24 }"
            class="mono-font"
            :placeholder="t('scriptEditor.placeholderDarwin')"
            @update:value="emit('update:scriptDarwin', $event)"
            @keydown="(e: KeyboardEvent) => handleTabKey(e, scriptDarwin, 'update:scriptDarwin')"
          />
        </NTabPane>

        <NTabPane name="windows" tab="Windows (cmd/powershell)">
          <NAlert type="info" :show-icon="true" style="margin-bottom: 8px">
            {{ t('scriptEditor.windowsAlert') }}
          </NAlert>
          <NInput
            type="textarea"
            :value="scriptWindows"
            :autosize="{ minRows: 10, maxRows: 24 }"
            class="mono-font"
            :placeholder="t('scriptEditor.placeholderWindows')"
            @update:value="emit('update:scriptWindows', $event)"
            @keydown="(e: KeyboardEvent) => handleTabKey(e, scriptWindows, 'update:scriptWindows')"
          />
        </NTabPane>
      </NTabs>
    </NSpace>
  </NCard>
</template>
