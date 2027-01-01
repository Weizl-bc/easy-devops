<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NAlert,
  NButton,
  NCard,
  NCheckbox,
  NCheckboxGroup,
  NDynamicInput,
  NForm,
  NFormItem,
  NGi,
  NGrid,
  NIcon,
  NInput,
  NInputNumber,
  NPageHeader,
  NPopconfirm,
  NRadioButton,
  NRadioGroup,
  NSelect,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
  NText,
  useMessage,
} from 'naive-ui'
import { KeyRound, Save } from 'lucide-vue-next'
import { api } from '../api'
import ScriptEditor from '../components/ScriptEditor.vue'
import { useI18n } from '../i18n'
import type { Job, JobUpsertPayload, Node, NotificationChannel } from '../types'
import { formatTime, modeLabel, notifyTypeLabel, osLabel } from '../utils/format'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const { t } = useI18n()

const jobId = computed(() => route.params.id as string | undefined)
const isEdit = computed(() => !!jobId.value)
const loading = ref(false)
const saving = ref(false)

const nodes = ref<Node[]>([])
const channels = ref<NotificationChannel[]>([])
const existingJob = ref<Job | null>(null)
const cronPreview = ref<{ valid: boolean; next_run?: string; error?: string } | null>(null)

const form = reactive<JobUpsertPayload>({
  name: '',
  description: '',
  target_node_ids: [],
  target_tags: [],
  strategy: 'parallel',
  fail_fast: false,
  allow_concurrent: false,
  detached: false,
  timeout_sec: 600,
  work_dir: '',
  shell_override: '',
  script_default: '',
  script_linux: '',
  script_darwin: '',
  script_windows: '',
  pre_script_enabled: false,
  pre_script: '',
  params: [],
  env_vars: [],
  webhook_enabled: true,
  webhook_hmac_secret: '',
  webhook_ip_whitelist: '',
  cron_enabled: false,
  cron_expr: '',
  notify_channel_ids: [],
  notify_on: ['failed', 'partial_failed', 'timeout'],
})

const nodeOptions = computed(() =>
  nodes.value.map((n) => ({
    label: `${n.name} (${osLabel(n.os_type)} / ${modeLabel(n.mode)})`,
    value: n.id,
  })),
)

const tagOptions = computed(() => {
  const set = new Set<string>()
  for (const n of nodes.value) {
    for (const t of n.tags || []) set.add(t)
  }
  return Array.from(set).map((t) => ({ label: t, value: t }))
})

const channelOptions = computed(() =>
  channels.value.map((c) => ({
    label: `${c.name} (${notifyTypeLabel(c.type)})`,
    value: c.id,
  })),
)

const shellOptions = computed(() => [
  { label: t('jobEditor.shellAuto'), value: '' },
  { label: 'sh', value: 'sh' },
  { label: 'bash', value: 'bash' },
  { label: 'zsh', value: 'zsh' },
  { label: 'cmd (Windows)', value: 'cmd' },
  { label: 'powershell (Windows)', value: 'powershell' },
])

const paramKeys = computed(() =>
  (form.params || []).map((p) => p.key.trim()).filter(Boolean),
)

const cronPresets = computed(() => [
  { label: t('jobEditor.cronHourly'), expr: '0 * * * *' },
  { label: t('jobEditor.cronDaily'), expr: '0 2 * * *' },
  { label: t('jobEditor.cronWorkday'), expr: '0 9 * * 1-5' },
  { label: t('jobEditor.cronWeekly'), expr: '0 3 * * 1' },
])

onMounted(async () => {
  loading.value = true
  try {
    const [ns, cs] = await Promise.all([
      api.get<Node[]>('/api/v1/nodes'),
      api.get<NotificationChannel[]>('/api/v1/notifications'),
    ])
    nodes.value = ns
    channels.value = cs
    if (jobId.value) {
      const j = await api.get<Job>(`/api/v1/jobs/${jobId.value}`)
      existingJob.value = j
      Object.assign(form, {
        name: j.name,
        description: j.description,
        target_node_ids: [...(j.target_node_ids || [])],
        target_tags: [...(j.target_tags || [])],
        strategy: j.strategy || 'parallel',
        fail_fast: j.fail_fast,
        allow_concurrent: j.allow_concurrent,
        detached: !!j.detached,
        timeout_sec: j.timeout_sec || 600,
        work_dir: j.work_dir || '',
        shell_override: j.shell_override || '',
        script_default: j.script_default || '',
        script_linux: j.script_linux || '',
        script_darwin: j.script_darwin || '',
        script_windows: j.script_windows || '',
        pre_script_enabled: j.pre_script_enabled,
        pre_script: j.pre_script || '',
        params: (j.params || []).map((p) => ({ ...p })),
        env_vars: (j.env_vars || []).map((ev) => ({ ...ev })),
        webhook_enabled: j.webhook_enabled,
        webhook_hmac_secret: '',
        webhook_ip_whitelist: j.webhook_ip_whitelist || '',
        cron_enabled: j.cron_enabled,
        cron_expr: j.cron_expr || '',
        notify_channel_ids: [...(j.notify_channel_ids || [])],
        notify_on: [...(j.notify_on || [])],
      })
      if (form.cron_expr) {
        validateCron()
      }
    }
  } catch (e: any) {
    message.error(e.message || t('common.loadFailed'))
  } finally {
    loading.value = false
  }
})

