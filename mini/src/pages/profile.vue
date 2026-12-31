<script setup lang="ts">
  import { computed, ref } from 'vue'
  import Taro, { useDidShow, useRouter } from '@tarojs/taro'
  import type { Profile } from '../../../resources/js/types'
  import { api, auth, bbs, colors, notice, t, theme, usePage, viewer } from '../forum'
  import Avatar from '../components/Avatar.vue'
  import Feed from '../components/Feed.vue'
  import Glyph from '../components/Icon.vue'
  import Navigation from '../components/Navigation.vue'

  const user = Number(useRouter().params.user || 0)
  usePage(user ? '个人主页' : '我的')
  const member = ref<Profile>()
  const own = computed(() => !user || user === viewer.value?.id)
  const profile = computed(() => (own.value ? viewer.value : member.value))
  const tabs = { posts: '我的主题', replies: '我的回复', saved: '我的收藏' }
  const tab = ref('posts')
  useDidShow(async () => {
    if (!own.value) member.value = await bbs.user(user)
  })
  async function ban() {
    if (
      !(
        await Taro.showModal({
          title: t('封禁用户'),
          content: t('确认封禁 {name}？该账号将立即退出，无法再次登录。', {
            name: profile.value!.name
          })
        })
      ).confirm
    )
      return
    await api('/users/' + user + '/ban', 'POST')
    await Taro.navigateBack()
    notice('账号已封禁')
  }
</script>
<template>
  <view class="screen pad has-nav" :class="theme" :style="colors">
    <view class="card">
      <view class="row gap">
        <template v-if="profile">
          <Avatar :user="profile" :size="56" />
          <view class="grow">
            <view class="title ellipsis">{{ profile.name }}</view>
            <view class="row small muted">
              <text class="ellipsis">@{{ profile.username }}</text>
              <view v-if="profile.login_region" class="row">
                <Glyph name="location" :size="14" />
                <text class="ellipsis">{{ profile.login_region }}</text>
              </view>
            </view>
          </view>
        </template>
        <button v-else-if="own" id="sign-in" class="primary" @tap="auth">
          {{ t('登录青屿') }}
        </button>
        <view
          v-if="own"
          id="settings"
          class="round push"
          @tap="Taro.navigateTo({ url: '/pages/settings' })"
        >
          <Glyph name="settings" :size="20" />
        </view>
        <button
          v-else
          class="primary push"
          @tap="auth() && Taro.navigateTo({ url: '/pages/chat?to=' + user })"
        >
          {{ t('私信') }}
        </button>
      </view>
      <view v-if="own && !profile" class="muted item">
        {{ t('记录生活里的小事，和有趣的人聊聊。') }}
      </view>
      <template v-if="profile">
        <view class="divider" />
        <view class="row between small muted">
          <text>{{ t('用户编号') }} · {{ profile.unique_id }}</text>
          <text v-if="own" class="brand" @tap="Taro.navigateTo({ url: '/pages/settings' })">
            {{ t('可用积分') }} · {{ profile.balance || 0 }}
          </text>
          <text v-else-if="viewer?.moderator && !profile.moderator" class="danger" @tap="ban">
            {{ t('封禁用户') }}
          </text>
        </view>
      </template>
    </view>
    <view v-if="own && profile" class="tabs row" style="margin-bottom: 12px">
      <view
        v-for="(name, id) in tabs"
        :key="id"
        class="option"
        :class="{ active: tab === id }"
        @tap="tab = id"
      >
        {{ t(name) }}
      </view>
    </view>
    <Feed :query="profile ? 'user_id=' + profile.id : ''" :tab="tab" />
    <Navigation v-if="!user" current="profile" />
  </view>
</template>
