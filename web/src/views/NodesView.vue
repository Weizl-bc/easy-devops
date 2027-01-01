<script setup lang="ts">
import { computed, h, onMounted, onUnmounted, ref } from 'vue'
import {
  NButton,
  NCard,
  NDataTable,
  NIcon,
  NInput,
  NPopconfirm,
  NSelect,
  NSpace,
  NTag,
  NText,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { KeyRound, Pencil, Plus, RefreshCw, Terminal, Trash2, Wifi } from 'lucide-vue-next'
import { api } from '../api'
import InstallCmdModal from '../components/InstallCmdModal.vue'
import NodeFormModal from '../components/NodeFormModal.vue'
import StatusTag from '../components/StatusTag.vue'
import { useI18n } from '../i18n'
import type { Node } from '../types'
import { formatRelative, modeLabel, osLabel } from '../utils/format'

const message = useMessage()
const { t } = useI18n()
const loading = ref(false)
const nodes = ref<Node[]>([])
const keyword = ref('')
const modeFilter = ref<string | null>(null)
const showForm = ref(false)
const editingNode = ref<Node | null>(null)
const showInstall = ref(false)
const installNode = ref<Node | null>(null)
let timer: number | null = null

const modeOptions = computed(() => [
  { label: t('format.mode.local'), value: 'local' },
  { label: t('format.mode.agent'), value: 'agent' },
  { label: t('format.mode.ssh'), value: 'ssh' },
])

async function load() {
  loading.value = true
  try {
    nodes.value = await api.get<Node[]>('/api/v1/nodes')
  } catch (e: any) {
    message.error(e.message || t('nodes.loadFailed'))
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
  timer = window.setInterval(load, 10000)
})
onUnmounted(() => {
  if (timer) clearInterval(timer)
})

const filtered = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  return nodes.value.filter((n) => {
    if (modeFilter.value && n.mode !== modeFilter.value) return false
    if (!kw) return true
    return (
      n.name.toLowerCase().includes(kw) ||
      (n.hostname || '').toLowerCase().includes(kw) ||
      (n.ssh_host || '').toLowerCase().includes(kw) ||
      (n.tags || []).some((t) => t.toLowerCase().includes(kw))
    )
  })
})

function openAdd() {
  editingNode.value = null
  showForm.value = true
}

function openEdit(n: Node) {
  editingNode.value = n
  showForm.value = true
}

function openInstall(n: Node) {
  installNode.value = n
  showInstall.value = true
}

async function onTestSSH(n: Node) {
  try {
    const res = await api.post<{ ok: boolean; output?: string; error?: string }>(
      `/api/v1/nodes/${n.id}/test-ssh`,
    )
    if (res.ok) message.success(t('nodes.sshOk', { output: res.output || 'OK' }))
    else message.error(t('nodes.sshFail', { error: res.error || '' }))
  } catch (e: any) {
    message.error(e.message || t('common.testFailed'))
  }
}

async function onResetToken(n: Node) {
  try {
    await api.post(`/api/v1/nodes/${n.id}/reset-token`)
    message.success(t('nodes.tokenReset'))
    load()
  } catch (e: any) {
    message.error(e.message || t('common.resetFailed'))
  }
}

async function onDelete(n: Node) {
  try {
    await api.del(`/api/v1/nodes/${n.id}`)
    message.success(t('nodes.deleted'))
    load()
  } catch (e: any) {
    message.error(e.message || t('common.deleteFailed'))
  }
}

