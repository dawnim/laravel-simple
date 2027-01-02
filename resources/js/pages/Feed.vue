<script setup lang="ts">
  import { computed, onActivated, onDeactivated, ref, watch, watchEffect } from 'vue'
  import { useRouter } from 'vue-router'
  import intro from '../images/intro.svg?raw'
  import bay from '../images/bay.svg?raw'
  import BoardIcon from '../components/BoardIcon.vue'
  import { boardVersion, online, topicChange } from '../live'
  import { locale, t } from '../i18n'
  import { device } from '../platform'
  import {
    ArrowUpRight,
    ImagePlus,
    NotebookPen,
    Layers3,
    MapPin,
    MessageSquare,
    Settings,
    Wallet,
    Coins,
    X,
    PenLine,
    ChevronRight,
    SearchX,
    Flame,
    History,
    Activity
  } from 'lucide-vue-next'
  import { api, bbs } from '../api/request'
  import { boards } from '../composables/pages'
  import { unavailable } from '../composables/list'
  import { boardName, initialPage, mobile, notice, refreshUnread, time } from '../forum'
  import { viewer, requireLogin } from '../session'
  import { type Board, type Page, type Topic, type Profile, type Reply } from '../types'
  import Avatar from '../components/Avatar.vue'
  import ContentSkeleton from '../components/ContentSkeleton.vue'
  import Pager from '../components/Pager.vue'
  import Post from '../components/Post.vue'
  import PageBar from '../components/PageBar.vue'
  const router = useRouter()
  // 缓存的列表只读取自己的筛选条件，切换版块时不重绘隐藏页。
  const route = router.currentRoute.value
  const user = ref<Profile>()
  const posts = ref<Page<Topic>>()
  const replies = ref<Page<Reply>>()
  const busy = ref(true)
  const failed = ref('')
  const sort = route.query.sort || 'active'
  const browse = computed(() => mobile.value && route.query.tab === 'boards' && !route.params.user)
  const selected = computed(() => boards.value.find((b) => b.id === Number(route.query.board_id)))
  const description = (text: string) => (text === '分享想法，交流见闻' ? t(text) : text)
  const heading = computed(() => {
    if (browse.value) return t('浏览版块')
    if (route.query.keyword) return t('搜索「:keyword」', { keyword: String(route.query.keyword) })
    if (user.value) return t(':name发布的主题', { name: user.value.name })
    return selected.value ? boardName(selected.value.name) : t('全部主题')
  })
  const own = computed(() => viewer.value && viewer.value.unique_id === user.value?.unique_id)
  const versions = ref<HTMLDialogElement>()
  const checking = ref(false)
  const updateResult = ref('')
  async function checkUpdate() {
    checking.value = true
    try {
      updateResult.value = await device.app!.checkUpdate()
    } catch {
      updateResult.value = t('检查更新失败，请稍后重试')
    } finally {
      checking.value = false
    }
  }
  const detail = computed(
    () =>
      mobile.value &&
      (route.params.user
        ? route.params.user !== viewer.value?.unique_id
        : route.query.keyword || route.query.board_id)
  )
  const sorts = [
    { id: 'active', name: '活跃', icon: Activity },
    { id: 'latest', name: '最新', icon: History },
    { id: 'hot', name: '热门', icon: Flame }
  ]
  let active = true
  let seq = 0
  async function load(first?: Page<Topic>) {
    if (!active || router.currentRoute.value.fullPath !== route.fullPath || browse.value) return
    const current = ++seq
    failed.value = ''
    busy.value = !posts.value && !replies.value
    try {
      if (first) {
        posts.value = first
        if (viewer.value && first.items.length) {
          const params = new URLSearchParams()
          for (const item of first.items) params.append('ids[]', String(item.id))
          const states = await api<Record<number, Pick<Topic, 'liked' | 'favorited'>>>(
            '/me/reactions?' + params
          )
          if (current !== seq) return
          for (const item of posts.value.items) Object.assign(item, states[item.id])
        }
        return
      }
      if (route.params.user) {
        const profile =
          route.params.user === viewer.value?.unique_id
            ? viewer.value
            : await bbs.user(String(route.params.user))
        if (current !== seq) return
        user.value = profile
      }
      const params = new URLSearchParams({
        page: String(route.query.page || 1),
        sort: String(sort)
      })
      if (route.query.board_id) params.set('board_id', String(route.query.board_id))
      if (route.query.keyword) params.set('keyword', String(route.query.keyword))
      if (user.value) params.set('user_id', user.value.unique_id)
      const tab = own.value && route.query.tab
      if (tab === 'replies') {
        const data = await api<Page<Reply>>('/me/replies?' + params)
        if (current !== seq) return
        replies.value = data
        posts.value = undefined
      } else {
        const data = await bbs.topics(params.toString(), tab === 'saved')
        if (current !== seq) return
        posts.value = data
        replies.value = undefined
      }
    } catch (e) {
      if (current !== seq) return
      if (unavailable(e)) user.value = posts.value = replies.value = undefined
      if (!posts.value && !replies.value) failed.value = (e as Error).message
      else if (first) notice((e as Error).message)
    } finally {
      if (current === seq) busy.value = false
    }
  }
  async function refresh() {
    if (!active || router.currentRoute.value.fullPath !== route.fullPath) return
    load()
    const items = await bbs.boards()
    if (!active || router.currentRoute.value.fullPath !== route.fullPath) return
    boards.value = items
    if (route.query.board_id && !selected.value) router.replace('/')
  }
  onActivated(() => {
    active = true
    const page = initialPage<{ topics: Page<Topic>; boards: Board[]; profile?: Profile }>()
    if (!page) {
      if (!online.value && viewer.value && route.params.user === viewer.value.unique_id)
        void refreshUnread().catch(() => {})
      return refresh()
    }
    user.value = page.profile
    boards.value = page.boards || []
    load(page.topics)
  })
  watch(boardVersion, refresh)
  watchEffect(() => {
    if (router.currentRoute.value.fullPath !== route.fullPath) return
    const privateTab = route.params.user && ['replies', 'saved'].includes(String(route.query.tab))
    document.title = (privateTab ? t('我的') : heading.value) + ' · ' + t('青屿社区')
  })
  watch(topicChange, (change) => {
    if (change?.removed) {
      if (posts.value?.items)
        posts.value.items = posts.value.items.filter((p) => p.id !== change.id)
      if (replies.value?.items)
        replies.value.items = replies.value.items.filter((r) => r.topic_id !== change.id)
    } else load()
  })
  onDeactivated(() => (active = false))
  watch(mobile, () => {
    if (route.query.tab === 'boards') load()
  })
  function boardLink(board_id?: number) {
    return { path: '/', query: { board_id, sort: route.query.sort } }
  }
  function page(n: number) {
    router.push({ query: { ...route.query, page: n } })
  }
  function write(mode: string) {
    if (requireLogin())
      router.push({ path: '/compose', query: { mode, board_id: route.query.board_id } })
  }
