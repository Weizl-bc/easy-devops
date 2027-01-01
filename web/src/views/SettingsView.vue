<script setup lang="ts">
import { computed, h, onMounted, reactive, ref } from 'vue'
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
import { useI18n } from '../i18n'
import type { NotificationChannel, SystemSettings } from '../types'
import { formatBytes, notifyTypeLabel } from '../utils/format'

const message = useMessage()
const { t } = useI18n()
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

const typeOptions = computed(() => [
  { label: t('settings.typeDingtalk'), value: 'dingtalk' },
  { label: t('settings.typeFeishu'), value: 'feishu' },
  { label: t('settings.typeWecom'), value: 'wecom' },
  { label: t('settings.typeWebhook'), value: 'webhook' },
])

async function loadAll() {
  try {
    const [st, cs] = await Promise.all([
      api.get<SystemSettings>('/api/v1/settings'),
      api.get<NotificationChannel[]>('/api/v1/notifications'),
    ])
    Object.assign(settings, st)
    channels.value = cs
  } catch (e: any) {
    message.error(e.message || t('settings.loadFailed'))
  }
}

onMounted(loadAll)

async function saveSettings() {
  savingSettings.value = true
  try {
    const st = await api.put<SystemSettings>('/api/v1/settings', settings)
    Object.assign(settings, st)
    message.success(t('settings.saved'))
  } catch (e: any) {
    message.error(e.message || t('common.saveFailed'))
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
      t('settings.cleanupDone', {
        logs: res.logs_removed,
        logBytes: formatBytes(res.logs_freed_bytes),
        artifacts: res.artifacts_removed,
        artifactBytes: formatBytes(res.artifacts_freed_bytes),
      }),
    )
    loadAll()
  } catch (e: any) {
    message.error(e.message || t('settings.cleanupFailed'))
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
    message.warning(t('settings.channelRequired'))
    return
  }
  try {
    if (editingCh.value) {
      await api.put(`/api/v1/notifications/${editingCh.value.id}`, chForm)
      message.success(t('settings.channelUpdated'))
    } else {
      await api.post('/api/v1/notifications', chForm)
      message.success(t('settings.channelCreated'))
    }
    showChannelModal.value = false
    loadAll()
  } catch (e: any) {
    message.error(e.message || t('common.saveFailed'))
  }
}

async function testChannel(ch: NotificationChannel) {
  try {
    const res = await api.post<{ ok: boolean; error?: string }>(`/api/v1/notifications/${ch.id}/test`)
    if (res.ok) message.success(t('settings.channelTestOk'))
    else message.error(t('settings.channelTestFail', { error: res.error || '' }))
  } catch (e: any) {
    message.error(e.message || t('common.testFailed'))
  }
}

async function deleteChannel(ch: NotificationChannel) {
  try {
    await api.del(`/api/v1/notifications/${ch.id}`)
    message.success(t('common.deleted'))
    loadAll()
  } catch (e: any) {
    message.error(e.message || t('common.deleteFailed'))
  }
}

async function changePassword() {
  if (pwForm.new_password.length < 6) {
    message.warning(t('settings.newPasswordTooShort'))
    return
  }
  if (pwForm.new_password !== pwForm.confirm_password) {
    message.warning(t('settings.newPasswordMismatch'))
    return
  }
  savingPw.value = true
  try {
    await api.post('/api/v1/auth/change-password', {
      old_password: pwForm.old_password,
      new_password: pwForm.new_password,
    })
    message.success(t('settings.passwordUpdated'))
    pwForm.old_password = ''
    pwForm.new_password = ''
    pwForm.confirm_password = ''
  } catch (e: any) {
    message.error(e.message || t('settings.passwordUpdateFailed'))
  } finally {
    savingPw.value = false
  }
}

const chColumns = computed<DataTableColumns<NotificationChannel>>(() => [
  { title: t('settings.channelName'), key: 'name', minWidth: 160 },
  {
    title: t('settings.channelType'),
    key: 'type',
    width: 130,
    render: (row) => h(NTag, { size: 'small', bordered: false, type: 'info' }, { default: () => notifyTypeLabel(row.type) }),
  },
  {
    title: t('settings.channelStatus'),
    key: 'enabled',
    width: 90,
    render: (row) =>
      h(
        NTag,
        { size: 'small', bordered: false, type: row.enabled ? 'success' : 'default' },
        { default: () => (row.enabled ? t('common.enabled') : t('common.disabled')) },
      ),
  },
  {
    title: t('common.actions'),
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
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Send) }), default: () => t('common.test') },
            ),
            h(
              NButton,
              { size: 'tiny', quaternary: true, onClick: () => openEditCh(row) },
              { icon: () => h(NIcon, { size: 12 }, { default: () => h(Pencil) }), default: () => t('common.edit') },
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
                default: () => t('settings.channelDeleteConfirm', { name: row.name }),
              },
            ),
          ],
        },
      ),
  },
])
</script>