const columns = computed<DataTableColumns<Node>>(() => [
  {
    title: t('nodes.colName'),
    key: 'name',
    minWidth: 180,
    render: (row) =>
      h('div', {}, [
        h(NText, { strong: true }, { default: () => row.name }),
        row.description
          ? h('div', { style: 'font-size:12px;color:#64748b;margin-top:2px' }, row.description)
          : null,
      ]),
  },
  {
    title: t('nodes.colStatus'),
    key: 'online',
    width: 100,
    render: (row) =>
      row.mode === 'ssh'
        ? h(NTag, { size: 'small', bordered: false, type: 'info' }, { default: () => t('nodes.sshOnDemand') })
        : h(StatusTag, { status: row.online ? 'online' : 'offline' }),
  },
  {
    title: t('nodes.colMode'),
    key: 'mode',
    width: 100,
    render: (row) =>
      h(
        NTag,
        { size: 'small', bordered: false, type: row.mode === 'agent' ? 'success' : row.mode === 'local' ? 'info' : 'warning' },
        { default: () => modeLabel(row.mode) },
      ),
  },
  {
    title: t('nodes.colOsArch'),
    key: 'os_type',
    width: 130,
    render: (row) => `${osLabel(row.os_type)}${row.arch ? ' / ' + row.arch : ''}`,
  },
  {
    title: t('nodes.colHost'),
    key: 'host',
    minWidth: 140,
    render: (row) => (row.mode === 'ssh' ? `${row.ssh_user}@${row.ssh_host}:${row.ssh_port}` : row.hostname || '-'),
  },
  {
    title: t('nodes.colTags'),
    key: 'tags',
    minWidth: 150,
    render: (row) =>
      h(
        NSpace,
        { size: 4, wrap: true },
        {
          default: () =>
            (row.tags || []).length
              ? row.tags.map((tg) => h(NTag, { size: 'tiny', bordered: false, type: 'primary' }, { default: () => tg }))
              : [h(NText, { depth: 3 }, { default: () => '-' })],
        },
      ),
  },
  {
    title: t('nodes.colHeartbeat'),
    key: 'last_heartbeat',
    width: 110,
    render: (row) => (row.mode === 'local' ? t('nodes.localResident') : row.mode === 'ssh' ? '-' : formatRelative(row.last_heartbeat)),
  },
  {
    title: t('common.actions'),
    key: 'actions',
    width: 260,
    render: (row) =>
      h(
        NSpace,
        { size: 6 },
        {
          default: () => [
            row.mode === 'agent'
              ? h(
                  NButton,
                  { size: 'tiny', type: 'primary', secondary: true, onClick: () => openInstall(row) },
                  { icon: () => h(NIcon, { size: 12 }, { default: () => h(Terminal) }), default: () => t('nodes.installCmd') },
                )
              : null,
            row.mode === 'ssh'
              ? h(
                  NButton,
                  { size: 'tiny', secondary: true, onClick: () => onTestSSH(row) },
                  { icon: () => h(NIcon, { size: 12 }, { default: () => h(Wifi) }), default: () => t('common.test') },
                )
              : null,
            h(
              NButton,
              { size: 'tiny', quaternary: true, onClick: () => openEdit(row) },
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Pencil) }), default: () => t('common.edit') },
            ),
            row.mode === 'agent'
              ? h(
                  NPopconfirm,
                  { onPositiveClick: () => onResetToken(row) },
                  {
                    trigger: () =>
                      h(
                        NButton,
                        { size: 'tiny', quaternary: true, type: 'warning' },
                        { icon: () => h(NIcon, { size: 12 }, { default: () => h(KeyRound) }) },
                      ),
                    default: () => t('nodes.resetTokenConfirm'),
                  },
                )
              : null,
            row.id !== 'local'
              ? h(
                  NPopconfirm,
                  { onPositiveClick: () => onDelete(row) },
                  {
                    trigger: () =>
                      h(
                        NButton,
                        { size: 'tiny', quaternary: true, type: 'error' },
                        { icon: () => h(NIcon, { size: 12 }, { default: () => h(Trash2) }) },
                      ),
                    default: () => t('nodes.deleteConfirm', { name: row.name }),
                  },
                )
              : null,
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
        <NSpace :size="10">
          <NInput
            v-model:value="keyword"
            clearable
            :placeholder="t('nodes.searchPlaceholder')"
            style="width: 240px"
          />
          <NSelect
            v-model:value="modeFilter"
            clearable
            :placeholder="t('nodes.filterMode')"
            :options="modeOptions"
            style="width: 150px"
          />
        </NSpace>
        <NSpace :size="8">
          <NButton secondary :loading="loading" @click="load">
            <template #icon><NIcon :size="14"><RefreshCw /></NIcon></template>
            {{ t('common.refresh') }}
          </NButton>
          <NButton type="primary" @click="openAdd">
            <template #icon><NIcon :size="14"><Plus /></NIcon></template>
            {{ t('nodes.addNode') }}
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
        :row-key="(r: Node) => r.id"
        :scroll-x="1050"
      />
    </NCard>

    <NodeFormModal v-model:show="showForm" :node="editingNode" @saved="load" />
    <InstallCmdModal v-model:show="showInstall" :node="installNode" />
  </NSpace>
</template>
