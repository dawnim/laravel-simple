import { computed, ref, watch } from 'vue'

const dictionaries: Record<string, Record<string, string>> = { 'zh-CN': {} }
const files = import.meta.glob<Record<string, string>>('../../lang/*.json', {
  eager: true,
  import: 'default'
})
for (const [path, messages] of Object.entries(files)) {
  const code = path.split('/').pop()!.slice(0, -5).replaceAll('_', '-')
  dictionaries[code] = messages
}

const names: Record<string, string> = { 'zh-CN': '简体中文', 'en-US': 'English' }
export const languages = Object.keys(dictionaries).map((code) => ({
  code,
  name: names[code] ?? new Intl.DisplayNames(code, { type: 'language' }).of(code)
}))
const web = !!document.documentElement.lang
const current = document.documentElement.lang || localStorage.getItem('bbs.locale') || 'zh-CN'
export const locale = ref(Object.hasOwn(dictionaries, current) ? current : 'zh-CN')
export const editorLocale = computed<'zh' | 'en'>(() =>
  locale.value.startsWith('zh') ? 'zh' : 'en'
)
watch(
  locale,
  (code) => {
    document.documentElement.lang = code
    if (web) document.cookie = `bbs_locale=${code}; Path=/; Max-Age=31536000; SameSite=Lax`
    else localStorage.setItem('bbs.locale', code)
  },
  { immediate: true }
)

export function t(key: string, values?: Record<string, string | number>) {
  const messages = dictionaries[locale.value]
  const text = Object.hasOwn(messages, key) ? messages[key] : key
  return values
    ? text.replace(/\{(\w+)\}|:(\w+)/g, (_, key, name) => String(values[key || name]))
    : text
}
