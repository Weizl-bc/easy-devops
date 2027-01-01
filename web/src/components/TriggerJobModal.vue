<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  NAlert,
  NButton,
  NCheckbox,
  NCheckboxGroup,
  NForm,
  NFormItem,
  NInput,
  NModal,
  NSpace,
  NText,
  useMessage,
} from 'naive-ui'
import { api } from '../api'
import { useI18n } from '../i18n'
import type { Execution, Job, Node } from '../types'
import { modeLabel, osLabel } from '../utils/format'

const props = defineProps<{
  show: boolean
  job: Job | null
}>()

const emit = defineEmits<{
  'update:show': [v: boolean]
  triggered: [exec: Execution]
}>()

const router = useRouter()
const message = useMessage()
const { t } = useI18n()
const triggering = ref(false)
const allNodes = ref<Node[]>([])
const paramValues = reactive<Record<string, string>>({})
const selectedNodeIDs = ref<string[]>([])
const useOverrideNodes = ref(false)

watch(
  () => props.show,
  async (val) => {
    if (!val || !props.job) return
    Object.keys(paramValues).forEach((k) => delete paramValues[k])
    for (const p of props.job.params || []) {
      paramValues[p.key] = p.default_value || ''
    }
    useOverrideNodes.value = false
    selectedNodeIDs.value = []
    try {
      allNodes.value = await api.get<Node[]>('/api/v1/nodes')
    } catch {
      allNodes.value = []
    }
  },
)

async function onTrigger() {
  if (!props.job) return
  for (const p of props.job.params || []) {
    if (p.required && !String(paramValues[p.key] || '').trim()) {
      message.warning(t('triggerModal.requiredWarning', { name: p.label || p.key }))
      return
    }
  }
  triggering.value = true
  try {
    const body: { params: Record<string, string>; nodes?: string[] } = {
      params: { ...paramValues },
    }
    if (useOverrideNodes.value && selectedNodeIDs.value.length > 0) {
      body.nodes = selectedNodeIDs.value
    }
    const exec = await api.post<Execution>(`/api/v1/jobs/${props.job.id}/trigger`, body)
    message.success(t('triggerModal.triggered'))
    emit('triggered', exec)
    emit('update:show', false)
    router.push(`/executions/${exec.id}`)
  } catch (e: any) {
    message.error(e.message || t('triggerModal.triggerFailed'))
  } finally {
    triggering.value = false
  }
}
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    :title="t('triggerModal.title', { name: job?.name || '' })"
    style="width: 560px; max-width: 94vw"
    @update:show="emit('update:show', $event)"
  >
    <NForm v-if="job" label-placement="top">
      <NAlert v-if="job.pre_script_enabled" type="info" :show-icon="true" style="margin-bottom: 14px">
        {{ t('triggerModal.preScriptAlert') }}
      </NAlert>

      <template v-if="job.params && job.params.length > 0">
        <NFormItem
          v-for="p in job.params"
          :key="p.key"
          :label="p.label ? `${p.label} (${p.key})` : p.key"
          :required="p.required"
        >
          <NInput
            v-model:value="paramValues[p.key]"
            :placeholder="p.description || t('triggerModal.defaultValue', { value: p.default_value || t('triggerModal.none') })"
          />
        </NFormItem>
      </template>
      <NText v-else depth="3" style="display: block; margin-bottom: 14px">
        {{ t('triggerModal.noParams') }}
      </NText>

      <NFormItem :label="t('triggerModal.targetScope')">
        <NSpace vertical :size="8" style="width: 100%">
          <NCheckbox v-model:checked="useOverrideNodes">
            {{ t('triggerModal.overrideNodes') }}
          </NCheckbox>
          <NCheckboxGroup v-if="useOverrideNodes" v-model:value="selectedNodeIDs">
            <NSpace wrap :size="10">
              <NCheckbox v-for="n in allNodes" :key="n.id" :value="n.id">
                {{ n.name }} ({{ osLabel(n.os_type) }}/{{ modeLabel(n.mode) }})
              </NCheckbox>
            </NSpace>
          </NCheckboxGroup>
        </NSpace>
      </NFormItem>
    </NForm>

    <template #footer>
      <NSpace justify="end">
        <NButton @click="emit('update:show', false)">{{ t('common.cancel') }}</NButton>
        <NButton type="primary" :loading="triggering" @click="onTrigger">{{ t('triggerModal.confirm') }}</NButton>
      </NSpace>
    </template>
  </NModal>
</template>
