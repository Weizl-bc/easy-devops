<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import {
  NAlert,
  NButton,
  NDynamicTags,
  NForm,
  NFormItem,
  NGrid,
  NGi,
  NInput,
  NInputNumber,
  NModal,
  NRadioButton,
  NRadioGroup,
  NSelect,
  NSpace,
  NText,
  useMessage,
} from 'naive-ui'
import { api } from '../api'
import { useI18n } from '../i18n'
import type { Node, NodeUpsertPayload } from '../types'

const props = defineProps<{
  show: boolean
  node: Node | null
}>()

const emit = defineEmits<{
  'update:show': [v: boolean]
  saved: [node: Node]
}>()

const message = useMessage()
const { t } = useI18n()
const saving = ref(false)
const testing = ref(false)

const form = reactive<NodeUpsertPayload>({
  name: '',
  description: '',
  mode: 'agent',
  os_type: 'linux',
  default_shell: '',
  tags: [],
  ssh_host: '',
  ssh_port: 22,
  ssh_user: 'root',
  ssh_auth_type: 'password',
  ssh_password: '',
  ssh_private_key: '',
  ssh_passphrase: '',
})

const isEdit = computed(() => !!props.node)
const isLocal = computed(() => props.node?.mode === 'local')

const osOptions = [
  { label: 'Linux', value: 'linux' },
  { label: 'macOS', value: 'darwin' },
  { label: 'Windows', value: 'windows' },
]

const shellOptions = computed(() => {
  if (form.os_type === 'windows') {
    return [
      { label: t('nodeForm.shellAutoCmd'), value: '' },
      { label: 'CMD', value: 'cmd' },
      { label: 'PowerShell', value: 'powershell' },
      { label: 'PowerShell Core (pwsh)', value: 'pwsh' },
    ]
  }
  return [
    { label: t('nodeForm.shellAutoSh'), value: '' },
    { label: 'sh', value: 'sh' },
    { label: 'bash', value: 'bash' },
    { label: 'zsh', value: 'zsh' },
  ]
})

watch(
  () => props.show,
  (val) => {
    if (!val) return
    if (props.node) {
      form.name = props.node.name
      form.description = props.node.description
      form.mode = props.node.mode
      form.os_type = props.node.os_type || 'linux'
      form.default_shell = props.node.default_shell || ''
      form.tags = [...(props.node.tags || [])]
      form.ssh_host = props.node.ssh_host || ''
      form.ssh_port = props.node.ssh_port || 22
      form.ssh_user = props.node.ssh_user || 'root'
      form.ssh_auth_type = props.node.ssh_auth_type || 'password'
      form.ssh_password = ''
      form.ssh_private_key = ''
      form.ssh_passphrase = ''
    } else {
      form.name = ''
      form.description = ''
      form.mode = 'agent'
      form.os_type = 'linux'
      form.default_shell = ''
      form.tags = []
      form.ssh_host = ''
      form.ssh_port = 22
      form.ssh_user = 'root'
      form.ssh_auth_type = 'password'
      form.ssh_password = ''
      form.ssh_private_key = ''
      form.ssh_passphrase = ''
    }
  },
)

async function onSave() {
  if (!form.name.trim()) {
    message.warning(t('nodeForm.nameRequired'))
    return
  }
  if (form.mode === 'ssh' && !form.ssh_host.trim()) {
    message.warning(t('nodeForm.sshHostRequired'))
    return
  }
  saving.value = true
  try {
    let saved: Node
    if (props.node) {
      saved = await api.put<Node>(`/api/v1/nodes/${props.node.id}`, form)
      message.success(t('nodeForm.updated'))
    } else {
      saved = await api.post<Node>('/api/v1/nodes', form)
      message.success(t('nodeForm.created'))
    }
    emit('saved', saved)
    emit('update:show', false)
  } catch (e: any) {
    message.error(e.message || t('common.saveFailed'))
  } finally {
    saving.value = false
  }
}

