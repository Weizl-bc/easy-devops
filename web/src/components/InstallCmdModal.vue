<script setup lang="ts">
import { ref, watch } from 'vue'
import { NAlert, NButton, NCode, NIcon, NModal, NSpace, NSpin, NTabPane, NTabs, NText, useMessage } from 'naive-ui'
import { Copy, Download } from 'lucide-vue-next'
import { api } from '../api'
import type { InstallCommands, Node, PlatformInstallCmd } from '../types'
import { copyText } from '../utils/format'

const props = defineProps<{
  show: boolean
  node: Node | null
}>()

const emit = defineEmits<{ 'update:show': [v: boolean] }>()

const message = useMessage()
const loading = ref(false)
const cmds = ref<InstallCommands | null>(null)

watch(
  () => props.show,
  async (val) => {
    if (!val || !props.node) return
    loading.value = true
    try {
      cmds.value = await api.get<InstallCommands>(`/api/v1/nodes/${props.node.id}/install-cmd`)
    } catch (e: any) {
      message.error(e.message || '获取接入命令失败')
    } finally {
      loading.value = false
    }
  },
)

async function copy(text: string) {
  const ok = await copyText(text)
  if (ok) message.success('命令已复制')
}

function downloadScript(item: PlatformInstallCmd) {
  const name = item.filename || 'start-agent.sh'
  let content = item.script || ''
  if (name.endsWith('.ps1')) {
    // PowerShell 5.1 needs UTF-8 BOM + CRLF for Chinese text compatibility.
    content = '\uFEFF' + content.replace(/\r?\n/g, '\r\n')
  } else if (name.endsWith('.bat') || name.endsWith('.cmd')) {
    // CMD batch files must NOT have UTF-8 BOM, and should use CRLF.
    content = content.replace(/^\uFEFF/, '').replace(/\r?\n/g, '\r\n')
  } else {
    content = content.replace(/^\uFEFF/, '').replace(/\r\n/g, '\n')
  }
  const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = name
  document.body.appendChild(a)
  a.click()
  document.body.removeChild(a)
  URL.revokeObjectURL(url)
  message.success(`已下载启动脚本：${name}`)
}
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    :title="`节点接入命令 - ${node?.name || ''}`"
    style="width: 720px; max-width: 94vw"
    @update:show="emit('update:show', $event)"
  >
    <NSpin :show="loading">
      <NSpace v-if="cmds" vertical :size="12">
        <NAlert type="info" :show-icon="true">
          请先将对应平台的 <strong>easy-devops-agent</strong> 单文件拷贝到目标内网机器（仅约 6~8 MB，零依赖）。如需修改中控内网 IP，请前往「系统设置 → 中控内网地址」。
        </NAlert>

        <NTabs type="segment" animated>
          <NTabPane name="linux" tab="Linux">
            <NSpace vertical :size="12">
              <div>
                <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
                  <NText strong>前台临时运行</NText>
                  <NButton size="tiny" secondary @click="copy(cmds.linux.run)">
                    <template #icon><NIcon :size="12"><Copy /></NIcon></template>
                    复制
                  </NButton>
                </NSpace>
                <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
                  <NCode :code="cmds.linux.run" />
                </div>
              </div>
              <div>
                <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
                  <NText strong>注册为 systemd 开机自启服务</NText>
                  <NButton size="tiny" secondary @click="copy(cmds.linux.service)">
                    <template #icon><NIcon :size="12"><Copy /></NIcon></template>
                    复制
                  </NButton>
                </NSpace>
                <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
                  <NCode :code="cmds.linux.service" />
                </div>
              </div>
              <NSpace justify="end">
                <NButton size="small" type="primary" secondary @click="downloadScript(cmds.linux)">
                  <template #icon><NIcon :size="14"><Download /></NIcon></template>
                  下载启动脚本 ({{ cmds.linux.filename }})
                </NButton>
              </NSpace>
            </NSpace>
          </NTabPane>

          <NTabPane name="darwin" tab="macOS">
            <NSpace vertical :size="12">
              <div>
                <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
                  <NText strong>前台临时运行</NText>
                  <NButton size="tiny" secondary @click="copy(cmds.darwin.run)">
                    <template #icon><NIcon :size="12"><Copy /></NIcon></template>
                    复制
                  </NButton>
                </NSpace>
                <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
                  <NCode :code="cmds.darwin.run" />
                </div>
              </div>
              <div>
                <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
                  <NText strong>注册为 LaunchAgent 开机自启</NText>
                  <NButton size="tiny" secondary @click="copy(cmds.darwin.service)">
                    <template #icon><NIcon :size="12"><Copy /></NIcon></template>
                    复制
                  </NButton>
                </NSpace>
                <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
                  <NCode :code="cmds.darwin.service" />
                </div>
              </div>
              <NSpace justify="end">
                <NButton size="small" type="primary" secondary @click="downloadScript(cmds.darwin)">
                  <template #icon><NIcon :size="14"><Download /></NIcon></template>
                  下载启动脚本 ({{ cmds.darwin.filename }})
                </NButton>
              </NSpace>
            </NSpace>
          </NTabPane>

          <NTabPane name="winps" tab="Windows PowerShell">
            <NSpace vertical :size="12">
              <div>
                <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
                  <NText strong>前台临时运行</NText>
                  <NButton size="tiny" secondary @click="copy(cmds.windows_ps.run)">
                    <template #icon><NIcon :size="12"><Copy /></NIcon></template>
                    复制
                  </NButton>
                </NSpace>
                <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
                  <NCode :code="cmds.windows_ps.run" />
                </div>
              </div>
              <div>
                <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
                  <NText strong>注册为开机自启任务 (管理员运行)</NText>
                  <NButton size="tiny" secondary @click="copy(cmds.windows_ps.service)">
                    <template #icon><NIcon :size="12"><Copy /></NIcon></template>
                    复制
                  </NButton>
                </NSpace>
                <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
                  <NCode :code="cmds.windows_ps.service" />
                </div>
              </div>
              <NSpace justify="end">
                <NButton size="small" type="primary" secondary @click="downloadScript(cmds.windows_ps)">
                  <template #icon><NIcon :size="14"><Download /></NIcon></template>
                  下载 PowerShell 启动脚本 ({{ cmds.windows_ps.filename }})
                </NButton>
              </NSpace>
            </NSpace>
          </NTabPane>

          <NTabPane name="wincmd" tab="Windows CMD">
            <NSpace vertical :size="12">
              <div>
                <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
                  <NText strong>前台临时运行</NText>
                  <NButton size="tiny" secondary @click="copy(cmds.windows_cmd.run)">
                    <template #icon><NIcon :size="12"><Copy /></NIcon></template>
                    复制
                  </NButton>
                </NSpace>
                <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
                  <NCode :code="cmds.windows_cmd.run" />
                </div>
              </div>
              <div>
                <NSpace justify="space-between" align="center" style="margin-bottom: 6px">
                  <NText strong>注册为开机自启任务 (管理员 CMD)</NText>
                  <NButton size="tiny" secondary @click="copy(cmds.windows_cmd.service)">
                    <template #icon><NIcon :size="12"><Copy /></NIcon></template>
                    复制
                  </NButton>
                </NSpace>
                <div class="p-3 rounded-lg bg-slate-900 text-slate-100 overflow-x-auto">
                  <NCode :code="cmds.windows_cmd.service" />
                </div>
              </div>
              <NSpace justify="end">
                <NButton size="small" type="primary" secondary @click="downloadScript(cmds.windows_cmd)">
                  <template #icon><NIcon :size="14"><Download /></NIcon></template>
                  下载双击启动脚本 ({{ cmds.windows_cmd.filename }})
                </NButton>
              </NSpace>
            </NSpace>
          </NTabPane>
        </NTabs>
      </NSpace>
    </NSpin>
  </NModal>
</template>
