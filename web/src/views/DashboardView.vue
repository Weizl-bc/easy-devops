<script setup lang="ts">
import { computed, h, onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  NButton,
  NCard,
  NDataTable,
  NEmpty,
  NGi,
  NGrid,
  NIcon,
  NList,
  NListItem,
  NProgress,
  NSpace,
  NStatistic,
  NTag,
  NText,
  NThing,
  type DataTableColumns,
} from 'naive-ui'
import { Play, Plus, RefreshCw, Server, Workflow } from 'lucide-vue-next'
import { api } from '../api'
import StatusTag from '../components/StatusTag.vue'
import TriggerJobModal from '../components/TriggerJobModal.vue'
import { useI18n } from '../i18n'
import type { DashboardStats, Execution, Job } from '../types'
import { formatDuration, formatRelative, triggerTypeLabel } from '../utils/format'

const router = useRouter()
const { t } = useI18n()
const loading = ref(false)
const stats = ref<DashboardStats | null>(null)
const showTrigger = ref(false)
const activeJob = ref<Job | null>(null)
let timer: number | null = null

async function load() {
  loading.value = true
  try {
    stats.value = await api.get<DashboardStats>('/api/v1/dashboard')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
  timer = window.setInterval(load, 8000)
})
onUnmounted(() => {
  if (timer) clearInterval(timer)
})

function openTrigger(job: Job) {
  activeJob.value = job
  showTrigger.value = true
}

const columns = computed<DataTableColumns<Execution>>(() => [
  {
    title: t('dashboard.colJob'),
    key: 'job_name',
    ellipsis: { tooltip: true },
    render: (row) =>
      h(
        NButton,
        { text: true, type: 'primary', onClick: () => router.push(`/executions/${row.id}`) },
        { default: () => row.job_name },
      ),
  },
  {
    title: t('dashboard.colStatus'),
    key: 'status',
    width: 110,
    render: (row) => h(StatusTag, { status: row.status }),
  },
  {
    title: t('dashboard.colTrigger'),
    key: 'trigger_type',
    width: 100,
    render: (row) => h(NTag, { size: 'small', bordered: false }, { default: () => triggerTypeLabel(row.trigger_type) }),
  },
  {
    title: t('dashboard.colNodes'),
    key: 'nodes',
    width: 120,
    render: (row) => `${row.success_nodes} / ${row.total_nodes}`,
  },
  {
    title: t('dashboard.colDuration'),
    key: 'duration_ms',
    width: 90,
    render: (row) => formatDuration(row.duration_ms),
  },
  {
    title: t('dashboard.colTime'),
    key: 'started_at',
    width: 110,
    render: (row) => formatRelative(row.started_at),
  },
])
</script>

