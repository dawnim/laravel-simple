<script setup lang="ts">
  import { onMounted, onBeforeUnmount, ref, watch, computed } from 'vue'
  import { useRouter, useRoute } from 'vue-router'
  import {
    X,
    ScanLine,
    Languages,
    Check,
    Download,
    Smartphone,
    LayoutGrid,
    Plus,
    Search,
    PenLine,
    UserRound,
    Settings,
    LogOut,
    MessagesSquare,
    Compass,
    Moon,
    Sun,
    Monitor
  } from 'lucide-vue-next'
  import { bbs } from './api/request'
  import type { SiteFooter } from './types'
  import {
    confirmation,
    question,
    gallery,
    loadingProfile,
    loadProfile,
    mobile,
    notice,
    toast,
    unread
  } from './forum'
  import { login, setSession, token, viewer } from './session'
  import { languages, locale, preference, t } from './i18n'
  import { island } from './theme'
  import { listen } from './live'
  import { device } from './platform'
  import Avatar from './components/Avatar.vue'
  import ImagePreview from './components/ImagePreview.vue'
  import PageBar from './components/PageBar.vue'
  import PalettePicker from './components/PalettePicker.vue'

  const route = useRoute(),
    router = useRouter()
  const theme = ref(localStorage.getItem('bbs.theme') || 'auto')
  const system = matchMedia('(prefers-color-scheme:dark)')
  const dark = ref(system.matches)
  system.onchange = (e) => (dark.value = e.matches)
  watch(
    [theme, dark],
    ([mode, night]) => {
      const isDark = mode === 'auto' ? night : mode === 'dark'
      document.documentElement.dataset.theme = isDark ? 'dark' : 'light'
      device.app?.setSystemBars(isDark)
      localStorage.setItem('bbs.theme', mode)
    },
    { immediate: true }
  )
  const standalone = matchMedia('(display-mode: standalone)').matches
  const inMessages = computed(() => route.path.startsWith('/messages'))
  const footer = ref<SiteFooter>(
    JSON.parse(document.getElementById('site-footer')?.textContent || 'null')
  )
  if (device.app)
    bbs
      .footer()
      .then((info) => (footer.value = info))
      .catch(() => {})
  const showDownload = router.hasRoute('App')
  const inDownload = computed(() => route.name === 'App')
  const totalUnread = computed(() => unread.messages + unread.notifications)
  const tab = computed(() => {
    if (!mobile.value) return
    if (route.path === '/' && !route.query.board_id && !route.query.keyword)
      return route.query.tab === 'boards' ? 'boards' : 'home'
    if (route.path === '/messages/chat' && !route.query.to) return 'messages'
    if (viewer.value && route.params.user === viewer.value.unique_id) return 'me'
  })
  const pageKey = computed(() => {
    if (inMessages.value) return 'messages'
    return route.path.startsWith('/t/') ? route.path : route.fullPath
  })
  const lastTab = ref({ home: '/', me: '', messages: '/messages/chat' })
  watch(
    () => viewer.value?.unique_id,
    () => {
      lastTab.value = { home: '/', me: '', messages: '/messages/chat' }
    }
  )
  const scanResult = ref('')
  const scanned = ref<HTMLDialogElement>()
  const clipboard = navigator.clipboard
  async function scan() {
    scanResult.value = await device.app!.scan()
    if (scanResult.value) scanned.value?.showModal()
  }
  const query = ref('')
  const signup = ref(false)
  const busy = ref(false)
  const account = ref({ email: '', password: '', name: '', username: '' })
  const identifier = ref('')
  const modal = ref<HTMLDialogElement>()
  function closeMenus(event?: Event) {
    for (const menu of document.querySelectorAll<HTMLDetailsElement>(
      '.top details[open], .page-menu[open]'
    )) {
      if (event && menu.contains(event.target as Node)) continue
      menu.open = false
    }
  }
  const error = ref('')
  listen()
  const restricted = computed(
    () =>
      (inMessages.value && route.params.chat !== 'announcements') ||
      route.path.startsWith('/compose') ||
      route.path.startsWith('/settings')
  )
  watch(
    () => route.fullPath,
    (path) => {
      if (route.path === '/' && !route.query.keyword && !route.query.board_id && !route.query.tab)
        lastTab.value.home = path
      if (viewer.value && route.params.user === viewer.value.unique_id) lastTab.value.me = path
      if (inMessages.value && !mobile.value && !route.query.to) lastTab.value.messages = route.path
      query.value = String(route.query.keyword || '')
      gallery.value = undefined
      confirmation.value?.close()
      closeMenus()
      if (!token.value && restricted.value) login.value = true
    },
    { immediate: true }
  )
  watch(
    [() => route.name, locale],
    ([name]) => {
      if (name) document.title = t(String(name)) + ' · ' + t('青屿社区')
    },
    { immediate: true }
  )
  watch(login, (open) => {
    error.value = ''
    if (open && token.value) {
      login.value = false
      return loadProfile()
    }
    if (open) modal.value?.showModal()
    else {
      modal.value?.close()
      if (!token.value && restricted.value) router.replace('/')
    }
  })
  function resume() {
    if (!document.hidden) loadProfile()
  }
  onMounted(() => {
    window.addEventListener('online', resume)
    document.addEventListener('visibilitychange', resume)
    document.addEventListener('pointerdown', closeMenus)
    document.addEventListener('focusin', closeMenus)
    if (login.value) modal.value?.showModal()
  })
  onBeforeUnmount(() => {
    window.removeEventListener('online', resume)
    document.removeEventListener('visibilitychange', resume)
    document.removeEventListener('pointerdown', closeMenus)
    document.removeEventListener('focusin', closeMenus)
  })
  async function submit() {
    busy.value = true
    error.value = ''
    try {
      const credentials = signup.value
        ? account.value
        : { email: identifier.value, password: account.value.password }
      const platform = device.app?.platform ?? (standalone ? 'pwa' : undefined)
      const data = await bbs.login({ ...credentials, platform }, signup.value)
      await setSession(data.token)
      account.value.password = ''
      login.value = false
      await loadProfile()
      if (viewer.value) notice(t(signup.value ? '欢迎加入青屿' : '欢迎回来'))
    } catch (e) {
      error.value = (e as Error).message
    } finally {
      busy.value = false
    }
  }
  async function logout() {
    await bbs.logout()
    await setSession('')
    location.assign('/')
  }
