<script setup lang="ts">
import { computed, h, ref, type Component } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  NAvatar,
  NButton,
  NDropdown,
  NIcon,
  NLayout,
  NLayoutContent,
  NLayoutHeader,
  NLayoutSider,
  NMenu,
  NSpace,
  NTag,
  NText,
  type DropdownOption,
  type MenuOption,
} from 'naive-ui'
import {
  History,
  LayoutDashboard,
  LogOut,
  Package,
  Rocket,
  Server,
  Settings,
  User,
} from 'lucide-vue-next'
import { clearToken } from '../api'
import { useI18n, type MessageKey } from '../i18n'
import LanguageSwitcher from './LanguageSwitcher.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const collapsed = ref(false)

function renderIcon(icon: Component) {
  return () => h(NIcon, null, { default: () => h(icon) })
}

const menuOptions = computed<MenuOption[]>(() => [
  { label: t('nav.dashboard'), key: '/', icon: renderIcon(LayoutDashboard) },
  { label: t('nav.nodes'), key: '/nodes', icon: renderIcon(Server) },
  { label: t('nav.jobs'), key: '/jobs', icon: renderIcon(Rocket) },
  { label: t('nav.executions'), key: '/executions', icon: renderIcon(History) },
  { label: t('nav.artifacts'), key: '/artifacts', icon: renderIcon(Package) },
  { label: t('nav.settings'), key: '/settings', icon: renderIcon(Settings) },
])

const activeKey = computed(() => {
  const p = route.path
  if (p === '/') return '/'
  if (p.startsWith('/nodes')) return '/nodes'
  if (p.startsWith('/jobs')) return '/jobs'
  if (p.startsWith('/executions')) return '/executions'
  if (p.startsWith('/artifacts')) return '/artifacts'
  if (p.startsWith('/settings')) return '/settings'
  return p
})

const pageTitle = computed(() => {
  const key = route.meta.titleKey as MessageKey | undefined
  return key ? t(key) : 'Easy-DevOps'
})

const userMenuOptions = computed<DropdownOption[]>(() => [
  { label: t('nav.settings'), key: 'settings', icon: renderIcon(Settings) },
  { type: 'divider', key: 'd1' },
  { label: t('layout.logout'), key: 'logout', icon: renderIcon(LogOut) },
])

function onMenuSelect(key: string) {
  router.push(key)
}

function onUserSelect(key: string) {
  if (key === 'logout') {
    clearToken()
    router.push('/login')
  } else if (key === 'settings') {
    router.push('/settings')
  }
}
</script>

<template>
  <NLayout has-sider style="height: 100vh">
    <NLayoutSider
      bordered
      inverted
      collapse-mode="width"
      :collapsed-width="64"
      :width="224"
      :collapsed="collapsed"
      show-trigger
      @collapse="collapsed = true"
      @expand="collapsed = false"
    >
      <div
        class="flex items-center gap-2.5 px-4 h-14 border-b border-slate-800 cursor-pointer select-none"
        @click="router.push('/')"
      >
        <div class="w-8 h-8 rounded-lg bg-blue-600 flex items-center justify-center shrink-0">
          <NIcon :size="18" color="#fff">
            <Rocket />
          </NIcon>
        </div>
        <div v-if="!collapsed" class="overflow-hidden whitespace-nowrap">
          <div class="text-white font-semibold text-sm leading-tight">Easy-DevOps</div>
          <div class="text-slate-400 text-[11px] leading-tight">{{ t('layout.brandSubtitle') }}</div>
        </div>
      </div>
      <NMenu
        inverted
        :collapsed="collapsed"
        :collapsed-width="64"
        :collapsed-icon-size="20"
        :options="menuOptions"
        :value="activeKey"
        @update:value="onMenuSelect"
      />
    </NLayoutSider>

    <NLayout style="height: 100vh">
      <NLayoutHeader
        bordered
        class="flex items-center justify-between px-6"
        style="height: 56px; flex-shrink: 0"
      >
        <NSpace align="center" :size="10">
          <NText strong style="font-size: 16px">{{ pageTitle }}</NText>
          <NTag size="small" type="info" :bordered="false">{{ t('layout.headerTag') }}</NTag>
        </NSpace>
        <NSpace align="center" :size="8">
          <LanguageSwitcher />
          <NDropdown :options="userMenuOptions" @select="onUserSelect">
            <NButton quaternary>
              <NSpace align="center" :size="8">
                <NAvatar round :size="26" color="#2563eb">
                  <NIcon :size="14"><User /></NIcon>
                </NAvatar>
                <span>{{ t('layout.admin') }}</span>
              </NSpace>
            </NButton>
          </NDropdown>
        </NSpace>
      </NLayoutHeader>

      <NLayoutContent
        content-style="padding: 20px 24px 32px; max-width: 1440px; margin: 0 auto;"
        :native-scrollbar="false"
      >
        <router-view />
      </NLayoutContent>
    </NLayout>
  </NLayout>
</template>
