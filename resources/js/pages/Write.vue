<script setup lang="ts">
  import { attachmentPath } from '../api/community'
  import { createSubmission } from '../api/submission'
  import { device, site } from '../platform'
  import { computed, ref, onMounted, onBeforeUnmount, watch, nextTick } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { ChevronLeft, LocateFixed, MapPin, NotebookPen, MessageSquareText } from 'lucide-vue-next'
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
  const locating = ref(false)
  const article = ref(route.query.mode === 'article' || saved?.article || false)
  const topic = ref<Topic>()
  const editor = ref<InstanceType<typeof Composer>>()
  const ready = ref(!edit && !!boards.value.length)
  const body = ref('')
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
    if (!boards.value.some((item) => item.id === board.value)) {
      board.value = boards.value.length === 1 ? boards.value[0].id : 0
    }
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
  async function locate() {
    locating.value = true
    try {
      const name = await device.app!.place()
      if (active) place.value = Array.from(name).slice(0, 80).join('')
    } catch {
      if (active) notice(t('无法获取位置，请手动填写'))
    } finally {
      locating.value = false
    }
  }
  function switchMode() {
    if (!article.value) body.value = editor.value!.convert()
    article.value = !article.value
  }
  async function publish(draft: Draft) {
    const data = {
      board_id: board.value,
      ...(article.value
        ? { content: draft.content, title: title.value.trim() }
        : { text: draft.content, image_ids: draft.ids, place: place.value?.trim() })
    }
    const item = await bbs.publish({ ...data, request_id: requestId(data) }, edit)
    useDiscussion(item.id).topic.value = item
    requestId.reset()
    localStorage.removeItem(key)
    for (const kind of ['article', 'moment'])
      localStorage.removeItem('bbs.draft.u' + viewer.value!.unique_id + '.' + base + '.' + kind)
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
  <section class="panel write stack" v-if="viewer && ready" :inert="editor?.sending">
    <div v-if="!mobile || !topic?.title" class="row">
      <button v-if="!mobile" class="round" :title="t('返回')" @click="router.back"
        ><ChevronLeft
      /></button>
      <h2 v-if="!mobile">{{ heading }}</h2>
      <button
        v-if="!topic?.title"
        class="push subtle"
        :disabled="locating || !!editor?.busy"
        @click="switchMode"
      >
        <MessageSquareText v-if="article" />
        <NotebookPen v-else />
        {{ article ? t('返回动态') : t('写长帖') }}
      </button>
    </div>
    <div v-if="boards.length" class="row filters">
      <small>{{ t('发布到') }}</small>
      <button
        v-for="b in boards"
        :key="b.id"
        :class="{ active: board === b.id }"
        @click="board = b.id"
      >
        <BoardIcon :icon="b.icon" />
        {{ boardName(b.name) }}
      </button>
    </div>
    <input
      v-if="article"
      class="title-input"
      v-model="title"
      maxlength="200"
      :placeholder="t('写一个标题')"
    />
    <div v-else class="row quiet place-field">
      <MapPin />
      <input
        :value="place ?? topic?.place"
        @input="place = ($event.target as HTMLInputElement).value"
        type="search"
        maxlength="80"
        :readonly="locating"
        :placeholder="t('公开地点（选填）')"
        :aria-label="t('公开地点（选填）')"
      />
      <button
        v-if="device.app && (!topic || topic.author.unique_id === viewer.unique_id)"
        class="accent"
        :disabled="locating"
        @click="locate"
      >
        <LocateFixed />{{ t(locating ? '定位中…' : '定位') }}
      </button>
    </div>
    <Composer
      ref="editor"
      :moderating="!!topic && topic.author.unique_id !== viewer.unique_id"
      :key="mode"
      :kind="mode"
      :draft-key="base + '.' + mode"
      :initial="article ? body : topic?.text"
      :images="
        topic?.image_ids?.map((id) => ({
          id,
          url: site + attachmentPath('/topics/' + edit, id)
        }))
      "
      :save="publish"
      :disabled="locating || !board || (article && !title.trim())"
      :placeholder="
        article ? t('开始写作，支持 Markdown、插图和 @ 提及') : t('分享当下的心情，也可以只发图片…')
      "
    />
    <small v-if="!boards.length">{{ t('暂无可发布的版块') }}</small>
    <small v-else>
      {{
        !board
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
  .place-field input {
    padding: 8px 0;
    border: none;
    box-shadow: none;
    font-size: 16px;
  }
  .place-field button {
    min-height: 38px;
    white-space: nowrap;
  }
</style>
