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
      message.warning(`请填写必填参数：${p.label || p.key}`)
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
    message.success('已发起部署任务')
    emit('triggered', exec)
    emit('update:show', false)
    router.push(`/executions/${exec.id}`)
  } catch (e: any) {
    message.error(e.message || '触发失败')
  } finally {
    triggering.value = false
  }
}
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    :title="`触发部署 - ${job?.name || ''}`"
    style="width: 560px; max-width: 94vw"
    @update:show="emit('update:show', $event)"
  >
    <NForm v-if="job" label-placement="top">
      <NAlert v-if="job.pre_script_enabled" type="info" :show-icon="true" style="margin-bottom: 14px">
        此任务启用了「中控前置准备步骤」，触发后将先在中控机执行准备脚本，成功后自动分发给目标内网节点。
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
            :placeholder="p.description || `默认值: ${p.default_value || '无'}`"
          />
        </NFormItem>
      </template>
      <NText v-else depth="3" style="display: block; margin-bottom: 14px">
        此任务无需动态参数，可直接确认触发。
      </NText>

      <NFormItem label="执行节点范围">
        <NSpace vertical :size="8" style="width: 100%">
          <NCheckbox v-model:checked="useOverrideNodes">
            临时指定部分节点（不勾选则按任务默认配置全量触发）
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
        <NButton @click="emit('update:show', false)">取消</NButton>
        <NButton type="primary" :loading="triggering" @click="onTrigger">立即触发</NButton>
      </NSpace>
    </template>
  </NModal>
</template>
