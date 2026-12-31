<script setup lang="ts">
import { computed } from 'vue'
import {
  NAlert,
  NButton,
  NCode,
  NDescriptions,
  NDescriptionsItem,
  NIcon,
  NModal,
  NSpace,
  NTabPane,
  NTabs,
  NText,
  useMessage,
} from 'naive-ui'
import { Copy } from 'lucide-vue-next'
import type { Job } from '../types'
import { copyText } from '../utils/format'

const props = defineProps<{
  show: boolean
  job: Job | null
}>()

const emit = defineEmits<{ 'update:show': [v: boolean] }>()
const message = useMessage()

const endpoint = computed(() => {
  if (!props.job) return ''
  return `${window.location.origin}/api/v1/trigger/${props.job.id}`
})

const sampleParams = computed(() => {
  const obj: Record<string, string> = {}
  for (const p of props.job?.params || []) {
    obj[p.key] = p.default_value || 'value'
  }
  return obj
})

const curlAsync = computed(() => {
  if (!props.job) return ''
  const body = JSON.stringify({ params: sampleParams.value })
  return `curl -X POST "${endpoint.value}" \\\n  -H "X-Deploy-Token: ${props.job.webhook_token}" \\\n  -H "Content-Type: application/json" \\\n  -d '${body}'`
})

const curlSync = computed(() => {
  if (!props.job) return ''
  const body = JSON.stringify({ params: sampleParams.value, wait: true, wait_sec: 120 })
  return `curl -X POST "${endpoint.value}" \\\n  -H "X-Deploy-Token: ${props.job.webhook_token}" \\\n  -H "Content-Type: application/json" \\\n  -d '${body}'`
})

const curlStatus = computed(() => {
  if (!props.job) return ''
  return `curl "${endpoint.value}/executions/<RUN_ID>?include_logs=true" \\\n  -H "X-Deploy-Token: ${props.job.webhook_token}"`
})

async function copy(text: string) {
  const ok = await copyText(text)
  if (ok) message.success('已复制到剪贴板')
}
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    :title="`API / Webhook 调用 - ${job?.name || ''}`"
    style="width: 720px; max-width: 94vw"
    @update:show="emit('update:show', $event)"
  >
    <NSpace v-if="job" vertical :size="14">
      <NAlert v-if="!job.webhook_enabled" type="warning" :show-icon="true">
        此任务当前已关闭 API Webhook 触发，请在「编辑任务」中开启。
      </NAlert>
      <NAlert v-if="job.has_hmac_secret" type="info" :show-icon="true">
        已开启 HMAC-SHA256 签名校验，外部请求需携带请求头 <code>X-Signature-256: sha256=&lt;hex&gt;</code>。
      </NAlert>

      <NDescriptions :column="1" bordered size="small" label-placement="left">
        <NDescriptionsItem label="触发地址">
          <NText code>{{ endpoint }}</NText>
        </NDescriptionsItem>
        <NDescriptionsItem label="专属 Token">
          <NSpace align="center">
            <NText code>{{ job.webhook_token }}</NText>
            <NButton size="tiny" secondary @click="copy(job.webhook_token)">复制 Token</NButton>
          </NSpace>
        </NDescriptionsItem>
        <NDescriptionsItem label="IP 白名单">
          {{ job.webhook_ip_whitelist || '不限制（建议在公网场景配置 CI IP）' }}
        </NDescriptionsItem>
      </NDescriptions>

      <NTabs type="segment" animated>
        <NTabPane name="async" tab="异步触发 (推荐)">
          <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
            <NText depth="3" style="font-size: 12px">立即返回 202 与 run_id，适合长耗时部署</NText>
            <NButton size="tiny" secondary @click="copy(curlAsync)">
              <template #icon><NIcon :size="12"><Copy /></NIcon></template>
              复制 curl
            </NButton>
          </NSpace>
          <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
            <NCode :code="curlAsync" />
          </div>
        </NTabPane>

        <NTabPane name="sync" tab="同步等待结果">
          <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
            <NText depth="3" style="font-size: 12px">等待任务执行完成后直接返回最终结果 JSON</NText>
            <NButton size="tiny" secondary @click="copy(curlSync)">
              <template #icon><NIcon :size="12"><Copy /></NIcon></template>
              复制 curl
            </NButton>
          </NSpace>
          <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
            <NCode :code="curlSync" />
          </div>
        </NTabPane>

        <NTabPane name="poll" tab="查询状态与日志">
          <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
            <NText depth="3" style="font-size: 12px">供 GitHub Actions / GitLab CI 轮询状态与各节点日志</NText>
            <NButton size="tiny" secondary @click="copy(curlStatus)">
              <template #icon><NIcon :size="12"><Copy /></NIcon></template>
              复制 curl
            </NButton>
          </NSpace>
          <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
            <NCode :code="curlStatus" />
          </div>
        </NTabPane>
      </NTabs>
    </NSpace>
  </NModal>
</template>