<template>
  <NSpace vertical :size="16">
    <NGrid :cols="4" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
      <NGi span="4 m:2 l:1">
        <NCard size="small">
          <NStatistic :label="t('dashboard.onlineNodes')">
            <template #prefix>
              <NIcon color="#16a34a" style="margin-right: 4px"><Server /></NIcon>
            </template>
            {{ stats?.online_nodes ?? 0 }}
            <template #suffix>
              <NText depth="3" style="font-size: 16px">/ {{ stats?.total_nodes ?? 0 }}</NText>
            </template>
          </NStatistic>
        </NCard>
      </NGi>
      <NGi span="4 m:2 l:1">
        <NCard size="small">
          <NStatistic :label="t('dashboard.totalJobs')" :value="stats?.total_jobs ?? 0">
            <template #prefix>
              <NIcon color="#2563eb" style="margin-right: 4px"><Workflow /></NIcon>
            </template>
            <template #suffix>
              <NText depth="3" style="font-size: 12px; margin-left: 6px">
                {{ t('dashboard.cronCount', { n: stats?.cron_jobs ?? 0 }) }}
              </NText>
            </template>
          </NStatistic>
        </NCard>
      </NGi>
      <NGi span="4 m:2 l:1">
        <NCard size="small">
          <NStatistic
            :label="t('dashboard.weekSuccessRate')"
            :value="stats ? Number(stats.week_success_rate.toFixed(1)) : 0"
          >
            <template #suffix>%</template>
          </NStatistic>
          <NProgress
            type="line"
            :percentage="stats ? Number(stats.week_success_rate.toFixed(1)) : 0"
            :show-indicator="false"
            :status="(stats?.week_success_rate ?? 100) >= 80 ? 'success' : 'warning'"
            style="margin-top: 8px"
          />
        </NCard>
      </NGi>
      <NGi span="4 m:2 l:1">
        <NCard size="small">
          <NStatistic :label="t('dashboard.runningToday')">
            {{ stats?.running_execs ?? 0 }}
            <template #suffix>
              <NText depth="3" style="font-size: 16px">/ {{ stats?.today_execs ?? 0 }}</NText>
            </template>
          </NStatistic>
        </NCard>
      </NGi>
    </NGrid>

    <NGrid :cols="3" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
      <NGi span="3 l:2">
        <NCard :title="t('dashboard.recentExecs')" size="small">
          <template #header-extra>
            <NSpace :size="8">
              <NButton size="small" secondary :loading="loading" @click="load">
                <template #icon><NIcon :size="14"><RefreshCw /></NIcon></template>
                {{ t('common.refresh') }}
              </NButton>
              <NButton size="small" quaternary type="primary" @click="router.push('/executions')">
                {{ t('dashboard.viewAll') }}
              </NButton>
            </NSpace>
          </template>
          <NDataTable
            :columns="columns"
            :data="stats?.recent_execs || []"
            :bordered="false"
            size="small"
            :row-key="(r: Execution) => r.id"
          />
        </NCard>
      </NGi>

      <NGi span="3 l:1">
        <NCard :title="t('dashboard.quickTrigger')" size="small">
          <template #header-extra>
            <NButton size="small" type="primary" @click="router.push('/jobs/new')">
              <template #icon><NIcon :size="14"><Plus /></NIcon></template>
              {{ t('dashboard.newJob') }}
            </NButton>
          </template>
          <NList v-if="stats && stats.quick_jobs.length > 0" hoverable clickable>
            <NListItem v-for="job in stats.quick_jobs" :key="job.id">
              <NThing :title="job.name" :description="job.description || t('dashboard.noDescription')">
                <template #header-extra>
                  <NButton size="tiny" type="primary" secondary @click="openTrigger(job)">
                    <template #icon><NIcon :size="12"><Play /></NIcon></template>
                    {{ t('dashboard.trigger') }}
                  </NButton>
                </template>
              </NThing>
            </NListItem>
          </NList>
          <NEmpty v-else :description="t('dashboard.noJobs')" style="padding: 28px 0">
            <template #extra>
              <NButton size="small" type="primary" @click="router.push('/jobs/new')">{{ t('dashboard.createNow') }}</NButton>
            </template>
          </NEmpty>
        </NCard>
      </NGi>
    </NGrid>

    <NCard :title="t('dashboard.trendTitle')" size="small">
      <NGrid :cols="7" :x-gap="12">
        <NGi v-for="pt in stats?.trend || []" :key="pt.date">
          <div class="text-center p-2 rounded-lg bg-slate-50">
            <NText depth="3" style="font-size: 12px">{{ pt.date }}</NText>
            <div class="text-lg font-semibold mt-1">{{ pt.total }}</div>
            <NSpace justify="center" :size="4" style="margin-top: 4px">
              <NTag size="tiny" type="success" :bordered="false">✓ {{ pt.success }}</NTag>
              <NTag v-if="pt.failed > 0" size="tiny" type="error" :bordered="false">✕ {{ pt.failed }}</NTag>
            </NSpace>
          </div>
        </NGi>
      </NGrid>
    </NCard>

    <TriggerJobModal v-model:show="showTrigger" :job="activeJob" @triggered="load" />
  </NSpace>
</template>
