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
import LanguageSwitcher from '../components/LanguageSwitcher.vue'
import { useI18n } from '../i18n'

const router = useRouter()
const message = useMessage()
const { t } = useI18n()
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
    message.error(e.message || t('login.connectFailed'))
  } finally {
    checking.value = false
  }
})

async function onSubmit() {
  if (!form.username.trim()) {
    message.warning(t('login.usernameRequired'))
    return
  }
  if (form.password.length < 6) {
    message.warning(t('login.passwordTooShort'))
    return
  }
  if (!initialized.value && form.password !== form.confirmPassword) {
    message.warning(t('login.passwordMismatch'))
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
    message.success(initialized.value ? t('login.loginSuccess') : t('login.setupSuccess'))
    router.push('/')
  } catch (e: any) {
    message.error(e.message || t('common.operationFailed'))
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div
    class="min-h-screen flex items-center justify-center p-4 relative"
    style="background: radial-gradient(circle at top left, #1e293b 0%, #0f172a 60%, #020617 100%)"
  >
    <div class="absolute top-4 right-5">
      <LanguageSwitcher dark />
    </div>
    <NCard style="width: 410px; max-width: 94vw" :bordered="false" size="large">
      <NSpin :show="checking">
        <NSpace vertical :size="18" style="width: 100%">
          <div class="flex flex-col items-center gap-2 pt-1">
            <div class="w-12 h-12 rounded-xl bg-blue-600 flex items-center justify-center shadow-lg">
              <NIcon :size="24" color="#fff"><Rocket /></NIcon>
            </div>
            <NText strong style="font-size: 20px">Easy-DevOps</NText>
            <NText depth="3" style="font-size: 13px">
              {{ initialized ? t('login.subtitleLogin') : t('login.subtitleSetup') }}
            </NText>
          </div>

          <NAlert v-if="!initialized" type="info" :show-icon="true">
            {{ t('login.setupAlert') }}
          </NAlert>

          <NForm label-placement="top" :model="form" @submit.prevent="onSubmit">
            <NFormItem :label="t('login.username')">
              <NInput
                v-model:value="form.username"
                size="large"
                :placeholder="t('login.usernamePlaceholder')"
                @keyup.enter="onSubmit"
              >
                <template #prefix><NIcon :size="16"><User /></NIcon></template>
              </NInput>
            </NFormItem>
            <NFormItem :label="t('login.password')">
              <NInput
                v-model:value="form.password"
                size="large"
                type="password"
                show-password-on="click"
                :placeholder="t('login.passwordPlaceholder')"
                @keyup.enter="onSubmit"
              >
                <template #prefix><NIcon :size="16"><Lock /></NIcon></template>
              </NInput>
            </NFormItem>
            <NFormItem v-if="!initialized" :label="t('login.confirmPassword')">
              <NInput
                v-model:value="form.confirmPassword"
                size="large"
                type="password"
                show-password-on="click"
                :placeholder="t('login.confirmPasswordPlaceholder')"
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
              {{ initialized ? t('login.submitLogin') : t('login.submitSetup') }}
            </NButton>
          </NForm>
        </NSpace>
      </NSpin>
    </NCard>
  </div>
</template>
