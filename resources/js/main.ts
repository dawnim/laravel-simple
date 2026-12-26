import { createApp, nextTick } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import '@dawnim/laravel-admin/media.css'
import '@dawnim/laravel-admin/editor.css'
import './style.css'
import App from './App.vue'
import Feed from './Feed.vue'
import { notice, loadProfile } from './forum'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: Feed },
    { path: '/u/:user', component: Feed },
    { path: '/t/:id', component: () => import('./Discussion.vue') },
    { path: '/compose', name: '发布主题', component: () => import('./Write.vue') },
    { path: '/settings', name: '个人设置', component: () => import('./Settings.vue') },
    { path: '/messages/:chat?', name: '消息', component: () => import('./Inbox.vue') }
  ],
  async scrollBehavior(to, from, saved) {
    await nextTick()
    if (saved) return saved
    if (to.hash || (to.path === from.path && to.path.startsWith('/t/'))) return
    return { top: 0 }
  }
})
router.afterEach((to, from) => {
  if (!from.matched.length || to.fullPath.split('#')[0] === from.fullPath.split('#')[0]) return
  document.head
    .querySelectorAll(
      'meta[property^="og:"], meta[name="description"], meta[name="robots"], link[rel="prev"], link[rel="next"], link[rel="canonical"]'
    )
    .forEach((tag) => tag.remove())
  const privatePage = to.name || (to.params.user && ['replies', 'saved'].includes(String(to.query.tab)))
  if (privatePage || to.query.keyword) {
    const robots = privatePage ? 'noindex, nofollow' : 'noindex, follow'
    document.head.append(Object.assign(document.createElement('meta'), { name: 'robots', content: robots }))
  }
  if (privatePage) {
    document.title = String(to.name || '个人主页') + ' · 青屿社区'
    return
  }
  const url = new URL(to.path, location.origin)
  for (const key of ['board_id', 'page']) {
    if (to.query[key]) url.searchParams.set(key, String(to.query[key]))
  }
  document.head.append(Object.assign(document.createElement('link'), { rel: 'canonical', href: url.href }))
})
const app = createApp(App)
app.config.errorHandler = (err) => notice((err as Error).message)
app.use(router)
Promise.all([router.isReady(), loadProfile().catch((e) => notice(e.message))]).then(() => app.mount('#forum'))
