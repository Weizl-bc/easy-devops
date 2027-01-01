<script setup lang="ts">
import { computed, h, onMounted, ref } from 'vue'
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
import { useI18n } from '../i18n'
import type { Artifact } from '../types'
import { copyText, formatBytes, formatTime } from '../utils/format'

const message = useMessage()
const { t } = useI18n()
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
    message.error(e.message || t('artifacts.loadFailed'))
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
      throw new Error(data.error || t('artifacts.uploadFailed'))
    }
    message.success(t('artifacts.uploadSuccess', { name: file.name }))
    onFinish()
    load()
  } catch (e: any) {
    message.error(e.message || t('artifacts.uploadFailed'))
    onError()
  }
}

async function onTogglePin(a: Artifact, pinned: boolean) {
  try {
    await api.patch(`/api/v1/artifacts/${a.id}`, { pinned })
    a.pinned = pinned
    message.success(pinned ? t('artifacts.pinned') : t('artifacts.unpinned'))
  } catch (e: any) {
    message.error(e.message || t('common.operationFailed'))
  }
}

async function onDelete(a: Artifact) {
  try {
    await api.del(`/api/v1/artifacts/${a.id}`)
    message.success(t('common.deleted'))
    load()
  } catch (e: any) {
    message.error(e.message || t('common.deleteFailed'))
  }
}

async function copy(text: string) {
  const ok = await copyText(text)
  if (ok) message.success(t('common.copied'))
}

const columns = computed<DataTableColumns<Artifact>>(() => [
  {
    title: t('artifacts.colFilename'),
    key: 'filename',
    minWidth: 200,
    render: (row) => h(NText, { strong: true }, { default: () => row.filename }),
  },
  {
    title: t('artifacts.colSource'),
    key: 'source',
    width: 110,
    render: (row) =>
      h(
        NTag,
        { size: 'small', bordered: false, type: row.source === 'pre_script' ? 'success' : 'info' },
        { default: () => (row.source === 'pre_script' ? t('artifacts.sourcePreScript') : t('artifacts.sourceManual')) },
      ),
  },
  {
    title: t('artifacts.colSize'),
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
    title: t('artifacts.colPinned'),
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
    title: t('artifacts.colExpires'),
    key: 'expires_at',
    width: 165,
    render: (row) => (row.pinned ? t('artifacts.keepForever') : formatTime(row.expires_at)),
  },
  {
    title: t('common.actions'),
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
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Download) }), default: () => t('artifacts.downloadCmd') },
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
                default: () => t('artifacts.deleteConfirm', { name: row.filename }),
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
    <NAlert type="info" :show-icon="true">
      {{ t('artifacts.alert') }}
    </NAlert>

    <NCard size="small" :title="t('artifacts.uploadCard')">
      <NUpload :custom-request="handleUpload" :show-file-list="false" multiple>
        <NUploadDragger>
          <div style="padding: 12px 0">
            <NIcon :size="36" color="#2563eb"><UploadCloud /></NIcon>
            <div class="mt-2 font-medium">{{ t('artifacts.uploadText') }}</div>
            <NText depth="3" style="font-size: 12px">
              {{ t('artifacts.uploadHint') }}
            </NText>
          </div>
        </NUploadDragger>
      </NUpload>
    </NCard>

    <NCard size="small" :title="t('artifacts.listCard')">
      <template #header-extra>
        <NButton size="small" secondary :loading="loading" @click="load">
          <template #icon><NIcon :size="14"><RefreshCw /></NIcon></template>
          {{ t('common.refresh') }}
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
      :title="t('artifacts.modalTitle', { name: activeArtifact?.filename || '' })"
      style="width: 680px; max-width: 94vw"
    >
      <NTabs v-if="activeArtifact" type="segment" animated>
        <NTabPane name="sh" tab="Linux / macOS (curl)">
          <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
            <NText depth="3" style="font-size: 12px">{{ t('artifacts.shHint') }}</NText>
            <NButton
              size="tiny"
              secondary
              @click="copy(`curl -fsSL &quot;${downloadURL(activeArtifact)}&quot; -o &quot;${activeArtifact.filename}&quot;`)"
            >
              <template #icon><NIcon :size="12"><Copy /></NIcon></template>
              {{ t('common.copy') }}
            </NButton>
          </NSpace>
          <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
            <NCode :code="`curl -fsSL &quot;${downloadURL(activeArtifact)}&quot; -o &quot;${activeArtifact.filename}&quot;`" />
          </div>
        </NTabPane>

        <NTabPane name="ps" tab="Windows (PowerShell)">
          <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
            <NText depth="3" style="font-size: 12px">{{ t('artifacts.psHint') }}</NText>
            <NButton
              size="tiny"
              secondary
              @click="copy(`Invoke-WebRequest &quot;${downloadURL(activeArtifact)}&quot; -OutFile &quot;${activeArtifact.filename}&quot;`)"
            >
              <template #icon><NIcon :size="12"><Copy /></NIcon></template>
              {{ t('common.copy') }}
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
