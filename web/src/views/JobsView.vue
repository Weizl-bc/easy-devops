<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  NButton,
  NCard,
  NDataTable,
  NIcon,
  NInput,
  NPopconfirm,
  NSpace,
  NTag,
  NText,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { Clock, Pencil, Play, Plus, RefreshCw, Trash2, Webhook } from 'lucide-vue-next'
import { api } from '../api'
import TriggerJobModal from '../components/TriggerJobModal.vue'
import WebhookModal from '../components/WebhookModal.vue'
import type { Job } from '../types'
import { formatTime } from '../utils/format'

const router = useRouter()
const message = useMessage()
const loading = ref(false)
const jobs = ref<Job[]>([])
const keyword = ref('')

const showTrigger = ref(false)
const activeJob = ref<Job | null>(null)
const showWebhook = ref(false)
const webhookJob = ref<Job | null>(null)

async function load() {
  loading.value = true
  try {
    jobs.value = await api.get<Job[]>('/api/v1/jobs')
  } catch (e: any) {
    message.error(e.message || '加载任务失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)

const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  if (!kw) return jobs.value
  return jobs.value.filter(
    (j) => j.name.toLowerCase().includes(kw) || (j.description || '').toLowerCase().includes(kw),
  )
})

async function onDelete(j: Job) {
  try {
    await api.del(`/api/v1/jobs/${j.id}`)
    message.success('任务已删除')
    load()
  } catch (e: any) {
    message.error(e.message || '删除失败')
  }
}

const columns: DataTableColumns<Job> = [
  {
    title: '任务名称',
    key: 'name',
    minWidth: 200,
    render: (row) =>
      h('div', {}, [
        h(
          NButton,
          { text: true, type: 'primary', style: 'font-weight:600', onClick: () => router.push(`/jobs/${row.id}/edit`) },
          { default: () => row.name },
        ),
        row.description
          ? h('div', { style: 'font-size:12px;color:#64748b;margin-top:2px' }, row.description)
          : null,
      ]),
  },
  {
    title: '执行策略',
    key: 'strategy',
    width: 120,
    render: (row) =>
      h(
        NSpace,
        { size: 4 },
        {
          default: () => [
            h(
              NTag,
              { size: 'small', bordered: false, type: row.strategy === 'serial' ? 'warning' : 'info' },
              { default: () => (row.strategy === 'serial' ? '串行滚动' : '并行下发') },
            ),
            row.pre_script_enabled
              ? h(NTag, { size: 'tiny', bordered: false, type: 'success' }, { default: () => '含前置分发' })
              : null,
            row.detached
              ? h(NTag, { size: 'tiny', bordered: false, type: 'primary' }, { default: () => '后台守护' })
              : null,
          ],
        },
      ),
  },
  {
    title: '目标范围',
    key: 'targets',
    width: 150,
    render: (row) =>
      h(
        NSpace,
        { size: 4, wrap: true },
        {
          default: () => [
            row.target_node_ids?.length
              ? h(NTag, { size: 'tiny', bordered: false }, { default: () => `${row.target_node_ids.length} 台节点` })
              : null,
            ...(row.target_tags || []).map((t) =>
              h(NTag, { size: 'tiny', bordered: false, type: 'primary' }, { default: () => `#${t}` }),
            ),
          ],
        },
      ),
  },
  {
    title: '触发方式',
    key: 'triggers',
    width: 170,
    render: (row) =>
      h(
        NSpace,
        { size: 4, wrap: true },
        {
          default: () => [
            row.webhook_enabled
              ? h(NTag, { size: 'tiny', bordered: false, type: 'info' }, { default: () => 'API' })
              : null,
            row.cron_enabled
              ? h(
                  NTag,
                  { size: 'tiny', bordered: false, type: 'success' },
                  {
                    icon: () => h(NIcon, { size: 11 }, { default: () => h(Clock) }),
                    default: () => row.cron_expr,
                  },
                )
              : null,
          ],
        },
      ),
  },
  {
    title: '更新时间',
    key: 'updated_at',
    width: 160,
    render: (row) => h(NText, { depth: 3 }, { default: () => formatTime(row.updated_at) }),
  },
  {
    title: '操作',
    key: 'actions',
    width: 240,
    render: (row) =>
      h(
        NSpace,
        { size: 6 },
        {
          default: () => [
            h(
              NButton,
              {
                size: 'tiny',
                type: 'primary',
                onClick: () => {
                  activeJob.value = row
                  showTrigger.value = true
                },
              },
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Play) }), default: () => '触发' },
            ),
            h(
              NButton,
              {
                size: 'tiny',
                secondary: true,
                onClick: () => {
                  webhookJob.value = row
                  showWebhook.value = true
                },
              },
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Webhook) }), default: () => 'API' },
            ),
            h(
              NButton,
              { size: 'tiny', quaternary: true, onClick: () => router.push(`/jobs/${row.id}/edit`) },
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Pencil) }), default: () => '编辑' },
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
                default: () => `确定删除部署任务「${row.name}」？`,
              },
            ),
          ],
        },
      ),
  },
]
</script>

<template>
  <NSpace vertical :size="16">
    <NCard size="small">
      <NSpace justify="space-between" align="center" wrap>
        <NInput
          v-model:value="keyword"
          clearable
          placeholder="搜索任务名称或描述..."
          style="width: 260px"
        />
        <NSpace :size="8">
          <NButton secondary :loading="loading" @click="load">
            <template #icon><NIcon :size="14"><RefreshCw /></NIcon></template>
            刷新
          </NButton>
          <NButton type="primary" @click="router.push('/jobs/new')">
            <template #icon><NIcon :size="14"><Plus /></NIcon></template>
            新建任务
          </NButton>
        </NSpace>
      </NSpace>
    </NCard>

    <NCard size="small">
      <NDataTable
        :columns="columns"
        :data="filtered"
        :loading="loading"
        :bordered="false"
        :row-key="(r: Job) => r.id"
        :scroll-x="1000"
      />
    </NCard>

    <TriggerJobModal v-model:show="showTrigger" :job="activeJob" />
    <WebhookModal v-model:show="showWebhook" :job="webhookJob" />
  </NSpace>
</template>
