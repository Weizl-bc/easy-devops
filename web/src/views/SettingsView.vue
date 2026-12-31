<script setup lang="ts">
import { h, onMounted, reactive, ref } from 'vue'
import {
  NButton,
  NCard,
  NDataTable,
  NForm,
  NFormItem,
  NGi,
  NGrid,
  NIcon,
  NInput,
  NInputNumber,
  NModal,
  NPopconfirm,
  NSelect,
  NSpace,
  NStatistic,
  NSwitch,
  NTabPane,
  NTabs,
  NTag,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { Plus, Send, Trash2, Pencil } from 'lucide-vue-next'
import { api } from '../api'
import type { NotificationChannel, SystemSettings } from '../types'
import { formatBytes, notifyTypeLabel } from '../utils/format'

const message = useMessage()
const savingSettings = ref(false)
const cleaning = ref(false)
const settings = reactive<SystemSettings>({
  external_url: '',
  internal_url: '',
  log_retention_days: 30,
  log_max_mb: 200,
  artifact_ttl_hours: 168,
  artifact_max_mb: 2048,
  log_used_bytes: 0,
  artifact_used_bytes: 0,
  artifact_file_count: 0,
})

const channels = ref<NotificationChannel[]>([])
const showChannelModal = ref(false)
const editingCh = ref<NotificationChannel | null>(null)
const chForm = reactive({
  name: '',
  type: 'dingtalk' as NotificationChannel['type'],
  url: '',
  secret: '',
  enabled: true,
})

const pwForm = reactive({
  old_password: '',
  new_password: '',
  confirm_password: '',
})
const savingPw = ref(false)

const typeOptions = [
  { label: '钉钉机器人', value: 'dingtalk' },
  { label: '飞书机器人', value: 'feishu' },
  { label: '企业微信机器人', value: 'wecom' },
  { label: '通用 Webhook', value: 'webhook' },
]

async function loadAll() {
  try {
    const [st, cs] = await Promise.all([
      api.get<SystemSettings>('/api/v1/settings'),
      api.get<NotificationChannel[]>('/api/v1/notifications'),
    ])
    Object.assign(settings, st)
    channels.value = cs
  } catch (e: any) {
    message.error(e.message || '加载设置失败')
  }
}

onMounted(loadAll)

async function saveSettings() {
  savingSettings.value = true
  try {
    const st = await api.put<SystemSettings>('/api/v1/settings', settings)
    Object.assign(settings, st)
    message.success('系统设置已保存')
  } catch (e: any) {
    message.error(e.message || '保存失败')
  } finally {
    savingSettings.value = false
  }
}

async function cleanupNow() {
  cleaning.value = true
  try {
    const res = await api.post<{
      logs_removed: number
      logs_freed_bytes: number
      artifacts_removed: number
      artifacts_freed_bytes: number
    }>('/api/v1/settings/cleanup-now')
    message.success(
      `清理完成：日志目录 ${res.logs_removed} 个（释放 ${formatBytes(res.logs_freed_bytes)}），产物 ${res.artifacts_removed} 个（释放 ${formatBytes(res.artifacts_freed_bytes)}）`,
    )
    loadAll()
  } catch (e: any) {
    message.error(e.message || '清理失败')
  } finally {
    cleaning.value = false
  }
}

function openAddCh() {
  editingCh.value = null
  chForm.name = ''
  chForm.type = 'dingtalk'
  chForm.url = ''
  chForm.secret = ''
  chForm.enabled = true
  showChannelModal.value = true
}

function openEditCh(ch: NotificationChannel) {
  editingCh.value = ch
  chForm.name = ch.name
  chForm.type = ch.type
  chForm.url = ch.url
  chForm.secret = ''
  chForm.enabled = ch.enabled
  showChannelModal.value = true
}

async function saveChannel() {
  if (!chForm.name.trim() || !chForm.url.trim()) {
    message.warning('请填写渠道名称与 Webhook 地址')
    return
  }
  try {
    if (editingCh.value) {
      await api.put(`/api/v1/notifications/${editingCh.value.id}`, chForm)
      message.success('通知渠道已更新')
    } else {
      await api.post('/api/v1/notifications', chForm)
      message.success('通知渠道已添加')
    }
    showChannelModal.value = false
    loadAll()
  } catch (e: any) {
    message.error(e.message || '保存失败')
  }
}

async function testChannel(ch: NotificationChannel) {
  try {
    const res = await api.post<{ ok: boolean; error?: string }>(`/api/v1/notifications/${ch.id}/test`)
    if (res.ok) message.success('测试消息已发送')
    else message.error(`发送失败：${res.error}`)
  } catch (e: any) {
    message.error(e.message || '测试失败')
  }
}

async function deleteChannel(ch: NotificationChannel) {
  try {
    await api.del(`/api/v1/notifications/${ch.id}`)
    message.success('已删除')
    loadAll()
  } catch (e: any) {
    message.error(e.message || '删除失败')
  }
}

async function changePassword() {
  if (pwForm.new_password.length < 6) {
    message.warning('新密码至少 6 位')
    return
  }
  if (pwForm.new_password !== pwForm.confirm_password) {
    message.warning('两次输入的新密码不一致')
    return
  }
  savingPw.value = true
  try {
    await api.post('/api/v1/auth/change-password', {
      old_password: pwForm.old_password,
      new_password: pwForm.new_password,
    })
    message.success('密码修改成功')
    pwForm.old_password = ''
    pwForm.new_password = ''
    pwForm.confirm_password = ''
  } catch (e: any) {
    message.error(e.message || '修改失败')
  } finally {
    savingPw.value = false
  }
}

const chColumns: DataTableColumns<NotificationChannel> = [
  { title: '渠道名称', key: 'name', minWidth: 160 },
  {
    title: '类型',
    key: 'type',
    width: 130,
    render: (row) => h(NTag, { size: 'small', bordered: false, type: 'info' }, { default: () => notifyTypeLabel(row.type) }),
  },
  {
    title: '状态',
    key: 'enabled',
    width: 90,
    render: (row) =>
      h(
        NTag,
        { size: 'small', bordered: false, type: row.enabled ? 'success' : 'default' },
        { default: () => (row.enabled ? '启用' : '停用') },
      ),
  },
  {
    title: '操作',
    key: 'actions',
    width: 200,
    render: (row) =>
      h(
        NSpace,
        { size: 6 },
        {
          default: () => [
            h(
              NButton,
              { size: 'tiny', secondary: true, onClick: () => testChannel(row) },
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Send) }), default: () => '测试' },
            ),
            h(
              NButton,
              { size: 'tiny', quaternary: true, onClick: () => openEditCh(row) },
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Pencil) }), default: () => '编辑' },
            ),
            h(
              NPopconfirm,
              { onPositiveClick: () => deleteChannel(row) },
              {
                trigger: () =>
                  h(
                    NButton,
                    { size: 'tiny', quaternary: true, type: 'error' },
                    { icon: () => h(NIcon, { size: 12 }, { default: () => h(Trash2) }) },
                  ),
                default: () => `确定删除「${row.name}」？`,
              },
            ),
          ],
        },
      ),
  },
]
</script>

