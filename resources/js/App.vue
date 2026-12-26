<script setup lang="ts">
  import { onMounted, ref, watch, computed } from 'vue'
  import { useRouter, useRoute } from 'vue-router'
  import {
    X,
    Search,
    PenLine,
    UserRound,
    Settings,
    LogOut,
    ChevronLeft,
    ChevronRight,
    ZoomIn,
    ZoomOut,
    MessagesSquare,
    Compass,
    Moon,
    Sun,
    Monitor
  } from 'lucide-vue-next'
  import {
    api,
    current,
    loadProfile,
    login,
    mobile,
    notice,
    photos,
    toast,
    token,
    unread,
    viewer
  } from './forum'
  import { listen } from './live'
  import Avatar from './Avatar.vue'

  const route = useRoute(),
    router = useRouter()
  const theme = ref(localStorage.getItem('bbs.theme') || 'auto')
  const system = matchMedia('(prefers-color-scheme:dark)')
  const dark = ref(system.matches)
  system.onchange = (e) => (dark.value = e.matches)
  watch(
    [theme, dark],
    ([mode, night]) => {
      document.documentElement.dataset.theme = mode === 'auto' ? (night ? 'dark' : 'light') : mode
      localStorage.setItem('bbs.theme', mode)
    },
    { immediate: true }
  )
  const inMessages = computed(() => route.path.startsWith('/messages'))
  const totalUnread = computed(() => unread.messages + unread.notifications)
  const query = ref('')
  const signup = ref(false)
  const busy = ref(false)
  const account = ref({ email: '', password: '', name: '', username: '' })
  const modal = ref<HTMLDialogElement>()
  const gallery = ref<HTMLDialogElement>()
  const menu = ref<HTMLDetailsElement>()
  const error = ref('')
  const zoom = ref(1)
  let x = 0
  listen()
  const restricted = computed(() =>
    inMessages.value || route.path.startsWith('/compose') || route.path.startsWith('/settings')
  )
  watch(
    () => route.fullPath,
    () => {
      query.value = String(route.query.keyword || '')
      if (menu.value) menu.value.open = false
      if (!viewer.value && restricted.value) login.value = true
    },
    { immediate: true }
  )
  watch(login, (open) => {
    error.value = ''
    if (open) modal.value?.showModal()
    else {
      modal.value?.close()
      if (!viewer.value && restricted.value) router.replace('/')
    }
  })
  watch(photos, (items) => {
    zoom.value = 1
    if (items.length) gallery.value?.showModal()
    else gallery.value?.close()
  })
  onMounted(() => {
    if (login.value) modal.value?.showModal()
  })
  async function submit() {
    busy.value = true
    error.value = ''
    try {
      const { email, password } = account.value
      const data = await api<{ token: string }>(
        signup.value ? '/api/register' : '/api/login',
        'POST',
        signup.value ? account.value : { email, password }
      )
      token.value = data.token
      localStorage.setItem('bbs.token', data.token)
      await loadProfile()
      account.value.password = ''
      login.value = false
      notice(signup.value ? '欢迎加入青屿' : '欢迎回来')
    } catch (e) {
      error.value = (e as Error).message
    } finally {
      busy.value = false
    }
  }
  async function logout() {
    await api('/api/logout', 'POST')
    localStorage.removeItem('bbs.token')
    location.assign('/')
  }
  function move(step: number) {
    zoom.value = 1
    current.value = (current.value + step + photos.value.length) % photos.value.length
  }
