<script setup lang="ts">
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NButton,
  NCard,
  NDescriptions,
  NDescriptionsItem,
  NGi,
  NGrid,
  NIcon,
  NList,
  NListItem,
  NPageHeader,
  NPopconfirm,
  NSpace,
  NSpin,
  NTag,
  NText,
  NThing,
  useMessage,
} from 'naive-ui'
import { RotateCcw, Square } from 'lucide-vue-next'
import { api, buildExecutionWSURL } from '../api'
import LogViewer from '../components/LogViewer.vue'
import StatusTag from '../components/StatusTag.vue'
import { useI18n } from '../i18n'
import type { Execution, StreamEvent } from '../types'
import { formatDuration, formatTime, modeLabel, osLabel, triggerTypeLabel } from '../utils/format'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { t } = useI18n()

const execID = computed(() => route.params.id as string)
const loading = ref(true)
const exec = ref<Execution | null>(null)
const selectedTarget = ref<string>('')
const logs = reactive<Record<string, string>>({})
let ws: WebSocket | null = null

const isRunning = computed(() => exec.value?.status === 'running' || exec.value?.status === 'pending')
const hasFailedNodes = computed(() =>
  (exec.value?.node_executions || []).some((ne) =>
    ['failed', 'timeout', 'cancelled', 'interrupted', 'skipped'].includes(ne.status),
  ),
)

const activeTitle = computed(() => {
  if (selectedTarget.value === 'pre') return t('executionDetail.preStepTitle')
  const ne = exec.value?.node_executions?.find((n) => n.id === selectedTarget.value)
  if (ne) return `${ne.node_name} (${osLabel(ne.os_type)} / ${ne.shell})`
  return t('executionDetail.defaultLogTitle')
})

const activeLog = computed(() => logs[selectedTarget.value] || '')

async function loadExecution() {
  loading.value = true
  try {
    const data = await api.get<Execution>(`/api/v1/executions/${execID.value}`)
    exec.value = data
    if (!selectedTarget.value) {
      if (data.pre_status) selectedTarget.value = 'pre'
      else if (data.node_executions?.length) selectedTarget.value = data.node_executions[0].id
    }
    connectWS()
  } catch (e: any) {
    message.error(e.message || t('executionDetail.loadFailed'))
  } finally {
    loading.value = false
  }
}

function connectWS() {
  if (ws) {
    ws.close()
    ws = null
  }
  ws = new WebSocket(buildExecutionWSURL(execID.value))
  ws.onmessage = (evt) => {
    try {
      const ev = JSON.parse(evt.data) as StreamEvent
      if (!ev || ev.type === 'ping') return
      if (ev.type === 'log' && ev.target && ev.data) {
        logs[ev.target] = (logs[ev.target] || '') + ev.data
      } else if (ev.type === 'pre_status' && exec.value) {
        exec.value.pre_status = ev.status || exec.value.pre_status
        if (ev.exit_code !== undefined) exec.value.pre_exit_code = ev.exit_code
        if (ev.error_msg !== undefined) exec.value.pre_error = ev.error_msg
      } else if (ev.type === 'node_status' && exec.value && ev.node_exec_id) {
        const ne = exec.value.node_executions?.find((n) => n.id === ev.node_exec_id)
        if (ne) {
          if (ev.status) ne.status = ev.status
          if (ev.shell) ne.shell = ev.shell
          if (ev.exit_code !== undefined) ne.exit_code = ev.exit_code
          if (ev.error_msg !== undefined) ne.error_msg = ev.error_msg
          if (ev.duration_ms !== undefined) ne.duration_ms = ev.duration_ms
        }
      } else if (ev.type === 'exec_status' && exec.value) {
        if (ev.status) exec.value.status = ev.status
        if (ev.success_nodes !== undefined) exec.value.success_nodes = ev.success_nodes
        if (ev.failed_nodes !== undefined) exec.value.failed_nodes = ev.failed_nodes
        if (ev.duration_ms !== undefined) exec.value.duration_ms = ev.duration_ms
      }
    } catch {
      // ignore malformed
    }
  }
}

onMounted(loadExecution)
onUnmounted(() => {
  if (ws) ws.close()
})

async function onCancel() {
  try {
    await api.post(`/api/v1/executions/${execID.value}/cancel`)
    message.info(t('executionDetail.cancelSent'))
  } catch (e: any) {
    message.error(e.message || t('executionDetail.cancelFailed'))
  }
}

