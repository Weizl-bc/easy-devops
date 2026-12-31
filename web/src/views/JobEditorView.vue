<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NAlert,
  NButton,
  NCard,
  NCheckbox,
  NCheckboxGroup,
  NDynamicInput,
  NForm,
  NFormItem,
  NGi,
  NGrid,
  NIcon,
  NInput,
  NInputNumber,
  NPageHeader,
  NPopconfirm,
  NRadioButton,
  NRadioGroup,
  NSelect,
  NSpace,
  NSpin,
  NSwitch,
  NTag,
  NText,
  useMessage,
} from 'naive-ui'
import { KeyRound, Save } from 'lucide-vue-next'
import { api } from '../api'
import ScriptEditor from '../components/ScriptEditor.vue'
import type { Job, JobUpsertPayload, Node, NotificationChannel } from '../types'
import { formatTime, modeLabel, notifyTypeLabel, osLabel } from '../utils/format'

const route = useRoute()
const router = useRouter()
const message = useMessage()

const jobId = computed(() => route.params.id as string | undefined)
const isEdit = computed(() => !!jobId.value)
const loading = ref(false)
const saving = ref(false)

const nodes = ref<Node[]>([])
const channels = ref<NotificationChannel[]>([])
const existingJob = ref<Job | null>(null)
const cronPreview = ref<{ valid: boolean; next_run?: string; error?: string } | null>(null)

const form = reactive<JobUpsertPayload>({
  name: '',
  description: '',
  target_node_ids: [],
  target_tags: [],
  strategy: 'parallel',
  fail_fast: false,
  allow_concurrent: false,
  detached: false,
  timeout_sec: 600,
  work_dir: '',
  shell_override: '',
  script_default: '',
  script_linux: '',
  script_darwin: '',
  script_windows: '',
  pre_script_enabled: false,
  pre_script: '',
  params: [],
  env_vars: [],
  webhook_enabled: true,
  webhook_hmac_secret: '',
  webhook_ip_whitelist: '',
  cron_enabled: false,
  cron_expr: '',
  notify_channel_ids: [],
  notify_on: ['failed', 'partial_failed', 'timeout'],
})

const nodeOptions = computed(() =>
  nodes.value.map((n) => ({
    label: `${n.name} (${osLabel(n.os_type)} / ${modeLabel(n.mode)})`,
    value: n.id,
  })),
)

const tagOptions = computed(() => {
  const set = new Set<string>()
  for (const n of nodes.value) {
    for (const t of n.tags || []) set.add(t)
  }
  return Array.from(set).map((t) => ({ label: t, value: t }))
})

const channelOptions = computed(() =>
  channels.value.map((c) => ({
    label: `${c.name} (${notifyTypeLabel(c.type)})`,
    value: c.id,
  })),
)

const shellOptions = [
  { label: '自动 (按目标节点默认)', value: '' },
  { label: 'sh', value: 'sh' },
  { label: 'bash', value: 'bash' },
  { label: 'zsh', value: 'zsh' },
  { label: 'cmd (Windows)', value: 'cmd' },
  { label: 'powershell (Windows)', value: 'powershell' },
]

const paramKeys = computed(() =>
  (form.params || []).map((p) => p.key.trim()).filter(Boolean),
)

const cronPresets = [
  { label: '每小时', expr: '0 * * * *' },
  { label: '每天 02:00', expr: '0 2 * * *' },
  { label: '工作日 09:00', expr: '0 9 * * 1-5' },
  { label: '每周一 03:00', expr: '0 3 * * 1' },
]

onMounted(async () => {
  loading.value = true
  try {
    const [ns, cs] = await Promise.all([
      api.get<Node[]>('/api/v1/nodes'),
      api.get<NotificationChannel[]>('/api/v1/notifications'),
    ])
    nodes.value = ns
    channels.value = cs
    if (jobId.value) {
      const j = await api.get<Job>(`/api/v1/jobs/${jobId.value}`)
      existingJob.value = j
      Object.assign(form, {
        name: j.name,
        description: j.description,
        target_node_ids: [...(j.target_node_ids || [])],
        target_tags: [...(j.target_tags || [])],
        strategy: j.strategy || 'parallel',
        fail_fast: j.fail_fast,
        allow_concurrent: j.allow_concurrent,
        detached: !!j.detached,
        timeout_sec: j.timeout_sec || 600,
        work_dir: j.work_dir || '',
        shell_override: j.shell_override || '',
        script_default: j.script_default || '',
        script_linux: j.script_linux || '',
        script_darwin: j.script_darwin || '',
        script_windows: j.script_windows || '',
        pre_script_enabled: j.pre_script_enabled,
        pre_script: j.pre_script || '',
        params: (j.params || []).map((p) => ({ ...p })),
        env_vars: (j.env_vars || []).map((ev) => ({ ...ev })),
        webhook_enabled: j.webhook_enabled,
        webhook_hmac_secret: '',
        webhook_ip_whitelist: j.webhook_ip_whitelist || '',
        cron_enabled: j.cron_enabled,
        cron_expr: j.cron_expr || '',
        notify_channel_ids: [...(j.notify_channel_ids || [])],
        notify_on: [...(j.notify_on || [])],
      })
      if (form.cron_expr) {
        validateCron()
      }
    }
  } catch (e: any) {
    message.error(e.message || '加载失败')
  } finally {
    loading.value = false
  }
})