<template>
  <NTabs type="line" animated>
    <NTabPane name="general" tab="基础与存储策略">
      <NSpace vertical :size="16">
        <NGrid :cols="4" :x-gap="16" responsive="screen" item-responsive>
          <NGi span="4 m:2 l:1">
            <NCard size="small">
              <NStatistic label="当前数据库引擎" :value="settings.db_driver === 'mysql' ? 'MySQL' : 'SQLite'" />
            </NCard>
          </NGi>
          <NGi span="4 m:2 l:1">
            <NCard size="small">
              <NStatistic label="当前日志占用空间" :value="formatBytes(settings.log_used_bytes)" />
            </NCard>
          </NGi>
          <NGi span="4 m:2 l:1">
            <NCard size="small">
              <NStatistic label="当前产物占用空间" :value="formatBytes(settings.artifact_used_bytes)" />
            </NCard>
          </NGi>
          <NGi span="4 m:2 l:1">
            <NCard size="small">
              <NStatistic label="托管产物文件数" :value="settings.artifact_file_count ?? 0" />
            </NCard>
          </NGi>
        </NGrid>

        <NCard size="small" title="网络地址与自动清理配置">
          <NForm label-placement="top" :model="settings">
            <NGrid :cols="2" :x-gap="16">
              <NGi>
                <NFormItem label="中控内网地址 (用于 Agent 接入 & 内网产物下载)">
                  <NInput v-model:value="settings.internal_url" placeholder="例如：http://10.0.0.10:8080" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="中控外网地址 (可选，用于 Webhook 示例)">
                  <NInput v-model:value="settings.external_url" placeholder="例如：https://deploy.example.com" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="日志保留天数">
                  <NInputNumber v-model:value="settings.log_retention_days" :min="1" :max="3650" style="width: 100%" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="日志总容量上限 (MB)">
                  <NInputNumber v-model:value="settings.log_max_mb" :min="10" :max="102400" style="width: 100%" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="未固定产物过期时间 (小时)">
                  <NInputNumber v-model:value="settings.artifact_ttl_hours" :min="1" :max="8760" style="width: 100%" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="产物总容量上限 (MB)">
                  <NInputNumber v-model:value="settings.artifact_max_mb" :min="50" :max="512000" style="width: 100%" />
                </NFormItem>
              </NGi>
            </NGrid>
            <NSpace :size="10">
              <NButton type="primary" :loading="savingSettings" @click="saveSettings">保存设置</NButton>
              <NButton secondary :loading="cleaning" @click="cleanupNow">立即执行一次空间清理</NButton>
            </NSpace>
          </NForm>
        </NCard>
      </NSpace>
    </NTabPane>

    <NTabPane name="notifications" tab="通知渠道">
      <NCard size="small" title="告警 / 部署结果通知渠道">
        <template #header-extra>
          <NButton size="small" type="primary" @click="openAddCh">
            <template #icon><NIcon :size="14"><Plus /></NIcon></template>
            新增渠道
          </NButton>
        </template>
        <NDataTable :columns="chColumns" :data="channels" :bordered="false" :row-key="(r: NotificationChannel) => r.id" />
      </NCard>
    </NTabPane>

    <NTabPane name="security" tab="账号安全">
      <NCard size="small" title="修改管理员密码" style="max-width: 480px">
        <NForm label-placement="top" :model="pwForm">
          <NFormItem label="原密码">
            <NInput v-model:value="pwForm.old_password" type="password" show-password-on="click" />
          </NFormItem>
          <NFormItem label="新密码 (至少 6 位)">
            <NInput v-model:value="pwForm.new_password" type="password" show-password-on="click" />
          </NFormItem>
          <NFormItem label="确认新密码">
            <NInput v-model:value="pwForm.confirm_password" type="password" show-password-on="click" />
          </NFormItem>
          <NButton type="primary" :loading="savingPw" @click="changePassword">更新密码</NButton>
        </NForm>
      </NCard>
    </NTabPane>
  </NTabs>

  <NModal
    v-model:show="showChannelModal"
    preset="card"
    :title="editingCh ? '编辑通知渠道' : '新增通知渠道'"
    style="width: 540px; max-width: 94vw"
  >
    <NForm label-placement="top" :model="chForm">
      <NFormItem label="渠道名称" required>
        <NInput v-model:value="chForm.name" placeholder="例如：运维告警群" />
      </NFormItem>
      <NFormItem label="类型">
        <NSelect v-model:value="chForm.type" :options="typeOptions" />
      </NFormItem>
      <NFormItem label="Webhook URL" required>
        <NInput v-model:value="chForm.url" placeholder="https://oapi.dingtalk.com/robot/send?access_token=..." />
      </NFormItem>
      <NFormItem :label="editingCh?.has_secret ? '加签密钥 Secret (已保存，留空不变)' : '加签密钥 Secret (可选)'">
        <NInput v-model:value="chForm.secret" type="password" show-password-on="click" />
      </NFormItem>
      <NFormItem label="是否启用">
        <NSwitch v-model:value="chForm.enabled" />
      </NFormItem>
    </NForm>
    <template #footer>
      <NSpace justify="end">
        <NButton @click="showChannelModal = false">取消</NButton>
        <NButton type="primary" @click="saveChannel">保存</NButton>
      </NSpace>
    </template>
  </NModal>
</template>
