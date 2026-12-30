const meta = document.querySelector<HTMLMetaElement>('meta[name="reverb"]')
const url = new URL(meta?.dataset.url || import.meta.env.VITE_REVERB_URL || location.origin)
const key = meta?.content ?? import.meta.env.VITE_REVERB_APP_KEY

export const reverb = key && {
  key,
  host:
    meta && ['localhost', '127.0.0.1'].includes(url.hostname) ? location.hostname : url.hostname,
  port: Number(url.port) || (url.protocol === 'https:' ? 443 : 80),
  scheme: url.protocol === 'https:' ? ('https' as const) : ('http' as const)
}