<template>
  <NTabs type="line" animated>
    <NTabPane name="general" :tab="t('settings.tabGeneral')">
      <NSpace vertical :size="16">
        <NGrid :cols="4" :x-gap="16" responsive="screen" item-responsive>
          <NGi span="4 m:2 l:1">
            <NCard size="small">
              <NStatistic :label="t('settings.dbEngine')" :value="settings.db_driver === 'mysql' ? 'MySQL' : 'SQLite'" />
            </NCard>
          </NGi>
          <NGi span="4 m:2 l:1">
            <NCard size="small">
              <NStatistic :label="t('settings.logUsed')" :value="formatBytes(settings.log_used_bytes)" />
            </NCard>
          </NGi>
          <NGi span="4 m:2 l:1">
            <NCard size="small">
              <NStatistic :label="t('settings.artifactUsed')" :value="formatBytes(settings.artifact_used_bytes)" />
            </NCard>
          </NGi>
          <NGi span="4 m:2 l:1">
            <NCard size="small">
              <NStatistic :label="t('settings.artifactCount')" :value="settings.artifact_file_count ?? 0" />
            </NCard>
          </NGi>
        </NGrid>

        <NCard size="small" :title="t('settings.networkCard')">
          <NForm label-placement="top" :model="settings">
            <NGrid :cols="2" :x-gap="16">
              <NGi>
                <NFormItem :label="t('settings.internalUrl')">
                  <NInput v-model:value="settings.internal_url" :placeholder="t('settings.internalUrlPlaceholder')" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem :label="t('settings.externalUrl')">
                  <NInput v-model:value="settings.external_url" :placeholder="t('settings.externalUrlPlaceholder')" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem :label="t('settings.logRetentionDays')">
                  <NInputNumber v-model:value="settings.log_retention_days" :min="1" :max="3650" style="width: 100%" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem :label="t('settings.logMaxMb')">
                  <NInputNumber v-model:value="settings.log_max_mb" :min="10" :max="102400" style="width: 100%" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem :label="t('settings.artifactTtlHours')">
                  <NInputNumber v-model:value="settings.artifact_ttl_hours" :min="1" :max="8760" style="width: 100%" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem :label="t('settings.artifactMaxMb')">
                  <NInputNumber v-model:value="settings.artifact_max_mb" :min="50" :max="512000" style="width: 100%" />
                </NFormItem>
              </NGi>
            </NGrid>
            <NSpace :size="10">
              <NButton type="primary" :loading="savingSettings" @click="saveSettings">{{ t('settings.saveSettings') }}</NButton>
              <NButton secondary :loading="cleaning" @click="cleanupNow">{{ t('settings.cleanupNow') }}</NButton>
            </NSpace>
          </NForm>
        </NCard>
      </NSpace>
    </NTabPane>

    <NTabPane name="notifications" :tab="t('settings.tabNotifications')">
      <NCard size="small" :title="t('settings.channelCard')">
        <template #header-extra>
          <NButton size="small" type="primary" @click="openAddCh">
            <template #icon><NIcon :size="14"><Plus /></NIcon></template>
            {{ t('settings.addChannel') }}
          </NButton>
        </template>
        <NDataTable :columns="chColumns" :data="channels" :bordered="false" :row-key="(r: NotificationChannel) => r.id" />
      </NCard>
    </NTabPane>

    <NTabPane name="security" :tab="t('settings.tabSecurity')">
      <NCard size="small" :title="t('settings.passwordCard')" style="max-width: 480px">
        <NForm label-placement="top" :model="pwForm">
          <NFormItem :label="t('settings.oldPassword')">
            <NInput v-model:value="pwForm.old_password" type="password" show-password-on="click" />
          </NFormItem>
          <NFormItem :label="t('settings.newPassword')">
            <NInput v-model:value="pwForm.new_password" type="password" show-password-on="click" />
          </NFormItem>
          <NFormItem :label="t('settings.confirmNewPassword')">
            <NInput v-model:value="pwForm.confirm_password" type="password" show-password-on="click" />
          </NFormItem>
          <NButton type="primary" :loading="savingPw" @click="changePassword">{{ t('settings.updatePassword') }}</NButton>
        </NForm>
      </NCard>
    </NTabPane>
  </NTabs>

  <NModal
    v-model:show="showChannelModal"
    preset="card"
    :title="editingCh ? t('settings.editChannel') : t('settings.addChannel')"
    style="width: 540px; max-width: 94vw"
  >
    <NForm label-placement="top" :model="chForm">
      <NFormItem :label="t('settings.channelName')" required>
        <NInput v-model:value="chForm.name" :placeholder="t('settings.channelNamePlaceholder')" />
      </NFormItem>
      <NFormItem :label="t('settings.channelType')">
        <NSelect v-model:value="chForm.type" :options="typeOptions" />
      </NFormItem>
      <NFormItem label="Webhook URL" required>
        <NInput v-model:value="chForm.url" placeholder="https://oapi.dingtalk.com/robot/send?access_token=..." />
      </NFormItem>
      <NFormItem :label="editingCh?.has_secret ? t('settings.channelSecretKeep') : t('settings.channelSecret')">
        <NInput v-model:value="chForm.secret" type="password" show-password-on="click" />
      </NFormItem>
      <NFormItem :label="t('settings.channelEnabled')">
        <NSwitch v-model:value="chForm.enabled" />
      </NFormItem>
    </NForm>
    <template #footer>
      <NSpace justify="end">
        <NButton @click="showChannelModal = false">{{ t('common.cancel') }}</NButton>
        <NButton type="primary" @click="saveChannel">{{ t('common.save') }}</NButton>
      </NSpace>
    </template>
  </NModal>
</template>
