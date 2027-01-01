<script setup lang="ts">
  import { computed, reactive, ref, watch } from 'vue'
  import Taro, { useLoad, useRouter } from '@tarojs/taro'
  import { createSubmission } from '../../../resources/js/api/submission'
  import type { Board } from '../../../resources/js/types'
  import {
    bbs,
    colors,
    forgetTopic,
    notice,
    refreshUnread,
    site,
    t,
    theme,
    token,
    usePage,
    viewer
  } from '../forum'
  import Composer from '../components/Composer.vue'
  import Glyph from '../components/Icon.vue'

  usePage('发布主题')
  const params = useRouter().params
  const id = Number(params.id || 0)
  const boards = ref<Board[]>([])
  const existing = ref<number[]>([])
  const galleryIds = ref<Record<number, number>>()
  const board = computed(() => boards.value.find((item) => item.id === draft.board))
  const draft = reactive({
    board: Number(params.board || 0),
    article: false,
    title: '',
    place: '',
    content: '',
    ids: [] as number[]
  })
  const ready = ref(false)
  const uploading = ref(false)
  const writing = ref(false)
  const moderating = ref(false)
  const requestId = createSubmission()
  const key = computed(() => 'draft.' + site + '.u' + viewer.value?.unique_id + '.' + id)
  useLoad(() => {
    if (!token.value) Taro.redirectTo({ url: '/pages/account' })
  })
  watch(
    viewer,
    async (user) => {
      if (!user || ready.value) return
      boards.value = await bbs.boards()
      if (id) {
        const topic = await bbs.topic(id, true)
        draft.article = !!topic.title
        draft.board = topic.board_id
        draft.title = topic.title || ''
        draft.place = topic.place || ''
        draft.content = topic.content || topic.text
        existing.value = topic.image_ids
        galleryIds.value = topic.gallery_ids
        draft.ids = topic.title ? [] : [...existing.value]
        moderating.value = user.unique_id !== topic.author.unique_id
      }
      Object.assign(draft, Taro.getStorageSync(key.value) || {})
      if (!board.value) draft.board = boards.value[0]?.id
      ready.value = true
    },
    { immediate: true }
  )
  watch(draft, () => {
    if (ready.value && viewer.value) Taro.setStorageSync(key.value, { ...draft })
  })
  function switchType(article: boolean) {
    if (draft.article === article || uploading.value || writing.value) return
    if (article) {
      draft.content += draft.ids
        .map((id) => '\n![' + t('图片') + '](attachment:' + id + ')')
        .join('')
      draft.ids = []
    } else {
      const ids = new Set<number>()
      const content = draft.content
        .replace(/!\[[^\]]*\]\(attachment:(\d+)\)/g, (_, value) => {
          ids.add(Number(value))
          return ''
        })
        .trim()
      if (ids.size > 9 || Array.from(content).length > 512)
        return notice('动态最多 512 个字符和 9 张图片')
      draft.ids = [...ids]
      draft.content = content
    }
    draft.article = article
  }
  async function publish() {
    if (!board.value) return notice('请选择发布版块')
    if (draft.article && !draft.title.trim()) return notice('请填写标题')
    const data = {
      board_id: draft.board,
      ...(draft.article
        ? { title: draft.title.trim(), content: draft.content }
        : { text: draft.content, image_ids: draft.ids, place: draft.place.trim() })
    }
    writing.value = true
    try {
      const topic = await bbs.publish({ ...data, request_id: requestId(data) }, id)
      Taro.removeStorageSync(key.value)
      if (id) {
        forgetTopic(id)
        await Taro.navigateBack()
      } else {
        await Taro.redirectTo({ url: '/pages/topic?id=' + topic.id })
        await refreshUnread()
      }
      notice(id ? '主题已更新' : '已发布')
    } finally {
      writing.value = false
    }
  }
</script>
<template>
  <view class="screen pad publishing" :class="theme" :style="colors">
    <view v-if="ready" class="card column">
      <view class="row between">
        <view v-if="!id" class="tabs row grow">
          <view class="option" :class="{ active: !draft.article }" @tap="switchType(false)">
            {{ t('发布动态') }}
          </view>
          <view
            id="article"
            class="option"
            :class="{ active: draft.article }"
            @tap="switchType(true)"
          >
            {{ t('发布长帖') }}
          </view>
        </view>
        <text v-else class="name">{{ t('编辑') }}</text>
        <button
          id="publish"
          class="primary"
          :disabled="uploading || writing || (!draft.content.trim() && !draft.ids.length)"
          @tap="publish"
        >
          {{ t('发布') }}
        </button>
      </view>
      <Composer
        v-model="draft.content"
        v-model:ids="draft.ids"
        v-model:busy="uploading"
        :article="draft.article"
        :moderating="moderating"
        :base="id ? '/topics/' + id : ''"
        :existing="existing"
        :gallery-ids="galleryIds"
      >
        <view class="column draft-meta">
          <view class="row between small muted">
            <picker
              v-if="boards.length"
              :range="boards"
              :value="boards.indexOf(board!)"
              range-key="name"
              @change="draft.board = boards[Number($event.detail.value)].id"
            >
              <view class="row">
                {{ t('发布到') }}
                <text class="brand name">{{ board && t(board.name) }}</text>
                <Glyph name="down" :size="16" />
              </view>
            </picker>
            <text v-else>{{ t('暂无可发布的版块') }}</text>
            <text class="ellipsis">{{ t('草稿自动保存在此设备') }}</text>
          </view>
          <input
            v-if="draft.article"
            id="title"
            v-model="draft.title"
            class="post-title"
            :placeholder="t('写一个标题')"
            :maxlength="200"
          />
          <input
            v-else
            v-model="draft.place"
            class="field"
            :placeholder="t('公开地点（选填）')"
            :maxlength="80"
          />
        </view>
      </Composer>
    </view>
  </view>
</template>
<style>
  .composer > .draft-meta {
    margin-bottom: 12px;
  }
  .draft-media .draft-meta {
    margin-top: 12px;
    padding-top: 12px;
    border-top: 1px solid var(--line);
  }
  .publishing.screen {
    height: 100vh;
    padding-bottom: 0;
  }
  .publishing > .card {
    height: 100%;
    margin-bottom: 0;
    padding-bottom: 0;
  }
</style>
