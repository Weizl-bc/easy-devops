export function formatTime(iso?: string | null): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

export function formatRelative(iso?: string | null): string {
  if (!iso) return '从未上报'
  const diff = Math.floor((Date.now() - new Date(iso).getTime()) / 1000)
  if (diff < 5) return '刚刚'
  if (diff < 60) return `${diff} 秒前`
  if (diff < 3600) return `${Math.floor(diff / 60)} 分钟前`
  if (diff < 86400) return `${Math.floor(diff / 3600)} 小时前`
  return `${Math.floor(diff / 86400)} 天前`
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

export function triggerTypeLabel(t: string): string {
  switch (t) {
    case 'manual':
      return '手动触发'
    case 'api':
      return 'API 触发'
    case 'cron':
      return '定时任务'
    case 'retry':
      return '失败重试'
    default:
      return t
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
      return '本机中控'
    case 'agent':
      return 'Agent'
    case 'ssh':
      return 'SSH 免装'
    default:
      return mode
  }
}

export function notifyTypeLabel(t: string): string {
  switch (t) {
    case 'webhook':
      return '通用 Webhook'
    case 'dingtalk':
      return '钉钉机器人'
    case 'feishu':
      return '飞书机器人'
    case 'wecom':
      return '企业微信'
    default:
      return t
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
