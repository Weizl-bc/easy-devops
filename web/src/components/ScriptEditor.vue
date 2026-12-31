<script setup lang="ts">
import { ref } from 'vue'
import { NAlert, NButton, NCard, NInput, NSpace, NTabPane, NTabs, NTag, NText } from 'naive-ui'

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
  <NCard size="small" :bordered="true" title="跨平台部署脚本">
    <template #header-extra>
      <NText depth="3" style="font-size: 12px">
        优先匹配目标系统专属脚本，留空时回退至默认脚本
      </NText>
    </template>

    <NSpace vertical :size="10">
      <NSpace align="center" :size="6" wrap>
        <NText depth="3" style="font-size: 12px">点击插入变量：</NText>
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
        <NTabPane name="default" tab="默认通用">
          <NInput
            type="textarea"
            :value="scriptDefault"
            :autosize="{ minRows: 10, maxRows: 24 }"
            class="mono-font"
            placeholder="#!/bin/sh&#10;set -e&#10;echo &quot;正在部署 $EASY_JOB_NAME 到 $EASY_NODE_NAME ...&quot;"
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
            placeholder="#!/bin/sh&#10;set -e&#10;# 留空则使用“默认通用”脚本&#10;# curl -fsSL &quot;$EASY_ARTIFACT_BASE_URL/app.tar.gz&quot; -o /tmp/app.tar.gz"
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
            placeholder="#!/bin/sh&#10;set -e&#10;# 留空则使用“默认通用”脚本"
            @update:value="emit('update:scriptDarwin', $event)"
            @keydown="(e: KeyboardEvent) => handleTabKey(e, scriptDarwin, 'update:scriptDarwin')"
          />
        </NTabPane>

        <NTabPane name="windows" tab="Windows (cmd/powershell)">
          <NAlert type="info" :show-icon="true" style="margin-bottom: 8px">
            Windows 下会自动按节点默认 Shell 执行（CMD 自动转 CRLF + UTF-8 防乱码，PowerShell 自动设置输出编码为 UTF-8）。
          </NAlert>
          <NInput
            type="textarea"
            :value="scriptWindows"
            :autosize="{ minRows: 10, maxRows: 24 }"
            class="mono-font"
            placeholder="echo Deploying %EASY_JOB_NAME% on %EASY_NODE_NAME%&#10;REM PowerShell 示例: Invoke-WebRequest &quot;$env:EASY_ARTIFACT_BASE_URL/app.zip&quot; -OutFile app.zip"
            @update:value="emit('update:scriptWindows', $event)"
            @keydown="(e: KeyboardEvent) => handleTabKey(e, scriptWindows, 'update:scriptWindows')"
          />
        </NTabPane>
      </NTabs>
    </NSpace>
  </NCard>
</template>
