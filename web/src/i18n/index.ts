import { computed, ref } from 'vue'
import {
  dateEnUS,
  dateJaJP,
  dateZhCN,
  dateZhTW,
  enUS as naiveEnUS,
  jaJP as naiveJaJP,
  zhCN as naiveZhCN,
  zhTW as naiveZhTW,
  type NDateLocale,
  type NLocale,
} from 'naive-ui'
import { zhCN } from './locales/zh-CN'
import { enUS } from './locales/en-US'
import { zhTW } from './locales/zh-TW'
import { jaJP } from './locales/ja-JP'

export type LocaleCode = 'zh-CN' | 'en-US' | 'zh-TW' | 'ja-JP'
export type MessageKey = keyof typeof zhCN

export interface LocaleConfig {
  code: LocaleCode
  label: string
  naiveLocale: NLocale
  naiveDateLocale: NDateLocale
}

export const SUPPORTED_LOCALES: LocaleConfig[] = [
  { code: 'zh-CN', label: '简体中文', naiveLocale: naiveZhCN, naiveDateLocale: dateZhCN },
  { code: 'en-US', label: 'English', naiveLocale: naiveEnUS, naiveDateLocale: dateEnUS },
  { code: 'zh-TW', label: '繁體中文', naiveLocale: naiveZhTW, naiveDateLocale: dateZhTW },
  { code: 'ja-JP', label: '日本語', naiveLocale: naiveJaJP, naiveDateLocale: dateJaJP },
]

const STORAGE_KEY = 'easy_devops_locale'

const messages: Record<LocaleCode, Record<MessageKey, string>> = {
  'zh-CN': zhCN,
  'en-US': enUS,
  'zh-TW': zhTW,
  'ja-JP': jaJP,
}

function isSupported(code: string | null | undefined): code is LocaleCode {
  return code === 'zh-CN' || code === 'en-US' || code === 'zh-TW' || code === 'ja-JP'
}

function detectInitialLocale(): LocaleCode {
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (isSupported(saved)) return saved
  } catch {
    // ignore storage errors
  }
  const nav = (typeof navigator !== 'undefined' ? navigator.language : '') || ''
  const lower = nav.toLowerCase()
  if (lower.startsWith('zh-tw') || lower.startsWith('zh-hk') || lower.startsWith('zh-mo') || lower.startsWith('zh-hant')) {
    return 'zh-TW'
  }
  if (lower.startsWith('zh')) return 'zh-CN'
  if (lower.startsWith('ja')) return 'ja-JP'
  if (lower.startsWith('en')) return 'en-US'
  return 'zh-CN'
}

export const locale = ref<LocaleCode>(detectInitialLocale())

if (typeof document !== 'undefined') {
  document.documentElement.lang = locale.value
}

export const currentLocaleConfig = computed<LocaleConfig>(
  () => SUPPORTED_LOCALES.find((l) => l.code === locale.value) || SUPPORTED_LOCALES[0],
)

export function setLocale(code: LocaleCode) {
  if (!isSupported(code)) return
  locale.value = code
  try {
    localStorage.setItem(STORAGE_KEY, code)
  } catch {
    // ignore storage errors
  }
  if (typeof document !== 'undefined') {
    document.documentElement.lang = code
  }
}

export function t(key: MessageKey, params?: Record<string, string | number>): string {
  const dict = messages[locale.value] || messages['zh-CN']
  let text = dict[key] ?? messages['zh-CN'][key] ?? key
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      text = text.replace(new RegExp(`\\{${k}\\}`, 'g'), String(v))
    }
  }
  return text
}

export function useI18n() {
  return {
    locale,
    currentLocaleConfig,
    supportedLocales: SUPPORTED_LOCALES,
    setLocale,
    t,
  }
}
