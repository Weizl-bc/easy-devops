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
import { useI18n } from '../i18n'
import type { Job } from '../types'
import { copyText } from '../utils/format'

const props = defineProps<{
  show: boolean
  job: Job | null
}>()

const emit = defineEmits<{ 'update:show': [v: boolean] }>()
const message = useMessage()
const { t } = useI18n()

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
  if (ok) message.success(t('common.copied'))
}
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    :title="t('webhookModal.title', { name: job?.name || '' })"
    style="width: 720px; max-width: 94vw"
    @update:show="emit('update:show', $event)"
  >
    <NSpace v-if="job" vertical :size="14">
      <NAlert v-if="!job.webhook_enabled" type="warning" :show-icon="true">
        {{ t('webhookModal.disabledAlert') }}
      </NAlert>
      <NAlert v-if="job.has_hmac_secret" type="info" :show-icon="true">
        {{ t('webhookModal.hmacAlert') }}
      </NAlert>

      <NDescriptions :column="1" bordered size="small" label-placement="left">
        <NDescriptionsItem :label="t('webhookModal.endpoint')">
          <NText code>{{ endpoint }}</NText>
        </NDescriptionsItem>
        <NDescriptionsItem :label="t('webhookModal.token')">
          <NSpace align="center">
            <NText code>{{ job.webhook_token }}</NText>
            <NButton size="tiny" secondary @click="copy(job.webhook_token)">{{ t('webhookModal.copyToken') }}</NButton>
          </NSpace>
        </NDescriptionsItem>
        <NDescriptionsItem :label="t('webhookModal.ipWhitelist')">
          {{ job.webhook_ip_whitelist || t('webhookModal.ipUnlimited') }}
        </NDescriptionsItem>
      </NDescriptions>

      <NTabs type="segment" animated>
        <NTabPane name="async" :tab="t('webhookModal.tabAsync')">
          <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
            <NText depth="3" style="font-size: 12px">{{ t('webhookModal.asyncHint') }}</NText>
            <NButton size="tiny" secondary @click="copy(curlAsync)">
              <template #icon><NIcon :size="12"><Copy /></NIcon></template>
              {{ t('webhookModal.copyCurl') }}
            </NButton>
          </NSpace>
          <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
            <NCode :code="curlAsync" />
          </div>
        </NTabPane>

        <NTabPane name="sync" :tab="t('webhookModal.tabSync')">
          <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
            <NText depth="3" style="font-size: 12px">{{ t('webhookModal.syncHint') }}</NText>
            <NButton size="tiny" secondary @click="copy(curlSync)">
              <template #icon><NIcon :size="12"><Copy /></NIcon></template>
              {{ t('webhookModal.copyCurl') }}
            </NButton>
          </NSpace>
          <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
            <NCode :code="curlSync" />
          </div>
        </NTabPane>

        <NTabPane name="poll" :tab="t('webhookModal.tabPoll')">
          <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
            <NText depth="3" style="font-size: 12px">{{ t('webhookModal.pollHint') }}</NText>
            <NButton size="tiny" secondary @click="copy(curlStatus)">
              <template #icon><NIcon :size="12"><Copy /></NIcon></template>
              {{ t('webhookModal.copyCurl') }}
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