</script>
<template>
  <div class="columns">
    <PageBar v-if="detail" :fallback="route.query.board_id ? '/?tab=boards' : '/'">
      {{ route.params.user ? user?.name : route.query.keyword || selected ? heading : '' }}
    </PageBar>
    <section v-if="!browse" class="stack feed">
      <div v-if="user" class="panel row profile">
        <div class="profile-art" v-html="bay" />
        <Avatar :user="user" />
        <div>
          <h2 class="row">
            <span :title="user.name">{{ user.name }}</span>
            <span v-if="user.login_region" class="region"><MapPin />{{ user.login_region }}</span>
          </h2>
          <small class="row">
            <span :title="'@' + user.username">@{{ user.username }}</span>
            <span v-if="user.unique_id">UID {{ user.unique_id }}</span>
          </small>
        </div>
        <RouterLink
          class="row profile-action"
          :to="own ? '/settings' : '/messages/chat?to=' + user.unique_id"
          :aria-label="t(own ? '个人设置' : '私信')"
          :title="t(own ? '个人设置' : '私信')"
        >
          <Settings v-if="own" />
          <template v-else><MessageSquare /><span>{{ t('私信') }}</span></template>
        </RouterLink>
        <div v-if="own && viewer" class="row profile-footer">
          <RouterLink class="row accent" to="/settings/bills" :aria-label="t('积分流水')">
            <Coins />
            {{ t('积分') }} <b>{{ viewer.score?.toLocaleString(locale) }}</b>
          </RouterLink>
          <RouterLink class="row accent" to="/settings/bills?account=balance" :aria-label="t('余额流水')">
            <Wallet />
            {{ t('余额') }} <b>{{ viewer.balance?.toLocaleString(locale) }}</b>
          </RouterLink>
          <template v-if="device.app">
            <button class="push" :aria-label="t('版本信息')" @click="versions?.showModal()">
              app v{{ device.app.version }} · res v{{ device.app.resourceVersion }}
            </button>
            <dialog
              ref="versions"
              class="panel versions"
              :aria-label="t('版本信息')"
              @click.self="versions?.close()"
              @close="updateResult = ''"
            >
              <form method="dialog" class="stack">
                <header class="row">
                  <h3>{{ t('版本信息') }}</h3>
                  <button class="round" :aria-label="t('关闭')"><X /></button>
                </header>
                <p class="row"
                  >{{ t('App 版本') }}<b class="push">v{{ device.app.version }}</b></p
                >
                <p class="row"
                  >{{ t('资源版本') }}<b class="push">v{{ device.app.resourceVersion }}</b></p
                >
                <div v-if="device.app.releaseNotes">
                  <h3>{{ t('更新说明') }}</h3>
                  <p class="quiet">{{ device.app.releaseNotes }}</p>
                </div>
                <p v-if="updateResult && !checking" role="status" class="quiet">{{
                  updateResult
                }}</p>
                <button type="button" class="subtle" :disabled="checking" @click="checkUpdate">
                  {{ t(checking ? '正在检查…' : '检查更新') }}
                </button>
              </form>
            </dialog>
          </template>
        </div>
      </div>
      <div v-else-if="route.params.user" class="panel row profile skeleton">
        <i class="avatar" /><i />
      </div>
      <div v-else-if="!route.query.keyword" class="panel row invite">
        <Avatar v-if="viewer" :user="viewer" />
        <i v-else class="round"><PenLine /></i>
        <button class="prompt" @click="write('moment')">
          <span>{{ t('分享今天的新鲜事…') }}</span>
        </button>
        <button :aria-label="t('添加图片')" :title="t('添加图片')" @click="write('photos')">
          <ImagePlus />
          <span>{{ t('图片') }}</span>
        </button>
        <button @click="write('article')">
          <NotebookPen />
          {{ t('写长帖') }}
        </button>
      </div>
      <section class="panel thread-list">
        <div v-if="route.params.user && !user" class="row tabs skeleton"><i /><i /><i /></div>
        <div class="row tabs" v-else-if="own">
          <RouterLink
            v-for="(label, key) in { topics: '我的主题', replies: '我的回复', saved: '我的收藏' }"
            :key="key"
            :class="{ active: (route.query.tab || 'topics') === key }"
            :to="{ query: { tab: key } }"
          >
            {{ t(label) }}
          </RouterLink>
        </div>
        <div class="row tabs" v-else>
          <h3 v-if="user">{{ t('发布的主题') }}</h3>
          <h3 v-else-if="!detail">
            <BoardIcon v-if="selected && !route.query.keyword" :icon="selected.icon" />
            {{ heading }}
          </h3>
          <div class="row push sorts">
            <RouterLink
              v-for="tab in sorts"
              :key="tab.id"
              :to="{ query: { ...route.query, sort: tab.id, page: undefined } }"
              :class="{ active: sort === tab.id }"
            >
              <component :is="tab.icon" />
              {{ t(tab.name) }}
            </RouterLink>
          </div>
        </div>
        <div class="row strips" v-if="!route.params.user">
          <RouterLink :class="{ active: !selected }" :to="boardLink()">
            <Layers3 />
            {{ t('全部') }}
          </RouterLink>
          <RouterLink
            v-for="b in boards"
            :key="b.id"
            :class="{ active: selected?.id === b.id }"
            :to="boardLink(b.id)"
          >
            <BoardIcon :icon="b.icon" />
            {{ boardName(b.name) }}
          </RouterLink>
        </div>
        <ContentSkeleton v-if="busy && !posts" :count="4" />
        <div v-else-if="failed" class="empty">
          {{ t(failed) }}
          <button @click="load()">{{ t('重新加载') }}</button>
        </div>
        <div v-else-if="!(posts || replies)?.items?.length" class="empty">
          <SearchX v-if="route.query.keyword" />
          <NotebookPen v-else />
          <b>{{
            t(route.query.keyword ? '没有找到相关主题' : user ? '这里还没有内容' : '这里还没有主题')
          }}</b>
          <RouterLink v-if="route.query.keyword" to="/">{{ t('返回广场') }}</RouterLink>
          <button v-else-if="!user" class="primary" @click="write('moment')">
            <PenLine />
            {{ t('发布第一条动态') }}
          </button>
        </div>
        <Post v-for="topic in posts?.items" :key="topic.id" :topic="topic" :syncing="busy" />
        <RouterLink
          v-for="r in replies?.items"
          :key="r.id"
          :to="'/t/' + r.topic_id + '#r-' + r.id"
          class="line-item"
        >
          <p>{{ r.content || t('[图片]') }}</p>
          <small>{{ r.topic_title || t('[图片]') }} · {{ time(r.created_at) }}</small>
        </RouterLink>
        <Pager v-if="posts || replies" v-bind="(posts || replies)!" @go="page" />
      </section>
    </section>
    <aside class="stack" :class="{ browse }">
      <div class="panel intro">
        <div class="intro-art" v-html="intro" />
        <div class="stack">
          <h3>{{ t('青屿社区') }}</h3>
          <p>{{ t('记录生活里的小事，和有趣的人聊聊。') }}</p>
          <RouterLink v-if="!browse" class="subtle" to="/messages/chat">
            <MessageSquare />
            {{ t('进入聊天') }}
            <ArrowUpRight />
          </RouterLink>
        </div>
      </div>
      <section class="panel boards">
        <h3>{{ t('浏览版块') }}</h3>
        <RouterLink
          class="row"
          :class="{ active: !browse && !user && !selected }"
          :to="boardLink()"
        >
          <Layers3 />
          {{ t('全部主题') }}
          <ChevronRight class="push" />
        </RouterLink>
        <RouterLink
          class="row"
          v-for="b in boards"
          :key="b.id"
          :to="boardLink(b.id)"
          :class="{ active: selected?.id === b.id }"
          :title="description(b.description)"
        >
          <BoardIcon :icon="b.icon" />
          <span>
            {{ boardName(b.name) }}
            <small v-if="browse && b.description">{{ description(b.description) }}</small>
          </span>
          <ChevronRight class="push" />
        </RouterLink>
      </section>
    </aside>
  </div>
</template>
