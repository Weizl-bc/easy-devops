<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  NButton,
  NCard,
  NDataTable,
  NIcon,
  NPagination,
  NPopconfirm,
  NSelect,
  NSpace,
  NTag,
  NText,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { Eye, RefreshCw, Trash2 } from 'lucide-vue-next'
import { api } from '../api'
import StatusTag from '../components/StatusTag.vue'
import { useI18n } from '../i18n'
import type { Execution, Job } from '../types'
import { formatDuration, formatTime, triggerTypeLabel } from '../utils/format'

const router = useRouter()
const message = useMessage()
const { t } = useI18n()
const loading = ref(false)
const items = ref<Execution[]>([])
const jobs = ref<Job[]>([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

const jobFilter = ref<string | null>(null)
const statusFilter = ref<string | null>(null)
const triggerFilter = ref<string | null>(null)

const statusOptions = computed(() => [
  { label: t('status.running'), value: 'running' },
  { label: t('status.success'), value: 'success' },
  { label: t('status.partial_failed'), value: 'partial_failed' },
  { label: t('status.failed'), value: 'failed' },
  { label: t('status.timeout'), value: 'timeout' },
  { label: t('status.cancelled'), value: 'cancelled' },
  { label: t('status.interrupted'), value: 'interrupted' },
])

const triggerOptions = computed(() => [
  { label: t('format.trigger.manual'), value: 'manual' },
  { label: t('format.trigger.api'), value: 'api' },
  { label: t('format.trigger.cron'), value: 'cron' },
  { label: t('format.trigger.retry'), value: 'retry' },
])

async function load() {
  loading.value = true
  try {
    const qs = new URLSearchParams({
      page: String(page.value),
      page_size: String(pageSize.value),
    })
    if (jobFilter.value) qs.set('job_id', jobFilter.value)
    if (statusFilter.value) qs.set('status', statusFilter.value)
    if (triggerFilter.value) qs.set('trigger_type', triggerFilter.value)
    const res = await api.get<{ items: Execution[]; total: number }>(`/api/v1/executions?${qs}`)
    items.value = res.items || []
    total.value = res.total || 0
  } catch (e: any) {
    message.error(e.message || t('common.loadFailed'))
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  try {
    jobs.value = await api.get<Job[]>('/api/v1/jobs')
  } catch {
    jobs.value = []
  }
  load()
})

function onFilterChange() {
  page.value = 1
  load()
}

async function onDelete(e: Execution) {
  try {
    await api.del(`/api/v1/executions/${e.id}`)
    message.success(t('executions.deleted'))
    load()
  } catch (err: any) {
    message.error(err.message || t('common.deleteFailed'))
  }
}

const columns = computed<DataTableColumns<Execution>>(() => [
  {
    title: t('executions.colJob'),
    key: 'job_name',
    minWidth: 180,
    render: (row) =>
      h(
        NButton,
        { text: true, type: 'primary', style: 'font-weight: 600', onClick: () => router.push(`/executions/${row.id}`) },
        { default: () => row.job_name },
      ),
  },
  {
    title: t('executions.colStatus'),
    key: 'status',
    width: 110,
    render: (row) => h(StatusTag, { status: row.status }),
  },
  {
    title: t('executions.colTrigger'),
    key: 'trigger_type',
    width: 180,
    render: (row) =>
      h(
        NSpace,
        { size: 6, align: 'center' },
        {
          default: () => [
            h(NTag, { size: 'small', bordered: false }, { default: () => triggerTypeLabel(row.trigger_type) }),
            h(NText, { depth: 3, style: 'font-size:12px' }, { default: () => row.trigger_source || '-' }),
          ],
        },
      ),
  },
  {
    title: t('executions.colNodes'),
    key: 'nodes',
    width: 140,
    render: (row) =>
      h(
        NSpace,
        { size: 4 },
        {
          default: () => [
            h(NTag, { size: 'tiny', type: 'success', bordered: false }, { default: () => t('executions.successCount', { n: row.success_nodes }) }),
            row.failed_nodes > 0
              ? h(NTag, { size: 'tiny', type: 'error', bordered: false }, { default: () => t('executions.failedCount', { n: row.failed_nodes }) })
              : null,
          ],
        },
      ),
  },
  {
    title: t('executions.colDuration'),
    key: 'duration_ms',
    width: 90,
    render: (row) => formatDuration(row.duration_ms),
  },
  {
    title: t('executions.colStartedAt'),
    key: 'started_at',
    width: 170,
    render: (row) => formatTime(row.started_at),
  },
  {
    title: t('common.actions'),
    key: 'actions',
    width: 140,
    render: (row) =>
      h(
        NSpace,
        { size: 6 },
        {
          default: () => [
            h(
              NButton,
              { size: 'tiny', type: 'primary', secondary: true, onClick: () => router.push(`/executions/${row.id}`) },
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Eye) }), default: () => t('executions.logs') },
            ),
            h(
              NPopconfirm,
              { onPositiveClick: () => onDelete(row) },
              {
                trigger: () =>
                  h(
                    NButton,
                    { size: 'tiny', quaternary: true, type: 'error' },
                    { icon: () => h(NIcon, { size: 12 }, { default: () => h(Trash2) }) },
                  ),
                default: () => t('executions.deleteConfirm'),
              },
            ),
          ],
        },
      ),
  },
])
</script>

<template>
  <NSpace vertical :size="16">
    <NCard size="small">
      <NSpace justify="space-between" align="center" wrap>
        <NSpace :size="10" wrap>
          <NSelect
            v-model:value="jobFilter"
            clearable
            filterable
            :placeholder="t('executions.filterJob')"
            :options="jobs.map((j) => ({ label: j.name, value: j.id }))"
            style="width: 220px"
            @update:value="onFilterChange"
          />
          <NSelect
            v-model:value="statusFilter"
            clearable
            :placeholder="t('executions.filterStatus')"
            :options="statusOptions"
            style="width: 140px"
            @update:value="onFilterChange"
          />
          <NSelect
            v-model:value="triggerFilter"
            clearable
            :placeholder="t('executions.filterTrigger')"
            :options="triggerOptions"
            style="width: 140px"
            @update:value="onFilterChange"
          />
        </NSpace>
        <NButton secondary :loading="loading" @click="load">
          <template #icon><NIcon :size="14"><RefreshCw /></NIcon></template>
          {{ t('common.refresh') }}
        </NButton>
      </NSpace>
    </NCard>

    <NCard size="small">
      <NDataTable
        :columns="columns"
        :data="items"
        :loading="loading"
        :bordered="false"
        :row-key="(r: Execution) => r.id"
        :scroll-x="960"
      />
      <div class="flex justify-end mt-4">
        <NPagination
          v-model:page="page"
          v-model:page-size="pageSize"
          :item-count="total"
          show-size-picker
          :page-sizes="[10, 20, 50]"
          @update:page="load"
          @update:page-size="onFilterChange"
        />
      </div>
    </NCard>
  </NSpace>
</template>
