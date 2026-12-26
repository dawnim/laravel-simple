<script setup lang="ts">
  import { computed, ref, onMounted, watch, nextTick } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { ChevronLeft, NotebookPen, MessageSquareText } from 'lucide-vue-next'
  import BoardIcon from './BoardIcon.vue'
  import { boardVersion, topicChange } from './live'
  import { api, loadBoards, viewer, notice, type Board, type Topic } from './forum'
  import Composer, { type Draft } from './Composer.vue'
  const route = useRoute(),
    router = useRouter()
  const edit = Number(route.query.edit) || 0
  const base = 'topic.' + edit
  const key = 'bbs.write.' + viewer.value?.id + '.' + edit
  const saved = JSON.parse(localStorage.getItem(key) || 'null')
  const boards = ref<Board[]>([])
  const board = ref<number>(Number(route.query.board_id) || saved?.board || 0)
  const title = ref(saved?.title || '')
  const article = ref(route.query.mode === 'article' || saved?.article || false)
  const topic = ref<Topic>()
  const editor = ref<InstanceType<typeof Composer>>()
  const ready = ref(false)
  const body = ref('')
  const mode = computed(() => (article.value ? 'article' : 'moment'))
  async function refresh() {
    if (!viewer.value) return
    if (edit) {
      const item = await api<Topic>('/topics/' + edit + '?preview=1')
      if (item.author.id !== viewer.value.id || item.locked_at) {
        if (item.locked_at) notice('主题已锁定')
        return router.replace('/t/' + edit)
      }
      if (topic.value?.board_id !== item.board_id) board.value = item.board_id
      topic.value = item
      title.value = title.value || item.title || ''
      if (item.title) article.value = true
      body.value = item.content || ''
    }
    boards.value = await loadBoards()
    if (!boards.value.some((item) => item.id === board.value)) {
      board.value = boards.value.length === 1 ? boards.value[0].id : 0
    }
    ready.value = true
  }
  function unavailable(e: Error) {
    notice(e.message)
    router.replace('/')
  }
  onMounted(async () => {
    await refresh().catch(unavailable)
    await nextTick()
    if (route.query.mode === 'photos') editor.value?.openLibrary()
  })
  watch(boardVersion, () => refresh().catch(unavailable))
  watch(topicChange, (change) => {
    if (change?.id === edit) refresh().catch(unavailable)
  })
  watch([board, title, article], () =>
    localStorage.setItem(
      key,
      JSON.stringify({ board: board.value, title: title.value, article: article.value })
    )
  )
  function switchMode() {
    if (!article.value) body.value = editor.value!.convert()
    article.value = !article.value
  }
  async function publish(draft: Draft) {
    const data = {
      board_id: board.value,
      request_id: draft.request_id,
      ...(article.value
        ? { content: draft.content, title: title.value.trim() }
        : { text: draft.content, image_ids: draft.ids })
    }
    const item = await api<Topic>(edit ? '/topics/' + edit : '/topics', edit ? 'PATCH' : 'POST', data)
    localStorage.removeItem(key)
    for (const kind of ['article', 'moment'])
      localStorage.removeItem('bbs.draft.' + viewer.value!.id + '.' + base + '.' + kind)
    notice(edit ? '主题已更新' : '已发布')
    router.replace('/t/' + item.id)
  }
</script>
<template>
  <section class="panel write stack" v-if="viewer && ready">
    <div class="row">
      <button class="round" title="返回" @click="router.back"><ChevronLeft /></button>
      <h2>{{ edit ? '编辑' : '发布' }}{{ article ? '长帖' : '动态' }}</h2>
      <button v-if="!topic?.title" class="push subtle" @click="switchMode">
        <MessageSquareText v-if="article" />
        <NotebookPen v-else />
        {{ article ? '返回动态' : '写长帖' }}
      </button>
    </div>
    <div v-if="boards.length" class="row filters">
      <small>发布到</small>
      <button v-for="b in boards" :key="b.id" :class="{ active: board === b.id }" @click="board = b.id">
        <BoardIcon :icon="b.icon" />
        {{ b.name }}
      </button>
    </div>
    <input v-if="article" class="title-input" v-model="title" maxlength="200" placeholder="写一个标题" />
    <Composer
      ref="editor"
      :key="mode"
      :kind="mode"
      :draft-key="base + '.' + mode"
      :initial="article ? body : topic?.text"
      :images="topic?.image_ids?.map((id) => ({ id, url: '/api/bbs/topics/' + edit + '/attachments/' + id }))"
      :save="publish"
      :disabled="!board || (article && !title.trim())"
      :placeholder="article ? '开始写作，支持 Markdown、插图和 @ 提及' : '分享当下的心情，也可以只发图片…'"
    />
    <small v-if="!boards.length">暂无可发布的版块</small>
    <small v-else>
      {{ !board ? '请选择发布版块' : article && !title.trim() ? '请填写标题' : '草稿自动保存在此设备' }}
    </small>
  </section>
  <button v-else-if="!viewer" class="primary" @click="router.push('/')">返回广场</button>
</template>
