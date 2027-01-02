import { START_LOCATION } from 'vue-router'
import { router, start } from './router'
import { token } from './session'
import { startActivity } from './activity'
import './styles/download.css'

// 只在网站注册，安装包无需携带下载页和预览图。
const pwa = matchMedia('(display-mode: standalone)').matches
if (pwa) {
  router.addRoute({ path: '/download', redirect: '/' })
} else {
  router.addRoute({
    path: '/download',
    name: 'App',
    component: () => import('./pages/Download.vue')
  })
}

router.afterEach((to, from, failure) => {
  if (failure) return
  // 直接访问时保留服务端的元信息，独立 PWA 从下载页跳转首页时例外。
  if (from === START_LOCATION) {
    if (!to.redirectedFrom) return
  } else if (to.fullPath.split('#')[0] === from.fullPath.split('#')[0]) return
  document.head
    .querySelectorAll(
      'meta[property^="og:"], meta[name^="twitter:"], meta[property^="article:"], meta[name="description"], meta[name="robots"], link[rel="prev"], link[rel="next"], link[rel="canonical"]'
    )
    .forEach((tag) => tag.remove())
  const feed = to.path === '/' || !!to.params.user
  const privatePage =
    !to.matched.length ||
    (to.name && to.name !== 'App') ||
    (to.params.user && ['replies', 'saved'].includes(String(to.query.tab)))
  if (privatePage || (feed && to.query.keyword)) {
    const robots = privatePage ? 'noindex, nofollow' : 'noindex, follow'
    document.head.append(
      Object.assign(document.createElement('meta'), { name: 'robots', content: robots })
    )
  }
  if (privatePage) return
  const url = new URL(to.path, location.origin)
  if (feed && to.query.board_id) url.searchParams.set('board_id', String(to.query.board_id))
  if ((feed || to.path.startsWith('/t/')) && Number(to.query.page) > 1)
    url.searchParams.set('page', String(to.query.page))
  document.head.append(
    Object.assign(document.createElement('link'), { rel: 'canonical', href: url.href })
  )
})

start().then(() =>
  startActivity(async () => {
    const platform = pwa ? 'pwa' : 'web'
    const key = 'bbs.device.' + platform
    let device_key = localStorage.getItem(key)
    if (!device_key) {
      device_key = crypto.randomUUID()
      localStorage.setItem(key, device_key)
    }
    return { platform, device_key, channel: 'official' }
  })
)

// 退出或切换账号后，其他标签页和从浏览器历史恢复的页面也要清空旧会话。
function syncSession() {
  if ((localStorage.getItem('bbs.token') || '') !== token.value) location.reload()
}
window.addEventListener('storage', ({ key }) => {
  if (key === 'bbs.token' || key === null) syncSession()
})
window.addEventListener('pageshow', (event) => {
  if (event.persisted) syncSession()
})

if (import.meta.env.PROD && 'serviceWorker' in navigator) {
  navigator.serviceWorker
    .register(`/sw.js?v=${import.meta.env.VITE_SW_VERSION}`)
    .catch(console.warn)
  navigator.serviceWorker.addEventListener('message', ({ data }) => {
    if (data?.type === 'bbs.open') router.push(data.path)
  })
}