</script>
<template>
  <header v-if="!mobile || tab" class="top" @keydown.esc="closeMenus()">
    <div class="shell row">
      <RouterLink class="brand row" to="/" :aria-label="t('青屿社区')">
        <img :src="island" alt="" width="34" height="34" />
        {{ t('青屿') }}
      </RouterLink>
      <nav v-if="!mobile" class="row">
        <RouterLink :to="lastTab.home" class="row" :class="{ chosen: !inMessages && !inDownload }">
          <Compass />
          {{ t('广场') }}
        </RouterLink>
        <RouterLink
          :to="unread.notifications ? '/messages' : lastTab.messages"
          class="row"
          :class="{ chosen: inMessages }"
        >
          <MessagesSquare />
          {{ t('消息') }}
          <sup v-if="viewer && totalUnread">{{ totalUnread }}</sup>
        </RouterLink>
        <RouterLink
          v-if="showDownload"
          to="/download"
          class="row get-app"
          :class="{ chosen: inDownload }"
        >
          <Smartphone />
          App
        </RouterLink>
      </nav>
      <form
        class="search row"
        @submit.prevent="
          router.push({ path: '/', query: query.trim() ? { keyword: query.trim() } : {} })
        "
      >
        <Search />
        <input
          type="search"
          @keyup.enter="($event.target as HTMLInputElement).blur()"
          :aria-label="t('搜索主题')"
          :placeholder="t('搜索')"
          v-model="query"
        />
      </form>
      <RouterLink v-if="!mobile" to="/compose" class="primary publish">
        <PenLine />
        {{ t('发布') }}
      </RouterLink>
      <RouterLink
        v-else-if="showDownload"
        to="/download"
        class="round get-app"
        title="App"
        aria-label="App"
      >
        <Smartphone />
      </RouterLink>
      <button v-if="device.app" class="round" :aria-label="t('扫一扫')" @click="scan">
        <ScanLine />
      </button>
      <details class="language">
        <summary class="round" :title="t('语言')" :aria-label="t('语言')">
          <Languages />
        </summary>
        <div class="panel pop" @click="closeMenus()">
          <button
            v-if="device.app"
            :aria-pressed="preference === 'auto'"
            @click="preference = 'auto'"
          >
            {{ t('自动') }}<Check v-if="preference === 'auto'" class="push" />
          </button>
          <button
            v-for="lang in languages"
            :key="lang.code"
            :lang="lang.code"
            :aria-pressed="preference === lang.code"
            @click="preference = lang.code"
          >
            {{ lang.name }}
            <Check v-if="preference === lang.code" class="push" />
          </button>
        </div>
      </details>
      <button
        class="round theme"
        :title="t(theme === 'auto' ? '跟随系统' : theme === 'light' ? '亮色' : '暗色')"
        :aria-label="t('切换主题')"
        @click="theme = theme === 'auto' ? 'light' : theme === 'light' ? 'dark' : 'auto'"
      >
        <Monitor v-if="theme === 'auto'" />
        <Sun v-else-if="theme === 'light'" />
        <Moon v-else />
      </button>
      <details v-if="viewer" class="account">
        <summary :aria-label="t('账号')"><Avatar :user="viewer" /></summary>
        <div class="panel pop">
          <strong>{{ viewer.name }}</strong>
          <small>@{{ viewer.username }}</small>
          <PalettePicker />
          <RouterLink :to="lastTab.me || '/u/' + viewer.unique_id">
            <UserRound />
            {{ t('我的主页') }}
          </RouterLink>
          <RouterLink to="/settings">
            <Settings />
            {{ t('个人设置') }}
          </RouterLink>
          <button @click="logout">
            <LogOut />
            {{ t('退出登录') }}
          </button>
        </div>
      </details>
      <button class="login-link" v-else :disabled="loadingProfile" @click="login = true">
        {{ t(token ? '重试' : '登录') }}
      </button>
    </div>
  </header>
  <PageBar v-else-if="inDownload">App</PageBar>
  <PageBar
    v-else-if="route.path.startsWith('/settings')"
    :fallback="viewer && '/u/' + viewer.unique_id"
  >
    {{ t(String(route.name)) }}
  </PageBar>
  <main :class="{ shell: !inDownload }" :key="viewer?.unique_id">
    <section v-if="restricted && token && !viewer" class="panel empty">
      <span v-if="loadingProfile">{{ t('正在加载…') }}</span>
      <template v-else>
        <b>{{ t('暂时无法获取个人资料，请重试') }}</b>
        <button class="primary" @click="loadProfile">{{ t('重试') }}</button>
      </template>
    </section>
    <RouterView v-else v-slot="{ Component }">
      <KeepAlive include="Feed" :max="8">
        <component :is="Component" :key="pageKey" />
      </KeepAlive>
    </RouterView>
  </main>
  <footer
    v-if="
      footer &&
      (mobile || standalone || device.app
        ? route.path === '/settings'
        : !inMessages && route.path !== '/compose')
    "
    class="shell site-footer quiet"
    :aria-label="t('关于我们')"
  >
    <div class="row footer-info">
      <span class="row">
        <img :src="island" alt="" width="20" height="20" />{{ footer.copyright }}
      </span>
      <a
        v-for="item in footer.records"
        :key="item.url"
        :href="item.url"
        target="_blank"
        rel="noopener noreferrer"
        >{{ item.label }}</a
      >
    </div>
    <div v-if="footer.links" class="row footer-links">
      <a
        v-for="item in footer.links"
        :key="item.label"
        :href="item.url"
        :title="t(item.label)"
        :aria-label="t(item.label)"
        target="_blank"
        rel="noopener noreferrer"
      ></a>
    </div>
  </footer>
  <nav v-if="tab" class="bottom-nav" :aria-label="t('主导航')">
    <button :aria-pressed="tab === 'home'" @click="router.push(lastTab.home)">
      <Compass />{{ t('广场') }}
    </button>
    <button :aria-pressed="tab === 'boards'" @click="router.push('/?tab=boards')">
      <LayoutGrid />{{ t('版块') }}
    </button>
    <RouterLink
      class="primary"
      :aria-label="t('发布')"
      :to="{ path: '/compose', query: { board_id: route.query.board_id } }"
    >
      <Plus />
    </RouterLink>
    <button :aria-pressed="tab === 'messages'" @click="router.push('/messages/chat')">
      <MessagesSquare />{{ t('消息') }}
      <sup v-if="viewer && totalUnread">{{ totalUnread > 99 ? '99+' : totalUnread }}</sup>
    </button>
    <button
      :aria-pressed="tab === 'me'"
      @click="viewer ? router.push(lastTab.me || '/u/' + viewer.unique_id) : (login = true)"
    >
      <UserRound />{{ t('我的') }}
    </button>
  </nav>
  <dialog
    ref="confirmation"
    class="panel auth confirmation"
    aria-labelledby="confirm-action"
    aria-describedby="confirm-body"
    @click.self="confirmation?.close()"
  >
    <form method="dialog" class="stack">
      <h3 id="confirm-action">{{ t(question.action) }}</h3>
      <p id="confirm-body">{{ question.message }}</p>
      <div class="row">
        <button class="subtle" autofocus>{{ t('取消') }}</button>
        <button class="primary" value="confirm">{{ t(question.action) }}</button>
      </div>
    </form>
  </dialog>
  <dialog class="auth panel" ref="modal" @close="login = false" @click.self="login = false">
    <form class="stack" @submit.prevent="submit">
      <header class="row">
        <h2>{{ t(signup ? '加入青屿' : '登录青屿') }}</h2>
        <button class="round" :aria-label="t('关闭')" type="button" @click="login = false">
          <X />
        </button>
      </header>
      <template v-if="signup">
        <label>
          {{ t('昵称') }}
          <input
            v-model.trim="account.name"
            required
            maxlength="40"
            :placeholder="t('希望大家怎么称呼你？')"
          />
        </label>
        <label>
          {{ t('用户名') }}
          <input
            v-model.trim="account.username"
            required
            pattern="[a-z][a-z0-9_]{2,29}"
            :title="t('3～30 位小写字母、数字或下划线，首位为字母')"
            :placeholder="t('用于 @ 提及，注册后不可更改')"
          />
        </label>
        <label>
          {{ t('邮箱') }}
          <input v-model.trim="account.email" required type="email" autocomplete="email" />
        </label>
      </template>
      <label v-else>
        {{ t('用户名或邮箱') }}
        <input
          v-model.trim="identifier"
          required
          type="text"
          autocomplete="username"
          autocapitalize="none"
          spellcheck="false"
        />
      </label>
      <label>
        {{ t('密码') }}
        <input
          v-model="account.password"
          required
          minlength="6"
          type="password"
          :autocomplete="signup ? 'new-password' : 'current-password'"
        />
      </label>
      <p v-if="error" class="danger" role="alert">{{ t(error) }}</p>
      <button class="primary" :disabled="busy">{{ t(signup ? '注册' : '登录') }}</button>
      <button
        type="button"
        @click="
          () => {
            signup = !signup
            error = ''
          }
        "
      >
        {{ t(signup ? '已有账号？去登录' : '还没账号？立即注册') }}
      </button>
    </form>
  </dialog>
  <dialog v-if="device.app" ref="scanned" class="auth panel">
    <form method="dialog" class="stack">
      <header class="row">
        <h3>{{ t('扫码结果') }}</h3>
        <button class="round push" :aria-label="t('关闭')"><X /></button>
      </header>
      <p style="overflow-wrap: anywhere; white-space: pre-wrap; user-select: text">{{
        scanResult
      }}</p>
      <button class="primary" @click="clipboard.writeText(scanResult)">{{ t('复制') }}</button>
    </form>
  </dialog>
  <ImagePreview v-if="gallery" v-bind="gallery" @close="gallery = undefined">
    <template v-if="device.app" #default="{ src }">
      <button class="round save-image" :aria-label="t('保存图片')" @click="device.app.save(src)">
        <Download />
      </button>
    </template>
  </ImagePreview>
  <div v-if="toast" role="status" class="toast">{{ t(toast) }}</div>
</template>