</script>
<template>
  <header class="top">
    <div class="shell row">
      <RouterLink class="brand row" to="/" aria-label="青屿社区">
        <img src="./island.svg" alt="" width="34" height="34" />
        青屿
      </RouterLink>
      <nav class="row">
        <RouterLink to="/" class="row" :class="{ chosen: !inMessages }">
          <Compass />
          广场
        </RouterLink>
        <RouterLink
          :to="!mobile && unread.notifications ? '/messages' : '/messages/chat'"
          class="row"
          :class="{ chosen: inMessages }"
        >
          <MessagesSquare />
          消息
          <sup v-if="viewer && totalUnread">{{ totalUnread }}</sup>
        </RouterLink>
      </nav>
      <form
        class="search row"
        @submit.prevent="router.push({ path: '/', query: query.trim() ? { keyword: query.trim() } : {} })"
      >
        <Search />
        <input type="search" aria-label="搜索主题" placeholder="搜索主题" v-model="query" />
      </form>
      <RouterLink to="/compose" class="primary publish">
        <PenLine />
        发布
      </RouterLink>
      <button
        class="round theme"
        :title="theme === 'auto' ? '跟随系统' : theme === 'light' ? '亮色' : '暗色'"
        aria-label="切换主题"
        @click="theme = theme === 'auto' ? 'light' : theme === 'light' ? 'dark' : 'auto'"
      >
        <Monitor v-if="theme === 'auto'" />
        <Sun v-else-if="theme === 'light'" />
        <Moon v-else />
      </button>
      <template v-if="viewer">
        <details
          ref="menu"
          class="account"
          @focusout="
            (e) => {
              if (!(e.currentTarget as HTMLElement).contains(e.relatedTarget as Node)) menu!.open = false
            }
          "
        >
          <summary aria-label="账号"><Avatar :user="viewer" /></summary>
          <div class="panel pop">
            <strong>{{ viewer.name }}</strong>
            <small>@{{ viewer.username }}</small>
            <RouterLink :to="'/u/' + viewer.id">
              <UserRound />
              我的主页
            </RouterLink>
            <RouterLink to="/settings">
              <Settings />
              个人设置
            </RouterLink>
            <button @click="logout">
              <LogOut />
              退出登录
            </button>
          </div>
        </details>
      </template>
      <button class="login-link" v-else @click="login = true">登录</button>
    </div>
  </header>
  <main class="shell" :key="viewer?.id">
    <RouterView v-slot="{ Component }">
      <KeepAlive include="Feed" :max="4">
        <component :is="Component" :key="inMessages ? 'messages' : route.path" />
      </KeepAlive>
    </RouterView>
  </main>
  <dialog class="auth panel" ref="modal" @close="login = false" @click.self="login = false">
    <form class="stack" @submit.prevent="submit">
      <header class="row">
        <h2>{{ signup ? '加入青屿' : '登录青屿' }}</h2>
        <button class="round" aria-label="关闭" type="button" @click="login = false"><X /></button>
      </header>
      <template v-if="signup">
        <label>
          昵称
          <input v-model.trim="account.name" required maxlength="40" placeholder="希望大家怎么称呼你？" />
        </label>
        <label>
          用户名
          <input
            v-model.trim="account.username"
            required
            pattern="[a-z][a-z0-9_]{2,29}"
            title="3～30 位小写字母、数字或下划线，首位为字母"
            placeholder="用于 @ 提及，注册后不可更改"
          />
        </label>
      </template>
      <label>
        邮箱
        <input v-model.trim="account.email" required type="email" autocomplete="email" />
      </label>
      <label>
        密码
        <input
          v-model="account.password"
          required
          minlength="6"
          type="password"
          :autocomplete="signup ? 'new-password' : 'current-password'"
        />
      </label>
      <p v-if="error" class="danger" role="alert">{{ error }}</p>
      <button class="primary" :disabled="busy">{{ signup ? '注册' : '登录' }}</button>
      <button
        type="button"
        @click="
          () => {
            signup = !signup
            error = ''
          }
        "
      >
        {{ signup ? '已有账号？去登录' : '还没账号？立即注册' }}
      </button>
    </form>
  </dialog>
  <dialog
    ref="gallery"
    class="lightbox"
    @close="photos = []"
    @keydown.left.prevent="move(-1)"
    @keydown.right.prevent="move(1)"
  >
    <div
      v-if="photos.length"
      @click.self="gallery?.close()"
      @touchstart="x = $event.touches[0].clientX"
      @touchend="
        Math.abs($event.changedTouches[0].clientX - x) > 60 &&
        zoom === 1 &&
        move($event.changedTouches[0].clientX < x ? 1 : -1)
      "
    >
      <img
        :src="photos[current]"
        alt="大图"
        :style="{ width: zoom > 1 ? zoom * 90 + 'vw' : '', maxHeight: zoom > 1 ? 'none' : '' }"
        @click="zoom = zoom > 1 ? 1 : 2"
      />
      <button class="round dismiss" aria-label="关闭大图" @click="gallery?.close()"><X /></button>
      <template v-if="photos.length > 1">
        <button class="round prev" aria-label="上一张" @click="move(-1)"><ChevronLeft /></button>
        <button class="round next" aria-label="下一张" @click="move(1)"><ChevronRight /></button>
      </template>
      <footer class="row">
        <button aria-label="缩小" @click="zoom = Math.max(1, zoom - 0.5)"><ZoomOut /></button>
        {{ current + 1 }} / {{ photos.length }}
        <button aria-label="放大" @click="zoom = Math.min(4, zoom + 0.5)"><ZoomIn /></button>
      </footer>
    </div>
  </dialog>
  <div v-if="toast" role="status" class="toast">{{ toast }}</div>
</template>