async function validateCron() {
  if (!form.cron_expr.trim()) {
    cronPreview.value = null
    return
  }
  try {
    cronPreview.value = await api.post('/api/v1/cron/validate', { expr: form.cron_expr })
  } catch {
    cronPreview.value = null
  }
}

async function onResetToken() {
  if (!jobId.value) return
  try {
    const j = await api.post<Job>(`/api/v1/jobs/${jobId.value}/reset-token`)
    existingJob.value = j
    message.success(t('jobEditor.tokenReset'))
  } catch (e: any) {
    message.error(e.message || t('common.resetFailed'))
  }
}

async function onSave() {
  if (!form.name.trim()) {
    message.warning(t('jobEditor.nameRequired'))
    return
  }
  if (form.target_node_ids.length === 0 && form.target_tags.length === 0) {
    message.warning(t('jobEditor.targetRequired'))
    return
  }
  saving.value = true
  try {
    if (jobId.value) {
      await api.put(`/api/v1/jobs/${jobId.value}`, form)
      message.success(t('jobEditor.updated'))
    } else {
      await api.post('/api/v1/jobs', form)
      message.success(t('jobEditor.created'))
    }
    router.push('/jobs')
  } catch (e: any) {
    message.error(e.message || t('common.saveFailed'))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <NSpin :show="loading">
    <NSpace vertical :size="16">
      <NPageHeader :title="isEdit ? t('jobEditor.titleEdit', { name: existingJob?.name || '' }) : t('jobEditor.titleNew')" @back="router.push('/jobs')">
        <template #extra>
          <NSpace>
            <NButton @click="router.push('/jobs')">{{ t('common.cancel') }}</NButton>
            <NButton type="primary" :loading="saving" @click="onSave">
              <template #icon><NIcon :size="14"><Save /></NIcon></template>
              {{ t('jobEditor.saveJob') }}
            </NButton>
          </NSpace>
        </template>
      </NPageHeader>

      <NForm label-placement="top" :model="form">
        <NSpace vertical :size="16">
          <NCard :title="t('jobEditor.basicCard')" size="small">
            <NGrid :cols="2" :x-gap="16">
              <NGi>
                <NFormItem :label="t('jobEditor.name')" required>
                  <NInput v-model:value="form.name" :placeholder="t('jobEditor.namePlaceholder')" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem :label="t('jobEditor.description')">
                  <NInput v-model:value="form.description" :placeholder="t('jobEditor.descPlaceholder')" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem :label="t('jobEditor.targetNodes')">
                  <NSelect
                    v-model:value="form.target_node_ids"
                    multiple
                    filterable
                    :placeholder="t('jobEditor.targetNodesPlaceholder')"
                    :options="nodeOptions"
                  />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem :label="t('jobEditor.targetTags')">
                  <NSelect
                    v-model:value="form.target_tags"
                    multiple
                    filterable
                    tag
                    :placeholder="t('jobEditor.targetTagsPlaceholder')"
                    :options="tagOptions"
                  />
                </NFormItem>
              </NGi>
            </NGrid>
          </NCard>

          <NCard :title="t('jobEditor.strategyCard')" size="small">
            <NGrid :cols="4" :x-gap="16" responsive="screen" item-responsive>
              <NGi span="4 m:2 l:1">
                <NFormItem :label="t('jobEditor.strategy')">
                  <NRadioGroup v-model:value="form.strategy">
                    <NRadioButton value="parallel">{{ t('jobEditor.parallel') }}</NRadioButton>
                    <NRadioButton value="serial">{{ t('jobEditor.serial') }}</NRadioButton>
                  </NRadioGroup>
                </NFormItem>
              </NGi>
              <NGi span="4 m:2 l:1">
                <NFormItem :label="t('jobEditor.timeout')">
                  <NInputNumber v-model:value="form.timeout_sec" :min="10" :max="86400" style="width: 100%" />
                </NFormItem>
              </NGi>
              <NGi span="4 m:2 l:1">
                <NFormItem :label="t('jobEditor.shellOverride')">
                  <NSelect v-model:value="form.shell_override" :options="shellOptions" />
                </NFormItem>
              </NGi>
              <NGi span="4 m:2 l:1">
                <NFormItem :label="t('jobEditor.workDir')">
                  <NInput v-model:value="form.work_dir" :placeholder="t('jobEditor.workDirPlaceholder')" />
                </NFormItem>
              </NGi>
            </NGrid>
            <NSpace :size="24" wrap>
              <NSpace align="center" :size="8">
                <NSwitch v-model:value="form.fail_fast" />
                <NText>{{ t('jobEditor.failFast') }}</NText>
              </NSpace>
              <NSpace align="center" :size="8">
                <NSwitch v-model:value="form.allow_concurrent" />
                <NText>{{ t('jobEditor.allowConcurrent') }}</NText>
              </NSpace>
              <NSpace align="center" :size="8">
                <NSwitch v-model:value="form.detached" />
                <NText>{{ t('jobEditor.detached') }}</NText>
              </NSpace>
            </NSpace>
            <NAlert v-if="form.detached" type="info" :show-icon="true" style="margin-top: 12px">
              {{ t('jobEditor.detachedHint') }}
            </NAlert>
          </NCard>

          <NCard :title="t('jobEditor.preScriptCard')" size="small">
            <template #header-extra>
              <NSwitch v-model:value="form.pre_script_enabled" />
            </template>
            <NSpace v-if="form.pre_script_enabled" vertical :size="10">
              <NAlert type="info" :show-icon="true">
                {{ t('jobEditor.preScriptAlert') }}
              </NAlert>
              <NInput
                v-model:value="form.pre_script"
                type="textarea"
                :autosize="{ minRows: 5, maxRows: 12 }"
                class="mono-font"
                :placeholder="t('jobEditor.preScriptPlaceholder')"
              />
            </NSpace>
            <NText v-else depth="3">
              {{ t('jobEditor.preScriptDisabledHint') }}
            </NText>
          </NCard>

          <ScriptEditor
            v-model:script-default="form.script_default"
            v-model:script-linux="form.script_linux"
            v-model:script-darwin="form.script_darwin"
            v-model:script-windows="form.script_windows"
            :param-keys="paramKeys"
            :has-artifacts="form.pre_script_enabled"
          />

          <NGrid :cols="2" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
            <NGi span="2 l:1">
              <NCard :title="t('jobEditor.paramsCard')" size="small">
                <NDynamicInput
                  v-model:value="form.params"
                  :on-create="() => ({ key: '', label: '', default_value: '', required: false, description: '' })"
                >
                  <template #default="{ value }">
                    <NSpace style="width: 100%" :size="8" align="center" wrap>
                      <NInput v-model:value="value.key" :placeholder="t('jobEditor.paramKey')" style="width: 130px" />
                      <NInput v-model:value="value.label" :placeholder="t('jobEditor.paramLabel')" style="width: 110px" />
                      <NInput v-model:value="value.default_value" :placeholder="t('jobEditor.paramDefault')" style="width: 120px" />
                      <NCheckbox v-model:checked="value.required">{{ t('jobEditor.paramRequired') }}</NCheckbox>
                    </NSpace>
                  </template>
                </NDynamicInput>
              </NCard>
            </NGi>

            <NGi span="2 l:1">
              <NCard :title="t('jobEditor.envCard')" size="small">
                <NDynamicInput
                  v-model:value="form.env_vars"
                  :on-create="() => ({ key: '', value: '', secret: false, has_value: false })"
                >
                  <template #default="{ value }">
                    <NSpace style="width: 100%" :size="8" align="center" wrap>
                      <NInput v-model:value="value.key" :placeholder="t('jobEditor.envKey')" style="width: 140px" />
                      <NInput
                        v-model:value="value.value"
                        :type="value.secret ? 'password' : 'text'"
                        show-password-on="click"
                        :placeholder="value.secret && value.has_value ? t('jobEditor.envValueKeep') : t('jobEditor.envValue')"
                        style="width: 180px"
                      />
                      <NCheckbox v-model:checked="value.secret">{{ t('jobEditor.envSecret') }}</NCheckbox>
                    </NSpace>
                  </template>
                </NDynamicInput>
              </NCard>
            </NGi>
          </NGrid>

          <NCard :title="t('jobEditor.webhookCard')" size="small">
            <template #header-extra>
              <NSwitch v-model:value="form.webhook_enabled" />
            </template>
            <NGrid v-if="form.webhook_enabled" :cols="2" :x-gap="16">
              <NGi v-if="isEdit && existingJob">
                <NFormItem :label="t('jobEditor.webhookToken')">
                  <NSpace align="center" style="width: 100%">
                    <NInput :value="existingJob.webhook_token" readonly style="flex: 1" />
                    <NPopconfirm @positive-click="onResetToken">
                      <template #trigger>
                        <NButton secondary type="warning">
                          <template #icon><NIcon :size="14"><KeyRound /></NIcon></template>
                          {{ t('common.reset') }}
                        </NButton>
                      </template>
                      {{ t('jobEditor.webhookResetConfirm') }}
                    </NPopconfirm>
                  </NSpace>
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem
                  :label="existingJob?.has_hmac_secret ? t('jobEditor.hmacLabelKeep') : t('jobEditor.hmacLabel')"
                >
                  <NInput
                    v-model:value="form.webhook_hmac_secret"
                    type="password"
                    show-password-on="click"
                    :placeholder="t('jobEditor.hmacPlaceholder')"
                  />
                </NFormItem>
              </NGi>
              <NGi :span="2">
                <NFormItem :label="t('jobEditor.ipWhitelist')">
                  <NInput v-model:value="form.webhook_ip_whitelist" :placeholder="t('jobEditor.ipWhitelistPlaceholder')" />
                </NFormItem>
              </NGi>
            </NGrid>
          </NCard>

          <NGrid :cols="2" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
            <NGi span="2 l:1">
              <NCard :title="t('jobEditor.cronCard')" size="small">
                <template #header-extra>
                  <NSwitch v-model:value="form.cron_enabled" />
                </template>
                <NSpace v-if="form.cron_enabled" vertical :size="10">
                  <NSpace align="center" :size="8">
                    <NInput
                      v-model:value="form.cron_expr"
                      :placeholder="t('jobEditor.cronPlaceholder')"
                      style="width: 240px"
                      @blur="validateCron"
                    />
                    <NButton size="small" secondary @click="validateCron">{{ t('common.validate') }}</NButton>
                  </NSpace>
                  <NSpace :size="6" wrap>
                    <NTag
                      v-for="p in cronPresets"
                      :key="p.expr"
                      size="small"
                      class="cursor-pointer"
                      @click="() => { form.cron_expr = p.expr; validateCron() }"
                    >
                      {{ p.label }} ({{ p.expr }})
                    </NTag>
                  </NSpace>
                  <NText v-if="cronPreview?.valid" type="success" style="font-size: 12px">
                    {{ t('jobEditor.cronNextRun', { time: formatTime(cronPreview.next_run) }) }}
                  </NText>
                  <NText v-else-if="cronPreview && !cronPreview.valid" type="error" style="font-size: 12px">
                    {{ t('jobEditor.cronError', { error: cronPreview.error || '' }) }}
                  </NText>
                </NSpace>
                <NText v-else depth="3">{{ t('jobEditor.cronDisabledHint') }}</NText>
              </NCard>
            </NGi>

            <NGi span="2 l:1">
              <NCard :title="t('jobEditor.notifyCard')" size="small">
                <NFormItem :label="t('jobEditor.notifyChannels')">
                  <NSelect
                    v-model:value="form.notify_channel_ids"
                    multiple
                    :placeholder="t('jobEditor.notifyChannelsPlaceholder')"
                    :options="channelOptions"
                  />
                </NFormItem>
                <NFormItem :label="t('jobEditor.notifyOn')">
                  <NCheckboxGroup v-model:value="form.notify_on">
                    <NSpace>
                      <NCheckbox value="success">{{ t('status.success') }}</NCheckbox>
                      <NCheckbox value="failed">{{ t('status.failed') }}</NCheckbox>
                      <NCheckbox value="partial_failed">{{ t('status.partial_failed') }}</NCheckbox>
                      <NCheckbox value="timeout">{{ t('status.timeout') }}</NCheckbox>
                      <NCheckbox value="cancelled">{{ t('status.cancelled') }}</NCheckbox>
                    </NSpace>
                  </NCheckboxGroup>
                </NFormItem>
              </NCard>
            </NGi>
          </NGrid>
        </NSpace>
      </NForm>
    </NSpace>
  </NSpin>
</template>
