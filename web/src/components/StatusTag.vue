<script setup lang="ts">
import { computed } from 'vue'
import { NIcon, NTag } from 'naive-ui'
import {
  AlertTriangle,
  Ban,
  CheckCircle2,
  Clock,
  Loader2,
  MinusCircle,
  Wifi,
  WifiOff,
  XCircle,
} from 'lucide-vue-next'

import { useI18n } from '../i18n'

const props = defineProps<{
  status: string
  size?: 'small' | 'medium' | 'large'
}>()

const { t } = useI18n()

const meta = computed(() => {
  switch (props.status) {
    case 'online':
      return { label: t('status.online'), type: 'success' as const, icon: Wifi, spin: false }
    case 'offline':
      return { label: t('status.offline'), type: 'default' as const, icon: WifiOff, spin: false }
    case 'pending':
      return { label: t('status.pending'), type: 'default' as const, icon: Clock, spin: false }
    case 'running':
      return { label: t('status.running'), type: 'info' as const, icon: Loader2, spin: true }
    case 'success':
      return { label: t('status.success'), type: 'success' as const, icon: CheckCircle2, spin: false }
    case 'partial_failed':
      return { label: t('status.partial_failed'), type: 'warning' as const, icon: AlertTriangle, spin: false }
    case 'failed':
      return { label: t('status.failed'), type: 'error' as const, icon: XCircle, spin: false }
    case 'cancelled':
      return { label: t('status.cancelled'), type: 'warning' as const, icon: Ban, spin: false }
    case 'timeout':
      return { label: t('status.timeout'), type: 'error' as const, icon: Clock, spin: false }
    case 'interrupted':
      return { label: t('status.interrupted'), type: 'warning' as const, icon: AlertTriangle, spin: false }
    case 'skipped':
      return { label: t('status.skipped'), type: 'default' as const, icon: MinusCircle, spin: false }
    default:
      return { label: props.status || '-', type: 'default' as const, icon: Clock, spin: false }
  }
})
</script>

<template>
  <NTag :type="meta.type" :size="size || 'small'" :bordered="false" round>
    <template #icon>
      <NIcon :class="{ 'animate-spin': meta.spin }">
        <component :is="meta.icon" />
      </NIcon>
    </template>
    {{ meta.label }}
  </NTag>
</template>
