<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  NAlert,
  NButton,
  NCard,
  NForm,
  NFormItem,
  NIcon,
  NInput,
  NSpace,
  NSpin,
  NText,
  useMessage,
} from 'naive-ui'
import { Lock, Rocket, User } from 'lucide-vue-next'
import { api, setToken } from '../api'

const router = useRouter()
const message = useMessage()
const checking = ref(true)
const initialized = ref(true)
const submitting = ref(false)

const form = reactive({
  username: 'admin',
  password: '',
  confirmPassword: '',
})

onMounted(async () => {
  try {
    const res = await api.get<{ initialized: boolean }>('/api/v1/auth/status')
    initialized.value = res.initialized
  } catch (e: any) {
    message.error(e.message || '无法连接中控服务')
  } finally {
    checking.value = false
  }
})

async function onSubmit() {
  if (!form.username.trim()) {
    message.warning('请输入用户名')
    return
  }
  if (form.password.length < 6) {
    message.warning('密码至少 6 位')
    return
  }
  if (!initialized.value && form.password !== form.confirmPassword) {
    message.warning('两次输入的密码不一致')
    return
  }
  submitting.value = true
  try {
    const url = initialized.value ? '/api/v1/auth/login' : '/api/v1/auth/setup'
    const res = await api.post<{ token: string }>(url, {
      username: form.username.trim(),
      password: form.password,
    })
    setToken(res.token)
    message.success(initialized.value ? '登录成功' : '管理员账号初始化成功')
    router.push('/')
  } catch (e: any) {
    message.error(e.message || '操作失败')
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div
    class="min-h-screen flex items-center justify-center p-4"
    style="background: radial-gradient(circle at top left, #1e293b 0%, #0f172a 60%, #020617 100%)"
  >
    <NCard style="width: 410px; max-width: 94vw" :bordered="false" size="large">
      <NSpin :show="checking">
        <NSpace vertical :size="18" style="width: 100%">
          <div class="flex flex-col items-center gap-2 pt-1">
            <div class="w-12 h-12 rounded-xl bg-blue-600 flex items-center justify-center shadow-lg">
              <NIcon :size="24" color="#fff"><Rocket /></NIcon>
            </div>
            <NText strong style="font-size: 20px">Easy-DevOps</NText>
            <NText depth="3" style="font-size: 13px">
              {{ initialized ? '极轻跨平台运维部署中控' : '首次启动 · 初始化管理员账号' }}
            </NText>
          </div>

          <NAlert v-if="!initialized" type="info" :show-icon="true">
            检测到系统尚无管理员，请先创建管理员账号以保护外网控制台。
          </NAlert>

          <NForm label-placement="top" :model="form" @submit.prevent="onSubmit">
            <NFormItem label="用户名">
              <NInput
                v-model:value="form.username"
                size="large"
                placeholder="请输入用户名"
                @keyup.enter="onSubmit"
              >
                <template #prefix><NIcon :size="16"><User /></NIcon></template>
              </NInput>
            </NFormItem>
            <NFormItem label="密码">
              <NInput
                v-model:value="form.password"
                size="large"
                type="password"
                show-password-on="click"
                placeholder="请输入密码（至少 6 位）"
                @keyup.enter="onSubmit"
              >
                <template #prefix><NIcon :size="16"><Lock /></NIcon></template>
              </NInput>
            </NFormItem>
            <NFormItem v-if="!initialized" label="确认密码">
              <NInput
                v-model:value="form.confirmPassword"
                size="large"
                type="password"
                show-password-on="click"
                placeholder="请再次输入密码"
                @keyup.enter="onSubmit"
              >
                <template #prefix><NIcon :size="16"><Lock /></NIcon></template>
              </NInput>
            </NFormItem>
            <NButton
              type="primary"
              size="large"
              block
              :loading="submitting"
              @click="onSubmit"
            >
              {{ initialized ? '登 录' : '创建管理员并进入' }}
            </NButton>
          </NForm>
        </NSpace>
      </NSpin>
    </NCard>
  </div>
</template>
