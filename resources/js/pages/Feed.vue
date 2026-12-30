<script setup lang="ts">
  import { computed, onActivated, onDeactivated, ref, watch, watchEffect } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import BoardIcon from '../components/BoardIcon.vue'
  import { boardVersion, topicChange } from '../live'
  import { t } from '../i18n'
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
  import { api, bbs } from '../api/request'
  import { boardName, initialPage, mobile, notice, time } from '../forum'
  import { viewer, requireLogin } from '../session'
  import { type Board, type Page, type Topic, type Profile, type Reply } from '../types'
  import Avatar from '../components/Avatar.vue'
  import ContentSkeleton from '../components/ContentSkeleton.vue'
  import Pager from '../components/Pager.vue'
  import Post from '../components/Post.vue'
  const route = useRoute(),
    router = useRouter()
  const user = ref<Profile>()
  const boards = ref<Board[]>([])
  const posts = ref<Page<Topic>>()
  const replies = ref<Page<Reply>>()
  const busy = ref(true)
  const failed = ref('')
  const sort = computed(() => route.query.sort || 'active')
  const browse = computed(() => mobile.value && route.query.tab === 'boards' && !route.params.user)
  const selected = computed(() => boards.value.find((b) => b.id === Number(route.query.board_id)))
  const description = (text: string) => (text === '分享想法，交流见闻' ? t(text) : text)
  const heading = computed(() => {
    if (browse.value) return t('浏览版块')
    if (route.query.keyword) return t('搜索「:keyword」', { keyword: String(route.query.keyword) })
    if (user.value) return t(':name发布的主题', { name: user.value.name })
    return selected.value ? boardName(selected.value.name) : t('全部主题')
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
    if (!active || route.path !== here || browse.value) return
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
          Number(route.params.user) === viewer.value?.id
            ? viewer.value
            : await bbs.user(String(route.params.user))
        if (current !== seq) return
        user.value = profile
      }
      const params = new URLSearchParams({
        page: String(route.query.page || 1),
        sort: String(sort.value)
      })
      if (route.query.board_id) params.set('board_id', String(route.query.board_id))
      if (route.query.keyword) params.set('keyword', String(route.query.keyword))
      if (user.value) params.set('user_id', String(user.value.id))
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
      if (first) notice((e as Error).message)
      else failed.value = (e as Error).message
    } finally {
      if (current === seq) busy.value = false
    }
  }
  async function refresh() {
    if (!active) return
    load()
    boards.value = await bbs.boards()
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
    if (route.path !== here) return
    const privateTab = route.params.user && ['replies', 'saved'].includes(String(route.query.tab))
    document.title = (privateTab ? t('我的') : heading.value) + ' · ' + t('青屿社区')
  })
  watch(topicChange, () => load())
  onDeactivated(() => (active = false))
  watch([() => route.fullPath, browse], () => load())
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
    <section v-if="!browse" class="stack feed">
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
          {{ t('编辑资料') }}
        </RouterLink>
        <RouterLink v-else class="primary push" :to="'/messages/chat?to=' + user.id">
          <MessageSquare />
          {{ t('私信') }}
        </RouterLink>
      </div>
      <div v-else-if="!route.params.user && !route.query.keyword" class="panel row invite">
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
        <div class="row tabs" v-if="own">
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
          <h3 v-else>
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
        <div class="row strips" v-if="!user">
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
        <svg viewBox="0 0 320 106" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
          <defs>
            <linearGradient id="sky" x2="0" y2="1">
              <stop stop-color="var(--sky)" />
              <stop offset="1" stop-color="var(--horizon)" />
            </linearGradient>
          </defs>
          <path fill="url(#sky)" d="M0 0h320v106H0z" />
          <g class="stars" fill="white">
            <circle cx="42" cy="16" r="1.2" />
            <circle cx="103" cy="27" r=".8" />
            <circle cx="121" cy="12" r="1" />
            <circle cx="185" cy="39" r="1" />
            <circle cx="211" cy="12" r=".8" />
            <circle cx="293" cy="28" r="1.2" />
          </g>
          <circle cx="239" cy="41" r="27" fill="#fff0b7" opacity=".15" />
          <circle cx="239" cy="41" r="19" fill="#fff0b7" />
          <path fill="var(--ridge)" d="M0 51 45 29 69 40 85 38 166 66 238 53 320 72V90H0Z" />
          <path
            fill="var(--water)"
            d="M0 34 39 50 57 49 109 67 148 71 177 67 215 72 245 67 320 29V88H0Z"
          />
          <path fill="var(--fill)" d="M0 51 19 58 34 54 87 74H0M218 78 278 56 289 57 320 42V78" />
          <path fill="var(--sky)" d="M0 74H320V106H0z" />
          <path
            fill="none"
            stroke="#fef7d3"
            stroke-width="1.5"
            stroke-linecap="round"
            opacity=".7"
            d="M212 78h41m-61 4h48m-19 5h46m-61 6h31m-30 7h56M58 80h34"
          />
          <path
            fill="var(--coast)"
            d="M0 64 77 87 99 88 142 106H0M320 66 284 82 261 84 237 90H320"
          />
          <path
            fill="none"
            stroke="var(--coast)"
            stroke-width="1.8"
            d="M143 35q6 -3 10 3 2 -7 9 -8m12 -9q4 -2 7 3 1 -4 7 -5"
          />
          <path fill="#fff" d="M175 85V62l-15 23m17-16v16h9" />
          <path stroke="#fff" stroke-linecap="round" opacity=".6" d="M165 93h18m-25 4h18m-23 4h7" />
          <path d="M161 87h25l-5 3h-17" fill="var(--coast)" />
        </svg>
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
