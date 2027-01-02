import { createApp, nextTick } from 'vue'
import { createRouter, createWebHistory, type RouteLocationNormalized } from 'vue-router'
import { usePage } from './composables/pages'
import { loadMarkdown } from './composables/markdown'
import '@dawnim/laravel-admin/editor.css'
import App from './App.vue'
import Feed from './pages/Feed.vue'
import { notice, loadProfile } from './forum'
import { token } from './session'
import { reportError } from './activity'

function position(route: RouteLocationNormalized) {
  if (route.path === '/' || route.params.user || route.path === '/settings')
    return usePage('scroll:' + route.fullPath, () => ({ top: 0 }))
}

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: Feed },
    { path: '/u/:user', component: Feed },
    { path: '/announcements/:id', component: () => import('./pages/Announcement.vue') },
    { path: '/t/:id', component: () => import('./pages/Discussion.vue') },
    { path: '/compose', name: '发布主题', component: () => import('./pages/Write.vue') },
    { path: '/settings', name: '个人设置', component: () => import('./pages/Settings.vue') },
    { path: '/settings/bills', name: '账户明细', component: () => import('./pages/Bills.vue') },
    {
      path: '/messages/:chat?',
      name: '消息',
      component: () => import('./pages/messages/Inbox.vue')
    }
  ],
  async scrollBehavior(to, from, saved) {
    await nextTick()
    if (saved) return saved
    if (to.hash || (to.path === from.path && to.path.startsWith('/t/'))) return
    return position(to) || { top: 0 }
  }
})

router.afterEach((_, from, failure) => {
  if (failure) return
  const previous = position(from)
  if (previous) previous.top = window.scrollY
})

export async function start(session = localStorage.getItem('bbs.token') || '') {
  // 在触发时判断，兼顾桌面切换到手机模式。预览组件仍会收到触摸事件。
  const touch = matchMedia('(pointer: coarse)')
  document.addEventListener(
    'gesturestart',
    (e) => {
      if (touch.matches) e.preventDefault()
    },
    { passive: false }
  )
  document.addEventListener(
    'touchmove',
    (e) => {
      if (e.touches.length > 1 && e.cancelable) e.preventDefault()
    },
    { passive: false }
  )
  token.value = session
  const app = createApp(App)
  app.config.errorHandler = (err) => {
    reportError('js_error')
    notice((err as Error).message)
  }
  app.use(router)
  await Promise.all([
    router.isReady(),
    document.querySelector('#forum .markdown-body') && loadMarkdown(),
    loadProfile()
  ])
  app.mount('#forum')
}
