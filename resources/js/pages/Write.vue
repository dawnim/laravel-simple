<script setup lang="ts">
  import { attachmentPath } from '../api/community'
  import { createSubmission } from '../api/submission'
  import { site } from '../platform'
  import { computed, ref, onMounted, onBeforeUnmount, watch, nextTick } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import {
    ChevronDown,
    ChevronLeft,
    LocateFixed,
    MapPin,
    NotebookPen,
    MessageSquareText
  } from 'lucide-vue-next'
  import BoardIcon from '../components/BoardIcon.vue'
  import { boardVersion, topicChange } from '../live'
  import { t } from '../i18n'
  import { boardName, mobile, moderator, notice } from '../forum'
  import { viewer } from '../session'
  import { boards, useDiscussion } from '../composables/pages'
  import { unavailable } from '../composables/list'
  import { type Topic } from '../types'
  import { bbs } from '../api/request'
  import Composer, { type Draft } from '../components/Composer.vue'
  import NearbyPlaces from '../components/NearbyPlaces.vue'
  import PageBar from '../components/PageBar.vue'
  const requestId = createSubmission()
  const route = useRoute(),
    router = useRouter()
  const edit = Number(route.query.edit) || 0
  const base = 'topic.' + edit
  const key = 'bbs.write.u' + viewer.value?.unique_id + '.' + edit
  const saved = JSON.parse(localStorage.getItem(key) || 'null')
  const board = ref<number>(Number(route.query.board_id) || saved?.board || 0)
  const title = ref(saved?.title || '')
  const place = ref<string | undefined>(saved?.place)
  const picking = ref(false)
  const article = ref(route.query.mode ? route.query.mode === 'article' : !!saved?.article)
  const topic = ref<Topic>()
  const editor = ref<InstanceType<typeof Composer>>()
  const ready = ref(!edit && !!boards.value.length)
  const body = ref('')
  const moderating = computed(
    () => !!topic.value && topic.value.author.unique_id !== viewer.value?.unique_id
  )
  const selected = computed(() =>
    boards.value.length === 1 ? boards.value[0] : boards.value.find((b) => b.id === board.value)
  )
  const mode = computed(() => (article.value ? 'article' : 'moment'))
  const heading = computed(() =>
    t(article.value ? (edit ? '编辑长帖' : '发布长帖') : edit ? '编辑动态' : '发布动态')
  )
  let active = true
  onBeforeUnmount(() => (active = false))
  async function refresh() {
    if (!viewer.value) return
    if (edit) {
      const item = await bbs.topic(edit, true)
      if (!active) return
      if (
        !moderator.value &&
        (item.author.unique_id !== viewer.value.unique_id || item.locked_at)
      ) {
        if (item.locked_at) notice(t('主题已锁定'))
        return router.replace('/t/' + edit)
      }
      if (topic.value?.board_id !== item.board_id) board.value = item.board_id
      topic.value = item
      title.value = title.value || item.title || ''
      if (item.title) article.value = true
      body.value = item.content || ''
    }
    const list = await bbs.boards()
    if (!active) return
    boards.value = list
    ready.value = true
  }
  function failed(e: Error) {
    if (!active) return
    notice(e.message)
    if (!ready.value || unavailable(e)) router.replace('/')
  }
  onMounted(async () => {
    const loading = refresh().catch(failed)
    if (!ready.value) await loading
    await nextTick()
    if (route.query.mode === 'photos') editor.value?.openLibrary()
  })
  watch(boardVersion, () => refresh().catch(failed))
  watch(topicChange, (change) => {
    if (change?.id === edit) refresh().catch(failed)
  })
  watch([board, title, article, place], ([board, title, article, place]) =>
    localStorage.setItem(key, JSON.stringify({ board, title, article, place }))
  )
  function switchMode() {
    if (!article.value) body.value = editor.value!.convert()
    article.value = !article.value
  }
  async function publish(draft: Draft) {
    const data = {
      board_id: selected.value!.id,
      ...(article.value
        ? { content: draft.content, title: title.value.trim() }
        : { text: draft.content, image_ids: draft.ids, place: place.value?.trim() })
    }
    const item = await bbs.publish({ ...data, request_id: requestId(data) }, edit)
    useDiscussion(item.id).topic.value = item
    requestId.reset()
    // 编辑器会清理本次提交的正文。保留另一种发布方式的独立草稿。
    const other = article.value ? 'moment' : 'article'
    const remaining = localStorage.getItem(`bbs.draft.u${viewer.value!.unique_id}.${base}.${other}`)
    if (!edit && (remaining || (!article.value && title.value))) {
      const saved = article.value ? { place: place.value } : { article: true, title: title.value }
      localStorage.setItem(key, JSON.stringify({ board: board.value, ...saved }))
    } else localStorage.removeItem(key)
    notice(edit ? t('主题已更新') : t('已发布'))
    router.replace('/t/' + item.id)
  }
