<script setup lang="ts">
  import { computed, onActivated, onDeactivated, ref, watch, watchEffect } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import BoardIcon from './BoardIcon.vue'
  import { boardVersion, topicChange } from './live'
  import {
    ArrowUpRight,
    ImagePlus,
    NotebookPen,
    Layers3,
    MessageSquare,
    Settings2,
    PenLine,
    ChevronRight,
    SearchX,
    Flame,
    History,
    Activity
  } from 'lucide-vue-next'
  import {
    api,
    initialPage,
    loadBoards,
    viewer,
    requireLogin,
    time,
    type Board,
    type Page,
    type Topic,
    type Profile,
    type Reply
  } from './forum'
  import Avatar from './Avatar.vue'
  import Pager from './Pager.vue'
  import Post from './Post.vue'
  const route = useRoute(),
    router = useRouter()
  const user = ref<Profile>()
  const boards = ref<Board[]>([])
  const posts = ref<Page<Topic>>()
  const replies = ref<Page<Reply>>()
  const busy = ref(true)
  const failed = ref('')
  const sort = computed(() => route.query.sort || 'active')
  const selected = computed(() => boards.value.find((b) => b.id === Number(route.query.board_id)))
  const heading = computed(() => {
    if (user.value) return user.value.name + '发布的主题'
    if (route.query.keyword) return '搜索「' + route.query.keyword + '」'
    return selected.value?.name || '全部主题'
  })
  const own = computed(() => viewer.value && viewer.value.id === user.value?.id)
  const sorts = [
    { id: 'active', name: '活跃', icon: Activity },
    { id: 'latest', name: '最新', icon: History },
    { id: 'hot', name: '热门', icon: Flame }
  ]
  let active = true
  let seq = 0
  const here = route.path
  async function load(first?: Page<Topic>) {
    if (!active || route.path !== here) return
    const current = ++seq
    failed.value = ''
    try {
      if (first) {
        if (viewer.value && first.items.length) {
          const params = new URLSearchParams()
          for (const item of first.items) params.append('ids[]', String(item.id))
          const states = await api<Record<number, Pick<Topic, 'liked' | 'favorited'>>>(
            '/me/reactions?' + params
          )
          if (current !== seq) return
          for (const item of first.items) Object.assign(item, states[item.id])
        }
        posts.value = first
        return
      }
      if (route.params.user)
        user.value =
          Number(route.params.user) === viewer.value?.id
            ? viewer.value
            : await api<Profile>('/users/' + route.params.user)
      const params = new URLSearchParams({
        page: String(route.query.page || 1),
        sort: String(sort.value)
      })
      if (route.query.board_id) params.set('board_id', String(route.query.board_id))
      if (route.query.keyword) params.set('keyword', String(route.query.keyword))
      if (user.value) params.set('user_id', String(user.value.id))
      const tab = own.value && route.query.tab
      const path = tab === 'replies' ? '/me/replies' : tab === 'saved' ? '/me/favorites' : '/topics'
      if (tab === 'replies') {
        const data = await api<Page<Reply>>(path + '?' + params)
        if (current !== seq) return
        replies.value = data
        posts.value = undefined
      } else {
        const data = await api<Page<Topic>>(path + '?' + params)
        if (current !== seq) return
        posts.value = data
        replies.value = undefined
      }
    } catch (e) {
      failed.value = (e as Error).message
    } finally {
      if (current === seq) busy.value = false
    }
  }
  async function refresh() {
    if (!active) return
    load()
    boards.value = await loadBoards()
    if (active && route.query.board_id && !selected.value) router.replace('/')
  }
  onActivated(() => {
    active = true
    const page = initialPage<{ topics: Page<Topic>; boards: Board[]; profile?: Profile }>()
    if (!page) return refresh()
    user.value = page.profile
    boards.value = page.boards || []
    load(page.topics)
  })
  watch(boardVersion, refresh)
  watchEffect(() => {
    if (route.path === here && (!route.query.tab || route.query.tab === 'topics')) {
      document.title = heading.value + ' · 青屿社区'
    }
  })
  watch(topicChange, () => load())
  onDeactivated(() => (active = false))
  watch(
    () => route.fullPath,
    () => load()
  )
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
    <section class="stack feed">
      <div v-if="user" class="panel row profile">
        <Avatar :user="user" />
        <div>
          <h2>{{ user.name }}</h2>
          <small
            >@{{ user.username
            }}<span v-if="user.unique_id"> · UID {{ user.unique_id }}</span></small
          >
        </div>
        <RouterLink v-if="own" class="subtle push" to="/settings">
          <Settings2 />
          编辑资料
        </RouterLink>
        <RouterLink v-else class="primary push" :to="'/messages/chat?to=' + user.id">
          <MessageSquare />
          私信
        </RouterLink>
      </div>
      <div v-else-if="!route.params.user && !route.query.keyword" class="panel row invite">
        <Avatar v-if="viewer" :user="viewer" />
        <i v-else class="round"><PenLine /></i>
        <button class="prompt" @click="write('moment')">分享今天的新鲜事…</button>
        <button title="添加图片" @click="write('photos')">
          <ImagePlus />
          <span>图片</span>
        </button>
        <button @click="write('article')">
          <NotebookPen />
          写长帖
        </button>
      </div>
      <section class="panel thread-list">
        <div class="row tabs" v-if="own">
          <RouterLink
            v-for="(label, key) in { topics: '我的主题', replies: '我的回复', saved: '我的收藏' }"
            :key="key"
            :class="{ active: (route.query.tab || 'topics') === key }"
            :to="{ query: { tab: key } }"
          >
            {{ label }}
          </RouterLink>
        </div>
        <div class="row tabs" v-else>
          <h3 v-if="user">发布的主题</h3>
          <h3 v-else>
            <BoardIcon v-if="selected && !route.query.keyword" :icon="selected.icon" />
            {{ heading }}
          </h3>
          <div class="row push">
            <RouterLink
              v-for="tab in sorts"
              :key="tab.id"
              :to="{ query: { ...route.query, sort: tab.id, page: undefined } }"
              :class="{ active: sort === tab.id }"
            >
              <component :is="tab.icon" />
              {{ tab.name }}
            </RouterLink>
          </div>
        </div>
        <div class="row strips" v-if="!user">
          <RouterLink :class="{ active: !selected }" to="/">
            <Layers3 />
            全部
          </RouterLink>
          <RouterLink
            v-for="b in boards"
            :key="b.id"
            :class="{ active: selected?.id === b.id }"
            :to="{ query: { board_id: b.id } }"
          >
            <BoardIcon :icon="b.icon" />
            {{ b.name }}
          </RouterLink>
        </div>
        <div v-if="busy" class="empty">正在加载…</div>
        <div v-else-if="failed" class="empty">
          {{ failed }}
          <button @click="load()">重新加载</button>
        </div>
        <div v-else-if="!(posts || replies)?.items?.length" class="empty">
          <SearchX v-if="route.query.keyword" />
          <NotebookPen v-else />
          <b>{{
            route.query.keyword ? '没有找到相关主题' : user ? '这里还没有内容' : '这里还没有主题'
          }}</b>
          <RouterLink v-if="route.query.keyword" to="/">返回广场</RouterLink>
          <button v-else-if="!user" class="primary" @click="write('moment')">
            <PenLine />
            发布第一条动态
          </button>
        </div>
        <Post v-for="t in posts?.items" :key="t.id" :topic="t" />
        <RouterLink
          v-for="r in replies?.items"
          :key="r.id"
          :to="'/t/' + r.topic_id + '#r-' + r.id"
          class="line-item"
        >
          <p>{{ r.content || '[图片]' }}</p>
          <small>{{ r.topic_title }} · {{ time(r.created_at) }}</small>
        </RouterLink>
        <Pager v-if="posts || replies" v-bind="(posts || replies)!" @go="page" />
      </section>
    </section>
    <aside class="stack">
      <div class="panel intro">
        <svg viewBox="0 0 320 106" aria-hidden="true">
          <defs>
            <linearGradient id="sky" x2="0" y2="1">
              <stop stop-color="#a3dfd8" />
              <stop offset="1" stop-color="#f8efce" />
            </linearGradient>
          </defs>
          <path fill="url(#sky)" d="M0 0h320v106H0z" />
          <circle cx="239" cy="41" r="19" fill="#fff0b7" />
          <path fill="#92c7b4" d="M0 51 45 29 69 40 85 38 166 66 238 53 320 72V90H0Z" />
          <path
            fill="#53aa9e"
            d="M0 34 39 50 57 49 109 67 148 71 177 67 215 72 245 67 320 29V88H0Z"
          />
          <path fill="#157868" d="M0 51 19 58 34 54 87 74H0M218 78 278 56 289 57 320 42V78" />
          <path fill="#aaDFd7" d="M0 74H320V106H0z" />
          <path
            fill="none"
            stroke="#fef7d3"
            stroke-width="2"
            d="M212 78h41m-61 4h48m-19 5h46m-61 6h31m-30 7h56M58 80h34"
          />
          <path fill="#0b655b" d="M0 64 77 87 99 88 142 106H0M320 66 284 82 261 84 237 90H320" />
          <path
            fill="none"
            stroke="#286a61"
            stroke-width="1.8"
            d="M143 35q6 -3 10 3 2 -7 9 -8m12 -9q4 -2 7 3 1 -4 7 -5"
          />
          <path fill="#e9fffc" d="M175 85v-18l-12 18m14 -12v12h6" />
          <path d="M161 87h25l-5 3h-17" fill="#155e57" />
        </svg>
        <div class="stack">
          <h3>青屿社区</h3>
          <p>记录生活里的小事，和有趣的人聊聊。</p>
          <RouterLink class="subtle" to="/messages/chat">
            <MessageSquare />
            进入聊天
            <ArrowUpRight />
          </RouterLink>
        </div>
      </div>
      <section class="panel boards">
        <h3>浏览版块</h3>
        <RouterLink class="row" :class="{ active: !user && !selected }" to="/">
          <Layers3 />
          全部主题
          <ChevronRight class="push" />
        </RouterLink>
        <RouterLink
          class="row"
          v-for="b in boards"
          :key="b.id"
          :to="{ path: '/', query: { board_id: b.id } }"
          :class="{ active: selected?.id === b.id }"
          :title="b.description"
        >
          <BoardIcon :icon="b.icon" />
          {{ b.name }}
          <ChevronRight class="push" />
        </RouterLink>
      </section>
    </aside>
  </div>
</template>
