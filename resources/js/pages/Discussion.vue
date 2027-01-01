<script setup lang="ts">
  import { attachmentPath } from '../api/community'
  import { createSubmission } from '../api/submission'
  import { site } from '../platform'
  import { nextTick, ref, onBeforeUnmount, onMounted, watch, watchEffect } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { editorLocale as locale, t } from '../i18n'
  import {
    Ban,
    ChevronDown,
    ChevronLeft,
    Smile,
    ArrowDownUp,
    Trash2,
    Quote,
    Reply as ReplyIcon,
    SquarePen,
    X,
    Lock
  } from 'lucide-vue-next'
  import { ImageGallery } from '@dawnim/laravel-admin/media'
  import { api, bbs } from '../api/request'
  import {
    boardName,
    mobile,
    moderator,
    ban,
    confirmAction,
    initialPage,
    notice,
    markNotice,
    time,
    galleryMode,
    imageURLs,
    openImages
  } from '../forum'
  import { viewer, requireLogin } from '../session'
  import { useDiscussion } from '../composables/pages'
  import { unavailable } from '../composables/list'
  import { type Topic, type Reply, type Page } from '../types'
  import Avatar from '../components/Avatar.vue'
  import ContentSkeleton from '../components/ContentSkeleton.vue'
  import Post from '../components/Post.vue'
  import BoardIcon from '../components/BoardIcon.vue'
  import { boardVersion, topicChange } from '../live'
  import Body from '../components/Body.vue'
  import Pager from '../components/Pager.vue'
  import Composer, { type Draft } from '../components/Composer.vue'
  import PageBar from '../components/PageBar.vue'
  const requestId = createSubmission()
  const route = useRoute(),
    router = useRouter()
  const topicId = Number(route.params.id)
  const { topic, replies, order, own } = useDiscussion(topicId)
  if (route.hash.startsWith('#r-')) own.value = false
  if (replies.value?.page !== (Number(route.query.page) || 1)) replies.value = undefined
  const syncing = ref(false),
    failed = ref('')
  const current = ref<Reply>(),
    edit = ref<Reply>(),
    quote = ref(false)
  const input = ref<InstanceType<typeof Composer>>()
  const writing = ref(false)
  let seq = 0,
    revision = 0
  async function load(page = 1, target = 0, ready?: Page<Reply>): Promise<void> {
    if (topicId !== Number(route.params.id)) return
    const request = ++seq
    const params = new URLSearchParams({ order: order.value, page: String(page) })
    if (own.value) params.set('author_only', '1')
    if (target) params.set('around_id', String(target))
    try {
      const result =
        ready && (!target || ready.items.some((r) => r.id === target && !r.deleted_at))
          ? ready
          : await bbs.replies(topicId, params.toString())
      if (request !== seq) return
      replies.value = result
      // 筛选会回到首页，定位引用则可能跨页。地址栏和分页器始终使用同一页码。
      if (result.page !== (Number(route.query.page) || 1))
        await router.replace({
          query: { ...route.query, page: result.page > 1 ? result.page : undefined },
          hash: target ? '#r-' + target : '#replies'
        })
    } catch (error) {
      if (request !== seq) return
      if (!target || (error as Error).name !== 'NotFoundError') throw error
      notice(t('该回复已不可见'))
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
    const version = ++revision
    try {
      const page = initial ? initialPage<{ topic: Topic; replies: Page<Reply> }>() : undefined
      if (page) {
        topic.value = page.topic
        const post = topic.value
        syncing.value = true
        api<Pick<Topic, 'liked' | 'favorited' | 'view_count'>>(
          '/topics/' + topicId + '/views',
          'POST'
        )
          .then((state) => Object.assign(post, state))
          .catch((e) => {
            if (version !== revision) return
            if (!unavailable(e)) return notice(e.message)
            topic.value = undefined
            failed.value = e.message
          })
          .finally(() => (syncing.value = false))
      } else {
        const item = await bbs.topic(topicId, !initial)
        if (version !== revision) return
        topic.value = item
      }
      failed.value = ''
      await load(
        replies.value?.page || Number(route.query.page) || 1,
        initial ? Number(route.hash.slice(3)) : 0,
        page?.replies
      )
      if (version !== revision) return
      if (initial && route.query.notice)
        markNotice(Number(route.query.notice)).catch((e) => notice(e.message))
      if (
        current.value &&
        !replies.value?.items.some((r) => r.id === current.value?.id && !r.deleted_at)
      ) {
        current.value = undefined
        quote.value = false
      }
    } catch (e) {
      if (version !== revision) return
      if (unavailable(e)) topic.value = replies.value = undefined
      if (!topic.value || !replies.value) failed.value = (e as Error).message
    }
  }
  onMounted(() => refresh(!route.meta.viewed))
  onBeforeUnmount(() => {
    revision++
    seq++
    // 登录状态变化会重建当前页，同一次访问只计一次阅读。
    if (topic.value?.id === Number(route.params.id)) route.meta.viewed = true
  })
  watchEffect(() => {
    const post = topic.value
    if (!post && !failed.value) return
    let title = post?.page_title || t('内容不可见')
    if (post && !post.title && !post.text) {
      const n = post.image_ids.length
      title = t(n === 1 ? ':name分享了 1 张照片' : ':name分享了 :n 张照片', {
        name: post.author.name,
        n
      })
    }
    document.title = title + ' · ' + t('青屿社区')
  })
  watch(
    [() => route.query.page, () => route.hash, () => route.query.notice],
    ([value, hash, id], [previous, oldHash, oldNotice]) => {
      if (!topic.value || topicId !== Number(route.params.id)) return
      if (id && id !== oldNotice) markNotice(Number(id)).catch((e) => notice(e.message))
      const page = Number(value) || 1
      // 跨页定位会自己同步页码，避免重复拉取同一条回复。
      if (
        hash.startsWith('#r-') &&
        (hash !== oldHash || id !== oldNotice) &&
        (value === previous || page !== replies.value?.page)
      )
        return locate(Number(hash.slice(3)))
      if (page !== replies.value?.page) return load(page)
      seq++ // 翻页请求完成前后退，保留当前页。
    }
  )
  watch(boardVersion, () => refresh())
  watch(topicChange, (change) => {
    if (change?.id !== topicId) return
    if (change.removed) topic.value = replies.value = undefined
    else refresh()
  })
  async function locate(id?: number) {
    if (id) {
      own.value = false
      await load(1, id)
    } else scrollTo({ top: 0, behavior: 'smooth' })
  }
  async function expand(withEmoji = false) {
    writing.value = true
    await nextTick()
    if (!mobile.value) document.getElementById('respond')?.scrollIntoView({ block: 'center' })
    input.value?.focus(withEmoji)
  }
  function collapse() {
    input.value?.dismiss()
    writing.value = false
  }
  function reply(quoted = false, row?: Reply, editing = false) {
    if (!requireLogin() || (topic.value?.locked_at && !moderator.value)) return
    current.value = editing ? undefined : row
    quote.value = quoted
    edit.value = editing ? row : undefined
    return expand()
  }
  async function send({ ids, content }: Draft) {
    const data = {
      content,
      image_ids: ids,
      reply_to_id: edit.value?.reply_to_id || current.value?.id,
      is_quote: edit.value?.is_quote ?? quote.value
    }
    const editing = edit.value
    const item = await bbs.reply(topicId, { ...data, request_id: requestId(data) }, editing?.id)
    requestId.reset()
    if (!input.value || !topic.value) return
    if (!editing) topic.value.reply_count++
    // 回复成功即收起键盘，定位失败也不会留下一份待重发的草稿。
    locate(item.id).catch((e) => notice(e.message))
  }
  function sent() {
    writing.value = false
    current.value = edit.value = undefined
    quote.value = false
  }
  async function remove(row: Reply) {
    if (!(await confirmAction(t('确定删除这条回复吗？')))) return
    await bbs.removeReply(row.id)
    topic.value!.reply_count--
    await load(replies.value!.page)
  }
</script>
<template>
  <div class="stack reading">
    <PageBar v-if="mobile && !topic">{{ failed ? t('内容不可见') : '' }}</PageBar>
    <div v-else-if="!mobile" class="row crumb">
      <RouterLink to="/">
        <ChevronLeft />
        {{ t('广场') }}
      </RouterLink>
      <span v-if="topic">/</span>
      <RouterLink v-if="topic" :to="{ path: '/', query: { board_id: topic.board_id } }">
        <BoardIcon :icon="topic.board_icon" />
        {{ boardName(topic.board_name) }}
      </RouterLink>
    </div>
    <div v-if="!topic && failed" class="panel empty">{{ t(failed) }}</div>
    <ContentSkeleton v-else-if="!topic" class="panel" />
    <template v-if="topic">
      <Post :topic="topic" detail :syncing="syncing" @reply="(q) => reply(q)" />
      <section class="panel" id="replies">
        <div class="row tabs">
          <h3>{{ t('回复 · :n', { n: topic.reply_count }) }}</h3>
          <button
            class="push"
            :class="{ accent: own }"
            :aria-pressed="own"
            @click="
              () => {
                own = !own
                load()
              }
            "
          >
            {{ t('只看楼主') }}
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
            {{ t(order === 'asc' ? '正序' : '倒序') }}
          </button>
        </div>
        <div v-if="!replies && failed" class="empty">
          {{ t(failed) }}
          <button class="accent" @click="refresh()">{{ t('重试') }}</button>
        </div>
        <ContentSkeleton v-else-if="!replies" :count="2" compact />
        <div v-else-if="!replies.items?.length" class="empty">
          {{ t(own ? '楼主还没有回复' : '还没有回复') }}
        </div>
        <article class="reply" v-for="(r, i) in replies?.items" :key="r.id" :id="'r-' + r.id">
          <small v-if="r.deleted_at">{{ t('此回复已删除') }}</small>
          <template v-else>
            <div class="row byline">
              <RouterLink :to="'/u/' + r.author.unique_id" class="author row">
                <Avatar :user="r.author" />
                <span class="author-name">{{ r.author.name }}</span>
              </RouterLink>
              <span class="badge" v-if="topic.author.unique_id === r.author.unique_id">{{
                t('楼主')
              }}</span>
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
              <template v-if="r.quote.name">
                {{ t(r.is_quote ? '引用 {name}' : '回复 {name}', { name: r.quote.name }) }}
                <template v-if="r.is_quote">{{ r.quote.content || t('[图片]') }}</template>
              </template>
              <template v-else>{{ t('原内容已不可见') }}</template>
            </button>
            <Body
              markdown
              :text="r.content"
              :mentions="r.mentions || {}"
              :attachmentURL="(id) => site + attachmentPath('/replies/' + r.id, id)"
            />
            <ImageGallery
              :locale="locale"
              :images="imageURLs('replies', r).map((p) => p + '?thumb=1')"
              :mode="galleryMode"
              @select="openImages(imageURLs('replies', r), $event)"
            />
            <div class="row actions">
              <template v-if="!topic.locked_at">
                <button @click="reply(false, r)">
                  <ReplyIcon />
                  {{ t('回复') }}
                </button>
                <button @click="reply(true, r)">
                  <Quote />
                  {{ t('引用') }}
                </button>
              </template>
              <template v-if="moderator || r.author.unique_id === viewer?.unique_id">
                <button
                  v-if="moderator || !topic.locked_at"
                  class="push"
                  @click="reply(false, r, true)"
                >
                  <SquarePen />
                  {{ t('编辑') }}
                </button>
                <button @click="remove(r)">
                  <Trash2 />
                  {{ t('删除') }}
                </button>
                <button
                  v-if="
                    moderator && !r.author.moderator && r.author.unique_id !== viewer?.unique_id
                  "
                  :title="t('封禁用户')"
                  :aria-label="t('封禁用户')"
                  @click="ban(r.author)"
                >
                  <Ban />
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
      <div id="respond" class="panel respond" :class="{ writing: mobile && writing }">
        <div class="row reply-status" v-if="topic.locked_at && !(moderator && edit)">
          <Lock />
          {{ t('主题已锁定') }}
        </div>
        <template v-else-if="viewer">
          <div v-if="mobile && !writing" class="reply-prompt">
            <button @click="expand()">{{ input?.summary || t('说点什么吧…') }}</button>
            <button class="round" :aria-label="t('表情')" @click.stop="expand(true)"
              ><Smile
            /></button>
          </div>
          <div v-if="mobile && writing" class="reply-shade" aria-hidden="true" @click="collapse" />
          <div v-show="!mobile || writing" class="reply-box" @keydown.esc="mobile && collapse()">
            <div class="row">
              <h3>
                {{
                  edit
                    ? t('编辑回复')
                    : t(quote ? '引用 {name}' : '回复 {name}', {
                        name: current?.author.name || topic.author.name
                      })
                }}
              </h3>
              <button
                v-if="edit || quote || current"
                class="round"
                :aria-label="t('取消')"
                @click="reply()"
              >
                <X />
              </button>
              <button
                v-if="mobile"
                class="round reply-collapse push"
                :aria-label="t('收起回复')"
                @click="collapse"
              >
                <ChevronDown />
              </button>
            </div>
            <p v-if="quote" class="quoted">
              {{ (current ? current.content : topic.text) || t('[图片]') }}
            </p>
            <Composer
              ref="input"
              :key="edit?.id || 0"
              kind="reply"
              :initial="edit?.content"
              :moderating="!!edit && edit.author.unique_id !== viewer.unique_id"
              :images="
                edit?.image_ids?.map((id) => ({
                  id,
                  inline: edit!.inline_ids?.includes(id),
                  url: site + attachmentPath('/replies/' + edit!.id, id)
                }))
              "
              :draft-key="'reply.' + topic.id + '.' + (edit?.id || 0)"
              :save="send"
              @sent="sent"
              :placeholder="t('写下你的回复，支持 Markdown 和 @ 提及')"
            />
          </div>
        </template>
        <button v-else class="subtle" @click="requireLogin">{{ t('登录后回复') }}</button>
      </div>
    </template>
  </div>
</template>
