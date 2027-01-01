<script setup lang="ts">
  import { attachmentPath } from '../api/community'
  import { site } from '../platform'
  import { ref, watchEffect, onMounted, onBeforeUnmount } from 'vue'
  import { useRoute } from 'vue-router'
  import { ChevronLeft, Megaphone } from 'lucide-vue-next'
  import { usePage } from '../composables/pages'
  import { unavailable } from '../composables/list'
  import { api } from '../api/request'
  import { initialPage, mobile, time } from '../forum'
  import { type Announcement } from '../types'
  import { t } from '../i18n'
  import Body from '../components/Body.vue'
  import ContentSkeleton from '../components/ContentSkeleton.vue'
  import PageBar from '../components/PageBar.vue'

  const route = useRoute()
  const initial = initialPage<{ announcement: Announcement }>()
  const announcement = usePage(route.path, () => ref(initial?.announcement))
  const error = ref('')
  let active = true
  onBeforeUnmount(() => (active = false))
  onMounted(async () => {
    if (initial) return
    try {
      const item = await api<Announcement>('/announcements/' + route.params.id)
      if (active) announcement.value = item
    } catch (e) {
      if (active && unavailable(e)) announcement.value = undefined
      error.value = t((e as Error).message)
    }
  })
  watchEffect(() => {
    document.title = (announcement.value?.title || t('社区公告')) + ' · ' + t('青屿社区')
  })
</script>
<template>
  <div class="reading stack">
    <PageBar v-if="mobile" fallback="/messages/announcements">{{ t('社区公告') }}</PageBar>
    <div v-else class="row crumb">
      <RouterLink class="row" to="/messages/announcements">
        <ChevronLeft />{{ t('社区公告') }}
      </RouterLink>
    </div>
    <article v-if="announcement" class="panel story detail">
      <header class="row byline">
        <Megaphone class="accent" />
        {{ t('青屿社区') }}
        <time>{{ time(announcement.starts_at || announcement.created_at) }}</time>
      </header>
      <div class="story-body">
        <h1>{{ announcement.title }}</h1>
        <Body
          markdown
          :text="announcement.content"
          :attachmentURL="(id) => site + attachmentPath('/announcements/' + announcement!.id, id)"
        />
      </div>
    </article>
    <p v-else-if="error" class="panel empty">{{ error }}</p>
    <ContentSkeleton v-else class="panel" />
  </div>
</template>
