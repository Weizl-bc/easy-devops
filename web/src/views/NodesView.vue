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
import type { Node } from '../types'
import { formatRelative, modeLabel, osLabel } from '../utils/format'

const message = useMessage()
const loading = ref(false)
const nodes = ref<Node[]>([])
const keyword = ref('')
const modeFilter = ref<string | null>(null)
const showForm = ref(false)
const editingNode = ref<Node | null>(null)
const showInstall = ref(false)
const installNode = ref<Node | null>(null)
let timer: number | null = null

const modeOptions = [
  { label: '本机中控', value: 'local' },
  { label: 'Agent', value: 'agent' },
  { label: 'SSH 免装', value: 'ssh' },
]

async function load() {
  loading.value = true
  try {
    nodes.value = await api.get<Node[]>('/api/v1/nodes')
  } catch (e: any) {
    message.error(e.message || '加载节点失败')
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
    if (res.ok) message.success(`SSH 连接成功: ${res.output || 'OK'}`)
    else message.error(`SSH 连接失败: ${res.error}`)
  } catch (e: any) {
    message.error(e.message || '测试失败')
  }
}

async function onResetToken(n: Node) {
  try {
    await api.post(`/api/v1/nodes/${n.id}/reset-token`)
    message.success('Agent Token 已重置，请更新目标机启动命令')
    load()
  } catch (e: any) {
    message.error(e.message || '重置失败')
  }
}

async function onDelete(n: Node) {
  try {
    await api.del(`/api/v1/nodes/${n.id}`)
    message.success('节点已删除')
    load()
  } catch (e: any) {
    message.error(e.message || '删除失败')
  }
}

const columns: DataTableColumns<Node> = [
  {
    title: '节点名称',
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
    title: '状态',
    key: 'online',
    width: 100,
    render: (row) =>
      row.mode === 'ssh'
        ? h(NTag, { size: 'small', bordered: false, type: 'info' }, { default: () => 'SSH 按需' })
        : h(StatusTag, { status: row.online ? 'online' : 'offline' }),
  },
  {
    title: '模式',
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
    title: '系统 / 架构',
    key: 'os_type',
    width: 130,
    render: (row) => `${osLabel(row.os_type)}${row.arch ? ' / ' + row.arch : ''}`,
  },
  {
    title: '主机 / 地址',
    key: 'host',
    minWidth: 140,
    render: (row) => (row.mode === 'ssh' ? `${row.ssh_user}@${row.ssh_host}:${row.ssh_port}` : row.hostname || '-'),
  },
  {
    title: '标签分组',
    key: 'tags',
    minWidth: 150,
    render: (row) =>
      h(
        NSpace,
        { size: 4, wrap: true },
        {
          default: () =>
            (row.tags || []).length
              ? row.tags.map((t) => h(NTag, { size: 'tiny', bordered: false, type: 'primary' }, { default: () => t }))
              : [h(NText, { depth: 3 }, { default: () => '-' })],
        },
      ),
  },
  {
    title: '最近心跳',
    key: 'last_heartbeat',
    width: 110,
    render: (row) => (row.mode === 'local' ? '常驻本机' : row.mode === 'ssh' ? '-' : formatRelative(row.last_heartbeat)),
  },
  {
    title: '操作',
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
                  { icon: () => h(NIcon, { size: 12 }, { default: () => h(Terminal) }), default: () => '接入命令' },
                )
              : null,
            row.mode === 'ssh'
              ? h(
                  NButton,
                  { size: 'tiny', secondary: true, onClick: () => onTestSSH(row) },
                  { icon: () => h(NIcon, { size: 12 }, { default: () => h(Wifi) }), default: () => '测试' },
                )
              : null,
            h(
              NButton,
              { size: 'tiny', quaternary: true, onClick: () => openEdit(row) },
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Pencil) }), default: () => '编辑' },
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
                    default: () => '重置后原 Agent 将无法连接，确定重置 Token？',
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
                    default: () => `确定删除节点「${row.name}」？`,
                  },
                )
              : null,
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
        <NSpace :size="10">
          <NInput
            v-model:value="keyword"
            clearable
            placeholder="搜索节点名、主机或标签..."
            style="width: 240px"
          />
          <NSelect
            v-model:value="modeFilter"
            clearable
            placeholder="筛选接入模式"
            :options="modeOptions"
            style="width: 150px"
          />
        </NSpace>
        <NSpace :size="8">
          <NButton secondary :loading="loading" @click="load">
            <template #icon><NIcon :size="14"><RefreshCw /></NIcon></template>
            刷新
          </NButton>
          <NButton type="primary" @click="openAdd">
            <template #icon><NIcon :size="14"><Plus /></NIcon></template>
            新增节点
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