async function validateCron() {
  if (!form.cron_expr.trim()) {
    cronPreview.value = null
    return
  }
  try {
    cronPreview.value = await api.post('/api/v1/cron/validate', { expr: form.cron_expr })
  } catch {
    cronPreview.value = null
  }
}

async function onResetToken() {
  if (!jobId.value) return
  try {
    const j = await api.post<Job>(`/api/v1/jobs/${jobId.value}/reset-token`)
    existingJob.value = j
    message.success('Webhook Token 已重置')
  } catch (e: any) {
    message.error(e.message || '重置失败')
  }
}

async function onSave() {
  if (!form.name.trim()) {
    message.warning('请输入任务名称')
    return
  }
  if (form.target_node_ids.length === 0 && form.target_tags.length === 0) {
    message.warning('请至少选择一个目标节点或标签分组')
    return
  }
  saving.value = true
  try {
    if (jobId.value) {
      await api.put(`/api/v1/jobs/${jobId.value}`, form)
      message.success('任务已更新')
    } else {
      await api.post('/api/v1/jobs', form)
      message.success('任务已创建')
    }
    router.push('/jobs')
  } catch (e: any) {
    message.error(e.message || '保存失败')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <NSpin :show="loading">
    <NSpace vertical :size="16">
      <NPageHeader :title="isEdit ? `编辑任务：${existingJob?.name || ''}` : '新建部署任务'" @back="router.push('/jobs')">
        <template #extra>
          <NSpace>
            <NButton @click="router.push('/jobs')">取消</NButton>
            <NButton type="primary" :loading="saving" @click="onSave">
              <template #icon><NIcon :size="14"><Save /></NIcon></template>
              保存任务
            </NButton>
          </NSpace>
        </template>
      </NPageHeader>

      <NForm label-placement="top" :model="form">
        <NSpace vertical :size="16">
          <!-- 基础信息与目标 -->
          <NCard title="基础信息与目标节点" size="small">
            <NGrid :cols="2" :x-gap="16">
              <NGi>
                <NFormItem label="任务名称" required>
                  <NInput v-model:value="form.name" placeholder="例如：核心 API 服务发布" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="描述说明">
                  <NInput v-model:value="form.description" placeholder="可选：部署范围与注意事项" />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="指定目标节点">
                  <NSelect
                    v-model:value="form.target_node_ids"
                    multiple
                    filterable
                    placeholder="选择需要下发的节点"
                    :options="nodeOptions"
                  />
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem label="或按标签分组动态匹配">
                  <NSelect
                    v-model:value="form.target_tags"
                    multiple
                    filterable
                    tag
                    placeholder="选择或输入标签（与指定节点取并集）"
                    :options="tagOptions"
                  />
                </NFormItem>
              </NGi>
            </NGrid>
          </NCard>

          <!-- 执行策略 -->
          <NCard title="执行策略" size="small">
            <NGrid :cols="4" :x-gap="16" responsive="screen" item-responsive>
              <NGi span="4 m:2 l:1">
                <NFormItem label="多机调度方式">
                  <NRadioGroup v-model:value="form.strategy">
                    <NRadioButton value="parallel">并行</NRadioButton>
                    <NRadioButton value="serial">串行滚动</NRadioButton>
                  </NRadioGroup>
                </NFormItem>
              </NGi>
              <NGi span="4 m:2 l:1">
                <NFormItem label="超时时间 (秒)">
                  <NInputNumber v-model:value="form.timeout_sec" :min="10" :max="86400" style="width: 100%" />
                </NFormItem>
              </NGi>
              <NGi span="4 m:2 l:1">
                <NFormItem label="覆盖 Shell (可选)">
                  <NSelect v-model:value="form.shell_override" :options="shellOptions" />
                </NFormItem>
              </NGi>
              <NGi span="4 m:2 l:1">
                <NFormItem label="工作目录 (可选)">
                  <NInput v-model:value="form.work_dir" placeholder="例如：/opt/app" />
                </NFormItem>
              </NGi>
            </NGrid>
            <NSpace :size="24" wrap>
              <NSpace align="center" :size="8">
                <NSwitch v-model:value="form.fail_fast" />
                <NText>失败即停 (Fail-Fast)</NText>
              </NSpace>
              <NSpace align="center" :size="8">
                <NSwitch v-model:value="form.allow_concurrent" />
                <NText>允许同一任务并发执行</NText>
              </NSpace>
              <NSpace align="center" :size="8">
                <NSwitch v-model:value="form.detached" />
                <NText>后台脱离执行（拉起常驻项目）</NText>
              </NSpace>
            </NSpace>
            <NAlert v-if="form.detached" type="info" :show-icon="true" style="margin-top: 12px">
              开启后脚本将在目标机独立会话后台启动（无需手写 <code>nohup ... &amp;</code> 或 <code>Start-Process</code>），可直接写 <code>npm run dev</code>、<code>java -jar</code>、<code>python app.py</code> 等常驻命令，不阻塞等待退出，也不会随任务超时或 Agent 断连而终止。
            </NAlert>
          </NCard>

          <!-- V2 中控前置准备步骤 -->
          <NCard title="中控前置准备步骤（离线内网产物分发）" size="small">
            <template #header-extra>
              <NSwitch v-model:value="form.pre_script_enabled" />
            </template>
            <NSpace v-if="form.pre_script_enabled" vertical :size="10">
              <NAlert type="info" :show-icon="true">
                前置脚本将在<strong>连通外网的中控机</strong>执行，工作目录为 <code>$EASY_ARTIFACT_DIR</code>。
                将需要分发给无外网内网机的包/镜像写入该目录后，中控会自动托管并通过 <code>$EASY_ARTIFACT_BASE_URL/&lt;文件名&gt;</code> 提供内网高速下载。
              </NAlert>
              <NInput
                v-model:value="form.pre_script"
                type="textarea"
                :autosize="{ minRows: 5, maxRows: 12 }"
                class="mono-font"
                placeholder="#!/bin/sh&#10;set -e&#10;# 示例：从外网下载构建包保存到 $EASY_ARTIFACT_DIR&#10;# curl -fsSL https://example.com/app-{{.VERSION}}.tar.gz -o &quot;$EASY_ARTIFACT_DIR/app.tar.gz&quot;"
              />
            </NSpace>
            <NText v-else depth="3">
              开启后可先在中控机拉取外网构建物，再自动分发给无外网的内网节点。
            </NText>
          </NCard>

          <!-- 跨平台部署脚本 -->
          <ScriptEditor
            v-model:script-default="form.script_default"
            v-model:script-linux="form.script_linux"
            v-model:script-darwin="form.script_darwin"
            v-model:script-windows="form.script_windows"
            :param-keys="paramKeys"
            :has-artifacts="form.pre_script_enabled"
          />

          <!-- 动态参数与加密环境变量 -->
          <NGrid :cols="2" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
            <NGi span="2 l:1">
              <NCard title="动态参数 (触发时或 API 传入)" size="small">
                <NDynamicInput
                  v-model:value="form.params"
                  :on-create="() => ({ key: '', label: '', default_value: '', required: false, description: '' })"
                >
                  <template #default="{ value }">
                    <NSpace style="width: 100%" :size="8" align="center" wrap>
                      <NInput v-model:value="value.key" placeholder="键 (如 VERSION)" style="width: 130px" />
                      <NInput v-model:value="value.label" placeholder="显示名" style="width: 110px" />
                      <NInput v-model:value="value.default_value" placeholder="默认值" style="width: 120px" />
                      <NCheckbox v-model:checked="value.required">必填</NCheckbox>
                    </NSpace>
                  </template>
                </NDynamicInput>
              </NCard>
            </NGi>

            <NGi span="2 l:1">
              <NCard title="环境变量 (机密项加密存储并自动脱敏)" size="small">
                <NDynamicInput
                  v-model:value="form.env_vars"
                  :on-create="() => ({ key: '', value: '', secret: false, has_value: false })"
                >
                  <template #default="{ value }">
                    <NSpace style="width: 100%" :size="8" align="center" wrap>
                      <NInput v-model:value="value.key" placeholder="变量名" style="width: 140px" />
                      <NInput
                        v-model:value="value.value"
                        :type="value.secret ? 'password' : 'text'"
                        show-password-on="click"
                        :placeholder="value.secret && value.has_value ? '已加密保存，留空不变' : '变量值'"
                        style="width: 180px"
                      />
                      <NCheckbox v-model:checked="value.secret">脱敏</NCheckbox>
                    </NSpace>
                  </template>
                </NDynamicInput>
              </NCard>
            </NGi>
          </NGrid>

          <!-- API Webhook 安全配置 -->
          <NCard title="API / Webhook 触发安全" size="small">
            <template #header-extra>
              <NSwitch v-model:value="form.webhook_enabled" />
            </template>
            <NGrid v-if="form.webhook_enabled" :cols="2" :x-gap="16">
              <NGi v-if="isEdit && existingJob">
                <NFormItem label="任务专属 Token">
                  <NSpace align="center" style="width: 100%">
                    <NInput :value="existingJob.webhook_token" readonly style="flex: 1" />
                    <NPopconfirm @positive-click="onResetToken">
                      <template #trigger>
                        <NButton secondary type="warning">
                          <template #icon><NIcon :size="14"><KeyRound /></NIcon></template>
                          重置
                        </NButton>
                      </template>
                      重置后外部 CI/CD 需更新 Token，确定继续？
                    </NPopconfirm>
                  </NSpace>
                </NFormItem>
              </NGi>
              <NGi>
                <NFormItem
                  :label="existingJob?.has_hmac_secret ? 'HMAC-SHA256 签名密钥 (已设置，留空不变)' : 'HMAC-SHA256 签名密钥 (可选)'"
                >
                  <NInput
                    v-model:value="form.webhook_hmac_secret"
                    type="password"
                    show-password-on="click"
                    placeholder="配置后调用方需附带 X-Signature-256 请求头"
                  />
                </NFormItem>
              </NGi>
              <NGi :span="2">
                <NFormItem label="来源 IP 白名单 (可选，逗号分隔，支持 CIDR 如 10.0.0.0/8)">
                  <NInput v-model:value="form.webhook_ip_whitelist" placeholder="留空表示不限制来源 IP" />
                </NFormItem>
              </NGi>
            </NGrid>
          </NCard>

          <!-- 定时触发与通知 -->
          <NGrid :cols="2" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
            <NGi span="2 l:1">
              <NCard title="Cron 定时触发" size="small">
                <template #header-extra>
                  <NSwitch v-model:value="form.cron_enabled" />
                </template>
                <NSpace v-if="form.cron_enabled" vertical :size="10">
                  <NSpace align="center" :size="8">
                    <NInput
                      v-model:value="form.cron_expr"
                      placeholder="分 时 日 月 周，如 0 2 * * *"
                      style="width: 240px"
                      @blur="validateCron"
                    />
                    <NButton size="small" secondary @click="validateCron">校验</NButton>
                  </NSpace>
                  <NSpace :size="6" wrap>
                    <NTag
                      v-for="p in cronPresets"
                      :key="p.expr"
                      size="small"
                      class="cursor-pointer"
                      @click="() => { form.cron_expr = p.expr; validateCron() }"
                    >
                      {{ p.label }} ({{ p.expr }})
                    </NTag>
                  </NSpace>
                  <NText v-if="cronPreview?.valid" type="success" style="font-size: 12px">
                    下次运行时间：{{ formatTime(cronPreview.next_run) }}
                  </NText>
                  <NText v-else-if="cronPreview && !cronPreview.valid" type="error" style="font-size: 12px">
                    表达式错误：{{ cronPreview.error }}
                  </NText>
                </NSpace>
                <NText v-else depth="3">未开启定时触发。</NText>
              </NCard>
            </NGi>

            <NGi span="2 l:1">
              <NCard title="执行通知回调" size="small">
                <NFormItem label="通知渠道">
                  <NSelect
                    v-model:value="form.notify_channel_ids"
                    multiple
                    placeholder="请在「系统设置 → 通知渠道」先配置"
                    :options="channelOptions"
                  />
                </NFormItem>
                <NFormItem label="触发通知的状态">
                  <NCheckboxGroup v-model:value="form.notify_on">
                    <NSpace>
                      <NCheckbox value="success">成功</NCheckbox>
                      <NCheckbox value="failed">失败</NCheckbox>
                      <NCheckbox value="partial_failed">部分失败</NCheckbox>
                      <NCheckbox value="timeout">超时</NCheckbox>
                      <NCheckbox value="cancelled">已取消</NCheckbox>
                    </NSpace>
                  </NCheckboxGroup>
                </NFormItem>
              </NCard>
            </NGi>
          </NGrid>
        </NSpace>
      </NForm>
    </NSpace>
  </NSpin>
</template>