async function onRetryFailed() {
  try {
    const nextExec = await api.post<Execution>(`/api/v1/executions/${execID.value}/retry-failed`)
    message.success(t('executionDetail.retryStarted'))
    router.push(`/executions/${nextExec.id}`)
    setTimeout(() => {
      Object.keys(logs).forEach((k) => delete logs[k])
      selectedTarget.value = ''
      loadExecution()
    }, 50)
  } catch (e: any) {
    message.error(e.message || t('executionDetail.retryFailed'))
  }
}
</script>

<template>
  <NSpin :show="loading">
    <NSpace vertical :size="16">
      <NPageHeader
        :title="exec ? `${exec.job_name}` : t('executionDetail.title')"
        :subtitle="exec?.id"
        @back="router.push('/executions')"
      >
        <template #extra>
          <NSpace align="center">
            <StatusTag v-if="exec" :status="exec.status" size="medium" />
            <NPopconfirm v-if="isRunning" @positive-click="onCancel">
              <template #trigger>
                <NButton type="error" secondary size="small">
                  <template #icon><NIcon :size="14"><Square /></NIcon></template>
                  {{ t('executionDetail.cancelBtn') }}
                </NButton>
              </template>
              {{ t('executionDetail.cancelConfirm') }}
            </NPopconfirm>
            <NButton
              v-if="!isRunning && hasFailedNodes"
              type="warning"
              size="small"
              @click="onRetryFailed"
            >
              <template #icon><NIcon :size="14"><RotateCcw /></NIcon></template>
              {{ t('executionDetail.retryBtn') }}
            </NButton>
          </NSpace>
        </template>
      </NPageHeader>

      <NCard v-if="exec" size="small">
        <NDescriptions :column="4" size="small" label-placement="top">
          <NDescriptionsItem :label="t('executionDetail.triggerType')">
            <NTag size="small" :bordered="false">{{ triggerTypeLabel(exec.trigger_type) }}</NTag>
            <NText depth="3" style="font-size: 12px; margin-left: 6px">{{ exec.trigger_source }}</NText>
          </NDescriptionsItem>
          <NDescriptionsItem :label="t('executionDetail.nodeSummary')">
            {{ t('executionDetail.nodeSummaryValue', { success: exec.success_nodes, failed: exec.failed_nodes, total: exec.total_nodes }) }}
          </NDescriptionsItem>
          <NDescriptionsItem :label="t('executionDetail.startedAt')">{{ formatTime(exec.started_at) }}</NDescriptionsItem>
          <NDescriptionsItem :label="t('executionDetail.totalDuration')">{{ formatDuration(exec.duration_ms) }}</NDescriptionsItem>
          <NDescriptionsItem v-if="Object.keys(exec.params || {}).length" :label="t('executionDetail.params')" :span="4">
            <NSpace :size="6" wrap>
              <NTag v-for="(v, k) in exec.params" :key="k" size="small" :bordered="false" type="info">
                {{ k }}={{ v }}
              </NTag>
            </NSpace>
          </NDescriptionsItem>
        </NDescriptions>
      </NCard>

      <NGrid :cols="4" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
        <NGi span="4 l:1">
          <NCard :title="t('executionDetail.stepsCard')" size="small" content-style="padding: 4px 8px;">
            <NList hoverable clickable>
              <NListItem
                v-if="exec?.pre_status"
                :style="selectedTarget === 'pre' ? 'background:#eff6ff;border-radius:6px' : ''"
                @click="selectedTarget = 'pre'"
              >
                <NThing :title="t('executionDetail.preStepShort')" :description="t('executionDetail.preStepDesc')">
                  <template #header-extra>
                    <StatusTag :status="exec.pre_status" />
                  </template>
                </NThing>
              </NListItem>

              <NListItem
                v-for="ne in exec?.node_executions || []"
                :key="ne.id"
                :style="selectedTarget === ne.id ? 'background:#eff6ff;border-radius:6px' : ''"
                @click="selectedTarget = ne.id"
              >
                <NThing
                  :title="ne.node_name"
                  :description="`${osLabel(ne.os_type)} / ${modeLabel(ne.node_mode)} · ${ne.shell || '-'} · ${formatDuration(ne.duration_ms)}`"
                >
                  <template #header-extra>
                    <StatusTag :status="ne.status" />
                  </template>
                </NThing>
              </NListItem>
            </NList>
          </NCard>
        </NGi>

        <NGi span="4 l:3">
          <LogViewer
            :title="activeTitle"
            :content="activeLog"
            :filename="`${exec?.id || 'run'}-${selectedTarget}.log`"
          />
        </NGi>
      </NGrid>
    </NSpace>
  </NSpin>
</template>
