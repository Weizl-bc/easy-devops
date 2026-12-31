<script setup lang="ts">
import { h, onMounted, ref } from 'vue'
import {
  NAlert,
  NButton,
  NCard,
  NCode,
  NDataTable,
  NIcon,
  NModal,
  NPopconfirm,
  NSpace,
  NSwitch,
  NTabPane,
  NTabs,
  NTag,
  NText,
  NUpload,
  NUploadDragger,
  useMessage,
  type DataTableColumns,
  type UploadCustomRequestOptions,
} from 'naive-ui'
import { Copy, Download, RefreshCw, Trash2, UploadCloud } from 'lucide-vue-next'
import { api, getToken } from '../api'
import type { Artifact } from '../types'
import { copyText, formatBytes, formatTime } from '../utils/format'

const message = useMessage()
const loading = ref(false)
const items = ref<Artifact[]>([])
const serverURL = ref('')
const showCmdModal = ref(false)
const activeArtifact = ref<Artifact | null>(null)

async function load() {
  loading.value = true
  try {
    const res = await api.get<{ items: Artifact[]; server_url: string }>('/api/v1/artifacts')
    items.value = res.items || []
    serverURL.value = res.server_url || window.location.origin
  } catch (e: any) {
    message.error(e.message || '加载产物列表失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)

function downloadURL(a: Artifact): string {
  return `${serverURL.value.replace(/\/$/, '')}/dl/${a.token}/${encodeURIComponent(a.filename)}`
}

async function handleUpload({ file, onFinish, onError }: UploadCustomRequestOptions) {
  if (!file.file) return
  const fd = new FormData()
  fd.append('file', file.file)
  try {
    const resp = await fetch('/api/v1/artifacts', {
      method: 'POST',
      headers: { Authorization: `Bearer ${getToken()}` },
      body: fd,
    })
    if (!resp.ok) {
      const data = await resp.json().catch(() => ({}))
      throw new Error(data.error || '上传失败')
    }
    message.success(`已上传：${file.name}`)
    onFinish()
    load()
  } catch (e: any) {
    message.error(e.message || '上传失败')
    onError()
  }
}

async function onTogglePin(a: Artifact, pinned: boolean) {
  try {
    await api.patch(`/api/v1/artifacts/${a.id}`, { pinned })
    a.pinned = pinned
    message.success(pinned ? '已固定（不会自动过期清理）' : '已取消固定')
  } catch (e: any) {
    message.error(e.message || '操作失败')
  }
}

async function onDelete(a: Artifact) {
  try {
    await api.del(`/api/v1/artifacts/${a.id}`)
    message.success('已删除')
    load()
  } catch (e: any) {
    message.error(e.message || '删除失败')
  }
}

async function copy(text: string) {
  const ok = await copyText(text)
  if (ok) message.success('已复制到剪贴板')
}

const columns: DataTableColumns<Artifact> = [
  {
    title: '文件名',
    key: 'filename',
    minWidth: 200,
    render: (row) => h(NText, { strong: true }, { default: () => row.filename }),
  },
  {
    title: '来源',
    key: 'source',
    width: 110,
    render: (row) =>
      h(
        NTag,
        { size: 'small', bordered: false, type: row.source === 'pre_script' ? 'success' : 'info' },
        { default: () => (row.source === 'pre_script' ? '前置步骤' : '手动上传') },
      ),
  },
  {
    title: '大小',
    key: 'size_bytes',
    width: 110,
    render: (row) => formatBytes(row.size_bytes),
  },
  {
    title: 'SHA256',
    key: 'sha256',
    width: 140,
    ellipsis: { tooltip: true },
    render: (row) => h(NText, { code: true, style: 'font-size:12px' }, { default: () => row.sha256.slice(0, 12) + '...' }),
  },
  {
    title: '常驻固定',
    key: 'pinned',
    width: 90,
    render: (row) =>
      h(NSwitch, {
        size: 'small',
        value: row.pinned,
        onUpdateValue: (val: boolean) => onTogglePin(row, val),
      }),
  },
  {
    title: '过期时间',
    key: 'expires_at',
    width: 165,
    render: (row) => (row.pinned ? '永久保留' : formatTime(row.expires_at)),
  },
  {
    title: '操作',
    key: 'actions',
    width: 190,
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
                secondary: true,
                onClick: () => {
                  activeArtifact.value = row
                  showCmdModal.value = true
                },
              },
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Download) }), default: () => '下载命令' },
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
                default: () => `确定删除文件「${row.filename}」？`,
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
    <NAlert type="info" :show-icon="true">
      专为<strong>无外网的内网机器</strong>设计：将安装包、二进制或构建产物上传到中控机（或在任务前置步骤中生成），内网节点即可直接通过内网 HTTP 地址拉取，无需外网。
    </NAlert>

    <NCard size="small" title="上传离线部署包">
      <NUpload :custom-request="handleUpload" :show-file-list="false" multiple>
        <NUploadDragger>
          <div style="padding: 12px 0">
            <NIcon :size="36" color="#2563eb"><UploadCloud /></NIcon>
            <div class="mt-2 font-medium">点击或拖拽文件到此处上传</div>
            <NText depth="3" style="font-size: 12px">
              上传后自动生成带 Token 的内网下载链接，默认按「系统设置 → 产物过期时间」自动清理
            </NText>
          </div>
        </NUploadDragger>
      </NUpload>
    </NCard>

    <NCard size="small" title="已托管产物列表">
      <template #header-extra>
        <NButton size="small" secondary :loading="loading" @click="load">
          <template #icon><NIcon :size="14"><RefreshCw /></NIcon></template>
          刷新
        </NButton>
      </template>
      <NDataTable
        :columns="columns"
        :data="items"
        :loading="loading"
        :bordered="false"
        :row-key="(r: Artifact) => r.id"
        :scroll-x="920"
      />
    </NCard>

    <NModal
      v-model:show="showCmdModal"
      preset="card"
      :title="`内网下载命令 - ${activeArtifact?.filename || ''}`"
      style="width: 680px; max-width: 94vw"
    >
      <NTabs v-if="activeArtifact" type="segment" animated>
        <NTabPane name="sh" tab="Linux / macOS (curl)">
          <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
            <NText depth="3" style="font-size: 12px">在内网机器脚本中直接调用</NText>
            <NButton
              size="tiny"
              secondary
              @click="copy(`curl -fsSL &quot;${downloadURL(activeArtifact)}&quot; -o &quot;${activeArtifact.filename}&quot;`)"
            >
              <template #icon><NIcon :size="12"><Copy /></NIcon></template>
              复制
            </NButton>
          </NSpace>
          <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
            <NCode :code="`curl -fsSL &quot;${downloadURL(activeArtifact)}&quot; -o &quot;${activeArtifact.filename}&quot;`" />
          </div>
        </NTabPane>

        <NTabPane name="ps" tab="Windows (PowerShell)">
          <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
            <NText depth="3" style="font-size: 12px">在 Windows 内网机器 PowerShell 中拉取</NText>
            <NButton
              size="tiny"
              secondary
              @click="copy(`Invoke-WebRequest &quot;${downloadURL(activeArtifact)}&quot; -OutFile &quot;${activeArtifact.filename}&quot;`)"
            >
              <template #icon><NIcon :size="12"><Copy /></NIcon></template>
              复制
            </NButton>
          </NSpace>
          <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
            <NCode :code="`Invoke-WebRequest &quot;${downloadURL(activeArtifact)}&quot; -OutFile &quot;${activeArtifact.filename}&quot;`" />
          </div>
        </NTabPane>
      </NTabs>
    </NModal>
  </NSpace>
</template>
