import { createApp, nextTick } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import { loadMarkdown } from './composables/markdown'
import '@dawnim/laravel-admin/editor.css'
import App from './App.vue'
import Feed from './pages/Feed.vue'
import { notice, loadProfile } from './forum'
import { token } from './session'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: Feed },
    { path: '/u/:user', component: Feed },
    { path: '/announcements/:id', component: () => import('./pages/Announcement.vue') },
    { path: '/t/:id', component: () => import('./pages/Discussion.vue') },
    { path: '/compose', name: '发布主题', component: () => import('./pages/Write.vue') },
    { path: '/settings', name: '个人设置', component: () => import('./pages/Settings.vue') },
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
    return { top: 0 }
  }
})

export async function start(session = localStorage.getItem('bbs.token') || '') {
  token.value = session
  const app = createApp(App)
  app.config.errorHandler = (err) => notice((err as Error).message)
  app.use(router)
  await Promise.all([
    router.isReady(),
    document.querySelector('#forum .markdown-body') && loadMarkdown(),
    loadProfile().catch((e) => notice(e.message))
  ])
  app.mount('#forum')
}
