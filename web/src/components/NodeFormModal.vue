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
      { label: '自动 (默认 cmd)', value: '' },
      { label: 'CMD', value: 'cmd' },
      { label: 'PowerShell', value: 'powershell' },
      { label: 'PowerShell Core (pwsh)', value: 'pwsh' },
    ]
  }
  return [
    { label: '自动 (默认 sh)', value: '' },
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
    message.warning('请输入节点名称')
    return
  }
  if (form.mode === 'ssh' && !form.ssh_host.trim()) {
    message.warning('请输入 SSH 主机地址')
    return
  }
  saving.value = true
  try {
    let saved: Node
    if (props.node) {
      saved = await api.put<Node>(`/api/v1/nodes/${props.node.id}`, form)
      message.success('节点已更新')
    } else {
      saved = await api.post<Node>('/api/v1/nodes', form)
      message.success('节点已创建')
    }
    emit('saved', saved)
    emit('update:show', false)
  } catch (e: any) {
    message.error(e.message || '保存失败')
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
      message.success(`SSH 连接成功: ${res.output || 'OK'}`)
    } else {
      message.error(`SSH 连接失败: ${res.error}`)
    }
  } catch (e: any) {
    message.error(e.message || '测试失败')
  } finally {
    testing.value = false
  }
}
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    :title="isEdit ? '编辑节点' : '新增节点'"
    style="width: 640px; max-width: 94vw"
    @update:show="emit('update:show', $event)"
  >
    <NForm label-placement="top" :model="form">
      <NGrid :cols="2" :x-gap="16">
        <NGi>
          <NFormItem label="节点名称" required>
            <NInput v-model:value="form.name" placeholder="例如：内网应用机-01" />
          </NFormItem>
        </NGi>
        <NGi>
          <NFormItem label="接入模式">
            <NRadioGroup v-model:value="form.mode" :disabled="isEdit">
              <NRadioButton v-if="isLocal" value="local">本机中控</NRadioButton>
              <NRadioButton value="agent">Agent (推荐)</NRadioButton>
              <NRadioButton value="ssh">SSH 免装</NRadioButton>
            </NRadioGroup>
          </NFormItem>
        </NGi>
        <NGi>
          <NFormItem label="操作系统">
            <NSelect v-model:value="form.os_type" :options="osOptions" :disabled="isLocal" />
          </NFormItem>
        </NGi>
        <NGi>
          <NFormItem label="默认 Shell">
            <NSelect v-model:value="form.default_shell" :options="shellOptions" />
          </NFormItem>
        </NGi>
      </NGrid>

      <NFormItem label="标签分组 (用于按组批量触发)">
        <NDynamicTags v-model:value="form.tags" />
      </NFormItem>

      <NFormItem label="备注说明">
        <NInput v-model:value="form.description" placeholder="可选：机房位置、用途等" />
      </NFormItem>

      <template v-if="form.mode === 'agent' && !isEdit">
        <NAlert type="info" :show-icon="true">
          创建后可在节点列表点击「接入命令」，一键复制 Linux / macOS / Windows 的启动与开机自启命令。Agent 主动连回中控，内网机无需开放任何入站端口。
        </NAlert>
      </template>

      <template v-if="form.mode === 'ssh'">
        <NGrid :cols="3" :x-gap="12">
          <NGi :span="2">
            <NFormItem label="SSH 主机 / IP" required>
              <NInput v-model:value="form.ssh_host" placeholder="192.168.1.20" />
            </NFormItem>
          </NGi>
          <NGi>
            <NFormItem label="端口">
              <NInputNumber v-model:value="form.ssh_port" :min="1" :max="65535" style="width: 100%" />
            </NFormItem>
          </NGi>
        </NGrid>

        <NGrid :cols="2" :x-gap="12">
          <NGi>
            <NFormItem label="SSH 用户名">
              <NInput v-model:value="form.ssh_user" placeholder="root" />
            </NFormItem>
          </NGi>
          <NGi>
            <NFormItem label="认证方式">
              <NRadioGroup v-model:value="form.ssh_auth_type">
                <NRadioButton value="password">密码</NRadioButton>
                <NRadioButton value="key">私钥</NRadioButton>
              </NRadioGroup>
            </NFormItem>
          </NGi>
        </NGrid>

        <NFormItem
          v-if="form.ssh_auth_type === 'password'"
          :label="isEdit && node?.has_ssh_password ? 'SSH 密码 (已保存，留空表示保持不变)' : 'SSH 密码'"
        >
          <NInput
            v-model:value="form.ssh_password"
            type="password"
            show-password-on="click"
            placeholder="密码会经 AES-256-GCM 加密存储"
          />
        </NFormItem>

        <template v-else>
          <NFormItem
            :label="isEdit && node?.has_ssh_private_key ? 'SSH 私钥 (已保存，留空表示保持不变)' : 'SSH 私钥 (PEM 格式)'"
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
            :label="isEdit && node?.has_ssh_passphrase ? '私钥口令 (已保存，留空不变)' : '私钥口令 (可选)'"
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
            测试 SSH 连通性
          </NButton>
          <NText v-else depth="3" style="font-size: 12px">所有敏感凭证均加密保存</NText>
        </div>
        <NSpace>
          <NButton @click="emit('update:show', false)">取消</NButton>
          <NButton type="primary" :loading="saving" @click="onSave">保存节点</NButton>
        </NSpace>
      </NSpace>
    </template>
  </NModal>
</template>