</script>
<template>
  <PageBar v-if="mobile" :fallback="edit ? '/t/' + edit : '/'">
    {{ heading }}
    <template #actions>
      <button class="primary" :disabled="!editor?.canSend" @click="editor?.send()">
        {{ t(editor?.busy ? '上传中…' : '发布') }}
      </button>
    </template>
  </PageBar>
  <section
    class="panel write stack"
    :class="{ article }"
    v-if="viewer && ready"
    :inert="editor?.sending"
  >
    <div class="row write-bar">
      <div v-if="!mobile" class="row write-heading">
        <button class="round" :title="t('返回')" @click="router.back">
          <ChevronLeft />
        </button>
        <h2>{{ heading }}</h2>
      </div>
      <div v-if="boards.length" class="row write-board">
        <small>{{ t('发布到') }}</small>
        <div class="row destination">
          <BoardIcon v-if="selected" :icon="selected.icon" />
          <span>{{ selected ? boardName(selected.name) : t('选择版块') }}</span>
          <template v-if="boards.length > 1">
            <ChevronDown />
            <select v-model="board" :aria-label="t('请选择发布版块')">
              <option disabled :value="0">{{ t('选择版块') }}</option>
              <option v-for="b in boards" :key="b.id" :value="b.id">{{ boardName(b.name) }}</option>
            </select>
          </template>
        </div>
      </div>
      <button
        v-if="!topic?.title"
        class="push accent switch-kind"
        :disabled="!!editor?.busy"
        @click="switchMode"
      >
        <MessageSquareText v-if="article" />
        <NotebookPen v-else />
        {{ article ? t('返回动态') : t('写长帖') }}
      </button>
    </div>
    <input
      v-if="article"
      class="title-input"
      v-model="title"
      maxlength="200"
      :placeholder="t('写一个标题')"
    />
    <Composer
      ref="editor"
      :moderating="moderating"
      :key="mode"
      :kind="mode"
      :draft-key="base + '.' + mode"
      :initial="article ? body : topic?.text"
      :gallery-ids="topic?.gallery_ids"
      :images="
        topic?.image_ids?.map((id) => ({
          id,
          url: site + attachmentPath('/topics/' + edit, id)
        }))
      "
      :save="publish"
      :disabled="!selected || (article && !title.trim())"
      :placeholder="
        article ? t('开始写作，支持 Markdown、插图和 @ 提及') : t('分享当下的心情，也可以只发图片…')
      "
    />
    <div v-if="!article" class="place-field">
      <div class="row">
        <MapPin class="quiet" />
        <input
          :value="place ?? topic?.place"
          @input="place = ($event.target as HTMLInputElement).value"
          type="search"
          maxlength="80"
          :placeholder="t('公开地点（选填）')"
          :aria-label="t('公开地点（选填）')"
        />
        <button
          v-if="!moderating"
          class="accent"
          @click="
            () => {
              editor?.dismiss()
              picking = true
            }
          "
        >
          <LocateFixed />{{ t('定位') }}
        </button>
      </div>
      <small v-if="!moderating">
        {{ t('定位时会向 Photon 发送大致位置') }}
      </small>
      <NearbyPlaces v-if="picking" @select="place = $event" @close="picking = false" />
    </div>
    <small class="write-note">
      {{
        !boards.length
          ? t('暂无可发布的版块')
          : !selected
            ? t('请选择发布版块')
            : article && !title.trim()
              ? t('请填写标题')
              : t('草稿自动保存在此设备')
      }}
    </small>
  </section>
  <button v-else-if="!viewer" class="primary" @click="router.push('/')">{{ t('返回广场') }}</button>
  <section
    v-else
    class="panel write stack skeleton"
    :class="{ article }"
    role="status"
    :aria-label="t('正在加载…')"
  >
    <i /><i /><i class="draft-placeholder" /><i />
  </section>
</template>
<style scoped>
  .write-bar {
    gap: 8px;
    border-bottom: 1px solid var(--line);
    padding-bottom: 10px;
  }
  .write-board {
    min-width: 0;
  }
  .write:not(.article) .write-bar {
    display: contents;
  }
  .write:not(.article) .write-board {
    order: 1;
    justify-content: space-between;
    border-top: 1px solid var(--line);
    padding-top: 14px;
  }
  .write:not(.article) .write-board small {
    font-size: 15px;
    color: var(--text);
  }
  .place-field {
    order: 2;
  }
  .write:not(.article) .switch-kind {
    order: 3;
    margin: 0;
    align-self: flex-start;
    color: var(--secondary);
  }
  .write-note {
    order: 4;
  }
  .write-bar :is(h2, small, button) {
    flex: none;
  }
  .write-bar h2 {
    margin-right: 12px;
  }
  .destination {
    position: relative;
    min-width: 0;
    gap: 5px;
    padding: 5px 10px;
    border-radius: 9px;
    color: var(--accent);
    background: var(--wash);
    font-size: 14px;
    font-weight: 550;
  }
  .destination span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .destination :deep(svg) {
    flex: none;
    width: 16px;
    height: 16px;
  }
  .destination select {
    position: absolute;
    inset: 0;
    width: 100%;
    opacity: 0;
    cursor: pointer;
    font-size: 16px;
  }
  .destination:focus-within {
    outline: 2px solid var(--accent);
  }
  .write :deep(.composer.moment) {
    border: 0;
    box-shadow: none;
  }
  .write :deep(.moment textarea),
  .write :deep(.moment .preview) {
    padding: 6px 0;
    font-size: 16px;
  }
  .write :deep(.moment .compose-tools) {
    padding-inline: 0;
  }
  .write button.accent {
    min-height: 38px;
    white-space: nowrap;
  }
  .place-field {
    padding-block: 5px 8px;
    border-block: 1px solid var(--line);
  }
  .place-field input {
    padding: 8px 0;
    border: none;
    box-shadow: none;
    font-size: 16px;
  }
  .place-field small {
    display: block;
    margin-left: 28px;
    font-size: 12px;
  }
  @media (max-width: 720px) {
    .write {
      padding-top: 10px;
    }
  }
</style>
