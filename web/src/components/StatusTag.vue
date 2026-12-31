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

const props = defineProps<{
  status: string
  size?: 'small' | 'medium' | 'large'
}>()

const meta = computed(() => {
  switch (props.status) {
    case 'online':
      return { label: '在线', type: 'success' as const, icon: Wifi, spin: false }
    case 'offline':
      return { label: '离线', type: 'default' as const, icon: WifiOff, spin: false }
    case 'pending':
      return { label: '等待中', type: 'default' as const, icon: Clock, spin: false }
    case 'running':
      return { label: '执行中', type: 'info' as const, icon: Loader2, spin: true }
    case 'success':
      return { label: '成功', type: 'success' as const, icon: CheckCircle2, spin: false }
    case 'partial_failed':
      return { label: '部分失败', type: 'warning' as const, icon: AlertTriangle, spin: false }
    case 'failed':
      return { label: '失败', type: 'error' as const, icon: XCircle, spin: false }
    case 'cancelled':
      return { label: '已取消', type: 'warning' as const, icon: Ban, spin: false }
    case 'timeout':
      return { label: '超时', type: 'error' as const, icon: Clock, spin: false }
    case 'interrupted':
      return { label: '已中断', type: 'warning' as const, icon: AlertTriangle, spin: false }
    case 'skipped':
      return { label: '已跳过', type: 'default' as const, icon: MinusCircle, spin: false }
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
