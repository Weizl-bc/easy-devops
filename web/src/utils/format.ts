import { t } from '../i18n'

export function formatTime(iso?: string | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

export function formatRelative(iso?: string | null): string {
  if (!iso) return t('format.neverReported')
  const diff = Math.floor((Date.now() - new Date(iso).getTime()) / 1000)
  if (diff < 5) return t('format.justNow')
  if (diff < 60) return t('format.secondsAgo', { n: diff })
  if (diff < 3600) return t('format.minutesAgo', { n: Math.floor(diff / 60) })
  if (diff < 86400) return t('format.hoursAgo', { n: Math.floor(diff / 3600) })
  return t('format.daysAgo', { n: Math.floor(diff / 86400) })
}

export function formatDuration(ms?: number): string {
  if (!ms || ms < 0) return '-'
  if (ms < 1000) return `${ms} ms`
  const sec = ms / 1000
  if (sec < 60) return `${sec.toFixed(1)} s`
  const m = Math.floor(sec / 60)
  const s = Math.round(sec % 60)
  return `${m}m ${s}s`
}

export function formatBytes(bytes?: number): string {
  if (!bytes || bytes <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let i = 0
  let v = bytes
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024
    i++
  }
  return `${v.toFixed(i === 0 ? 0 : 2)} ${units[i]}`
}

export function triggerTypeLabel(type: string): string {
  switch (type) {
    case 'manual':
      return t('format.trigger.manual')
    case 'api':
      return t('format.trigger.api')
    case 'cron':
      return t('format.trigger.cron')
    case 'retry':
      return t('format.trigger.retry')
    default:
      return type
  }
}

export function osLabel(os?: string): string {
  switch ((os || '').toLowerCase()) {
    case 'linux':
      return 'Linux'
    case 'darwin':
    case 'macos':
      return 'macOS'
    case 'windows':
      return 'Windows'
    default:
      return os || '-'
  }
}

export function modeLabel(mode: string): string {
  switch (mode) {
    case 'local':
      return t('format.mode.local')
    case 'agent':
      return t('format.mode.agent')
    case 'ssh':
      return t('format.mode.ssh')
    default:
      return mode
  }
}

export function notifyTypeLabel(type: string): string {
  switch (type) {
    case 'webhook':
      return t('format.notify.webhook')
    case 'dingtalk':
      return t('format.notify.dingtalk')
    case 'feishu':
      return t('format.notify.feishu')
    case 'wecom':
      return t('format.notify.wecom')
    default:
      return type
  }
}

export async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    const ta = document.createElement('textarea')
    ta.value = text
    ta.style.position = 'fixed'
    ta.style.opacity = '0'
    document.body.appendChild(ta)
    ta.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(ta)
    return ok
  }
}