async function onTestSSH() {
  if (!props.node) return
  testing.value = true
  try {
    const res = await api.post<{ ok: boolean; output?: string; error?: string }>(
      `/api/v1/nodes/${props.node.id}/test-ssh`,
    )
    if (res.ok) {
      message.success(t('nodes.sshOk', { output: res.output || 'OK' }))
    } else {
      message.error(t('nodes.sshFail', { error: res.error || '' }))
    }
  } catch (e: any) {
    message.error(e.message || t('common.testFailed'))
  } finally {
    testing.value = false
  }
}
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    :title="isEdit ? t('nodeForm.titleEdit') : t('nodeForm.titleAdd')"
    style="width: 640px; max-width: 94vw"
    @update:show="emit('update:show', $event)"
  >
    <NForm label-placement="top" :model="form">
      <NGrid :cols="2" :x-gap="16">
        <NGi>
          <NFormItem :label="t('nodeForm.name')" required>
            <NInput v-model:value="form.name" :placeholder="t('nodeForm.namePlaceholder')" />
          </NFormItem>
        </NGi>
        <NGi>
          <NFormItem :label="t('nodeForm.mode')">
            <NRadioGroup v-model:value="form.mode" :disabled="isEdit">
              <NRadioButton v-if="isLocal" value="local">{{ t('format.mode.local') }}</NRadioButton>
              <NRadioButton value="agent">{{ t('nodeForm.modeAgentRec') }}</NRadioButton>
              <NRadioButton value="ssh">{{ t('format.mode.ssh') }}</NRadioButton>
            </NRadioGroup>
          </NFormItem>
        </NGi>
        <NGi>
          <NFormItem :label="t('nodeForm.os')">
            <NSelect v-model:value="form.os_type" :options="osOptions" :disabled="isLocal" />
          </NFormItem>
        </NGi>
        <NGi>
          <NFormItem :label="t('nodeForm.defaultShell')">
            <NSelect v-model:value="form.default_shell" :options="shellOptions" />
          </NFormItem>
        </NGi>
      </NGrid>

      <NFormItem :label="t('nodeForm.tags')">
        <NDynamicTags v-model:value="form.tags" />
      </NFormItem>

      <NFormItem :label="t('nodeForm.description')">
        <NInput v-model:value="form.description" :placeholder="t('nodeForm.descPlaceholder')" />
      </NFormItem>

      <template v-if="form.mode === 'agent' && !isEdit">
        <NAlert type="info" :show-icon="true">
          {{ t('nodeForm.agentTip') }}
        </NAlert>
      </template>

      <template v-if="form.mode === 'ssh'">
        <NGrid :cols="3" :x-gap="12">
          <NGi :span="2">
            <NFormItem :label="t('nodeForm.sshHost')" required>
              <NInput v-model:value="form.ssh_host" placeholder="192.168.1.20" />
            </NFormItem>
          </NGi>
          <NGi>
            <NFormItem :label="t('nodeForm.sshPort')">
              <NInputNumber v-model:value="form.ssh_port" :min="1" :max="65535" style="width: 100%" />
            </NFormItem>
          </NGi>
        </NGrid>

        <NGrid :cols="2" :x-gap="12">
          <NGi>
            <NFormItem :label="t('nodeForm.sshUser')">
              <NInput v-model:value="form.ssh_user" placeholder="root" />
            </NFormItem>
          </NGi>
          <NGi>
            <NFormItem :label="t('nodeForm.sshAuthType')">
              <NRadioGroup v-model:value="form.ssh_auth_type">
                <NRadioButton value="password">{{ t('nodeForm.authPassword') }}</NRadioButton>
                <NRadioButton value="key">{{ t('nodeForm.authKey') }}</NRadioButton>
              </NRadioGroup>
            </NFormItem>
          </NGi>
        </NGrid>

        <NFormItem
          v-if="form.ssh_auth_type === 'password'"
          :label="isEdit && node?.has_ssh_password ? t('nodeForm.sshPasswordKeep') : t('nodeForm.sshPassword')"
        >
          <NInput
            v-model:value="form.ssh_password"
            type="password"
            show-password-on="click"
            :placeholder="t('nodeForm.sshPasswordPlaceholder')"
          />
        </NFormItem>

        <template v-else>
          <NFormItem
            :label="isEdit && node?.has_ssh_private_key ? t('nodeForm.sshKeyKeep') : t('nodeForm.sshKey')"
          >
            <NInput
              v-model:value="form.ssh_private_key"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 6 }"
              class="mono-font"
              placeholder="-----BEGIN OPENSSH PRIVATE KEY-----"
            />
          </NFormItem>
          <NFormItem
            :label="isEdit && node?.has_ssh_passphrase ? t('nodeForm.sshPassphraseKeep') : t('nodeForm.sshPassphrase')"
          >
            <NInput v-model:value="form.ssh_passphrase" type="password" show-password-on="click" />
          </NFormItem>
        </template>
      </template>
    </NForm>

    <template #footer>
      <NSpace justify="space-between" align="center">
        <div>
          <NButton
            v-if="isEdit && node?.mode === 'ssh'"
            :loading="testing"
            secondary
            @click="onTestSSH"
          >
            {{ t('nodeForm.testSSH') }}
          </NButton>
          <NText v-else depth="3" style="font-size: 12px">{{ t('nodeForm.encryptHint') }}</NText>
        </div>
        <NSpace>
          <NButton @click="emit('update:show', false)">{{ t('common.cancel') }}</NButton>
          <NButton type="primary" :loading="saving" @click="onSave">{{ t('nodeForm.saveNode') }}</NButton>
        </NSpace>
      </NSpace>
    </template>
  </NModal>
</template>
