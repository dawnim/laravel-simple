<script setup lang="ts">
  import { nextTick, ref, onMounted, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import {
    ChevronLeft,
    ArrowDownUp,
    Trash2,
    Quote,
    Reply as ReplyIcon,
    SquarePen,
    X,
    Lock
  } from 'lucide-vue-next'
  import { ImageGallery } from '@dawnim/laravel-admin/media'
  import {
    api,
    initialPage,
    notice,
    markNotice,
    viewer,
    time,
    layout,
    imageURLs,
    openImages,
    requireLogin,
    type Topic,
    type Reply,
    type Page
  } from './forum'
  import Avatar from './Avatar.vue'
  import Post from './Post.vue'
  import BoardIcon from './BoardIcon.vue'
  import { boardVersion, topicChange } from './live'
  import Body from './Body.vue'
  import Pager from './Pager.vue'
  import Composer, { type Draft } from './Composer.vue'
  const route = useRoute(),
    router = useRouter()
  const topic = ref<Topic>(),
    replies = ref<Page<Reply>>(),
    failed = ref('')
  const order = ref('asc'),
    own = ref(false),
    current = ref<Reply>(),
    edit = ref<Reply>(),
    quote = ref(false)
  const input = ref<InstanceType<typeof Composer>>()
  const path = '/topics/' + route.params.id
  async function load(page = 1, target = 0, ready?: Page<Reply>): Promise<void> {
    const params = new URLSearchParams({ order: order.value, page: String(page) })
    if (own.value) params.set('author_only', '1')
    if (target) params.set('around_id', String(target))
    try {
      replies.value =
        ready && (!target || ready.items.some((r) => r.id === target && !r.deleted_at))
          ? ready
          : await api<Page<Reply>>(path + '/replies?' + params)
    } catch (error) {
      if (!target || (error as Error).name !== 'NotFoundError') throw error
      notice('该回复已不可见')
      return load()
    }
    await nextTick()
    if (target || route.hash === '#replies' || page > 1) {
      const node = document.getElementById(target ? 'r-' + target : 'replies')
      node?.scrollIntoView({ block: target ? 'center' : 'start' })
      if (target)
        node?.animate([{ background: 'var(--wash)' }, { background: 'transparent' }], {
          duration: 2200
        })
    }
  }
  async function refresh(initial = false) {
    try {
      const page = initial ? initialPage<{ topic: Topic; replies: Page<Reply> }>() : undefined
      if (page) {
        const state = await api<Pick<Topic, 'liked' | 'favorited'>>(path + '/views', 'POST')
        topic.value = { ...page.topic, ...state, view_count: page.topic.view_count + 1 }
      } else {
        topic.value = await api<Topic>(initial ? path : path + '?preview=1')
      }
      failed.value = ''
      await load(
        replies.value?.page || Number(route.query.page) || 1,
        initial ? Number(route.hash.slice(3)) : 0,
        page?.replies
      )
      if (initial && route.query.notice) await markNotice(Number(route.query.notice))
      if (
        current.value &&
        !replies.value?.items.some((r) => r.id === current.value?.id && !r.deleted_at)
      ) {
        current.value = undefined
        quote.value = false
      }
    } catch (e) {
      topic.value = undefined
      failed.value = (e as Error).message
    }
  }
  onMounted(() => refresh(true))
  watch(topic, (post) => {
    document.title = (post?.page_title || '内容不可见') + ' · 青屿社区'
  })
  watch(
    () => route.query.page,
    (page) => load(Number(page) || 1)
  )
  watch(boardVersion, () => refresh())
  watch(topicChange, (change) => {
    if (change?.id === Number(route.params.id)) refresh()
  })
  async function locate(id?: number) {
    if (id) {
      own.value = false
      await load(1, id)
    } else scrollTo({ top: 0, behavior: 'smooth' })
  }
  async function reply(quoted = false, row?: Reply, editing = false) {
    if (!requireLogin() || topic.value?.locked_at) return
    current.value = editing ? undefined : row
    quote.value = quoted
    edit.value = editing ? row : undefined
    await nextTick()
    document.getElementById('respond')?.scrollIntoView({ block: 'center' })
    input.value?.focus()
  }
  async function send({ ids, content, request_id }: Draft) {
    const data = {
      content,
      image_ids: ids,
      request_id,
      reply_to_id: edit.value?.reply_to_id || current.value?.id,
      is_quote: edit.value?.is_quote ?? quote.value
    }
    const item = await api<Reply>(
      edit.value ? '/replies/' + edit.value.id : path + '/replies',
      edit.value ? 'PATCH' : 'POST',
      data
    )
    if (!edit.value) topic.value!.reply_count++
    current.value = edit.value = undefined
    quote.value = false
    await locate(item.id)
  }
  async function remove(row: Reply) {
    if (!confirm('确定删除这条回复吗？')) return
    await api('/replies/' + row.id, 'DELETE')
    topic.value!.reply_count--
    await load(replies.value!.page)
  }
</script>
<template>
  <div class="stack reading">
    <div class="row crumb">
      <RouterLink to="/">
        <ChevronLeft />
        广场
      </RouterLink>
      <span v-if="topic">/</span>
      <RouterLink v-if="topic" :to="{ path: '/', query: { board_id: topic.board_id } }">
        <BoardIcon :icon="topic.board_icon" />
        {{ topic.board_name }}
      </RouterLink>
    </div>
    <div v-if="failed" class="panel empty">{{ failed }}</div>
    <template v-if="topic">
      <Post class="panel" :topic="topic" detail @reply="(q) => reply(q)" />
      <section class="panel" id="replies">
        <div class="row tabs">
          <h3>回复 · {{ topic.reply_count }}</h3>
          <button
            class="push"
            :class="{ accent: own }"
            @click="
              () => {
                own = !own
                load()
              }
            "
          >
            只看楼主
          </button>
          <button
            @click="
              () => {
                order = order === 'asc' ? 'desc' : 'asc'
                load()
              }
            "
          >
            <ArrowDownUp />
            {{ order === 'asc' ? '正序' : '倒序' }}
          </button>
        </div>
        <div v-if="replies && !replies.items?.length" class="empty">
          {{ own ? '楼主还没有回复' : '还没有回复' }}
        </div>
        <article class="reply" v-for="(r, i) in replies?.items" :key="r.id" :id="'r-' + r.id">
          <small v-if="r.deleted_at">此回复已删除</small>
          <template v-else>
            <div class="row byline">
              <RouterLink :to="'/u/' + r.author.id" class="author row">
                <Avatar :user="r.author" />
                {{ r.author.name }}
              </RouterLink>
              <span class="badge" v-if="topic.author.id === r.author.id">楼主</span>
              <time>{{ time(r.created_at) }}</time>
              <small class="push">
                #{{
                  (order === 'asc' ? 1 : replies!.total) +
                  (order === 'asc' ? 1 : -1) * ((replies!.page - 1) * replies!.per_page + i)
                }}
              </small>
            </div>
            <button
              v-if="r.quote"
              class="quoted"
              :disabled="!r.quote.name"
              @click="locate(r.reply_to_id)"
            >
              {{ r.is_quote ? '引用' : '回复' }} {{ r.quote.name }}
              {{ r.is_quote || !r.quote.name ? r.quote.content : '' }}
            </button>
            <Body markdown :text="r.content" :mentions="r.mentions || {}" />
            <ImageGallery
              :images="imageURLs('replies', r)"
              :mode="layout"
              @select="openImages(imageURLs('replies', r), $event)"
            />
            <div class="row actions">
              <template v-if="!topic.locked_at">
                <button @click="reply(false, r)">
                  <ReplyIcon />
                  回复
                </button>
                <button @click="reply(true, r)">
                  <Quote />
                  引用
                </button>
              </template>
              <template v-if="r.author.id === viewer?.id">
                <button v-if="!topic.locked_at" class="push" @click="reply(false, r, true)">
                  <SquarePen />
                  编辑
                </button>
                <button @click="remove(r)">
                  <Trash2 />
                  删除
                </button>
              </template>
            </div>
          </template>
        </article>
        <Pager
          v-if="replies"
          v-bind="replies"
          @go="(page) => router.push({ query: { page }, hash: '#replies' })"
        />
      </section>
      <div id="respond" class="panel respond">
        <div class="row" v-if="topic.locked_at">
          <Lock />
          主题已锁定
        </div>
        <template v-else-if="viewer">
          <div class="row">
            <h3>
              {{ edit ? '编辑回复' : quote ? '引用' : '回复' }}
              {{ edit ? '' : current?.author.name || topic.author.name }}
            </h3>
            <button v-if="edit || quote || current" class="round push" @click="reply()"
              ><X
            /></button>
          </div>
          <p v-if="quote" class="quoted">{{ current?.content || topic.text || '[图片]' }}</p>
          <Composer
            ref="input"
            :key="edit?.id || 0"
            kind="reply"
            :initial="edit?.content"
            :images="
              edit?.image_ids?.map((id) => ({
                id,
                url: '/api/bbs/replies/' + edit!.id + '/attachments/' + id
              }))
            "
            :draft-key="'reply.' + topic.id + '.' + (edit?.id || 0)"
            :save="send"
            placeholder="写下你的回复，支持 Markdown 和 @ 提及"
          />
        </template>
        <button v-else class="subtle" @click="requireLogin">登录后回复</button>
      </div>
    </template>
  </div>
</template>
