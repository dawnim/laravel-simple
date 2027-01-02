<script setup lang="ts">
  import { computed, ref } from 'vue'
  import Taro, { useDidShow, useRouter } from '@tarojs/taro'
  import type { Profile } from '../../../resources/js/types'
  import {
    auth,
    ban,
    bbs,
    colors,
    loadProfile,
    moderator,
    profileState,
    t,
    theme,
    token,
    unavailable,
    usePage,
    useRecent,
    viewer
  } from '../forum'
  import Avatar from '../components/Avatar.vue'
  import Feed from '../components/Feed.vue'
  import Glyph from '../components/Icon.vue'

  const user = useRouter().params.user || ''
  usePage(user ? '个人主页' : '我的')
  const member = useRecent<Profile>('user:' + user)
  const own = computed(() => !user || user === viewer.value?.unique_id)
  const profile = computed(() => (own.value ? viewer.value : member.value))
  const accounts = { score: '积分', balance: '余额' }
  const tabs = { posts: '我的主题', replies: '我的回复', saved: '我的收藏' }
  const tab = ref('posts')
  useDidShow(async () => {
    if (own.value) return
    try {
      member.value = await bbs.user(user)
    } catch (e) {
      if (unavailable(e)) member.value = undefined
      throw e
    }
  })
  async function banUser() {
    if (await ban(profile.value!)) await Taro.navigateBack()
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
            <view class="small muted">{{ t('用户编号') }} · {{ profile.unique_id }}</view>
          </view>
        </template>
        <view v-else-if="own && token" class="muted" @tap="loadProfile()">
          {{ t(profileState === 'failed' ? '重新加载' : '正在加载…') }}
        </view>
        <button v-else-if="own" id="sign-in" class="primary" @tap="auth">
          {{ t('登录青屿') }}
        </button>
        <button
          v-if="own"
          id="settings"
          class="round push"
          :aria-label="t('个人设置')"
          @tap="Taro.navigateTo({ url: '/pages/settings' })"
        >
          <Glyph name="settings" :size="20" />
        </button>
        <button
          v-else-if="profile"
          class="primary push"
          @tap="auth() && Taro.navigateTo({ url: '/pages/chat?to=' + profile.unique_id })"
        >
          {{ t('私信') }}
        </button>
      </view>
      <view v-if="own && !token" class="muted item">
        {{ t('记录生活里的小事，和有趣的人聊聊。') }}
      </view>
      <template v-if="own && profile">
        <view class="divider" />
        <view class="row gap">
          <button
            v-for="(label, key) in accounts"
            :key="key"
            class="row grow field"
            @tap="Taro.navigateTo({ url: '/pages/bills?account=' + key })"
          >
            <text class="small muted">{{ t(label) }}</text>
            <text class="name brand grow">{{ profile[key] }}</text>
            <Glyph name="right" :size="15" />
          </button>
        </view>
      </template>
      <view
        v-else-if="!own && profile && moderator && !profile.moderator"
        class="item danger"
        @tap="banUser"
      >
        {{ t('封禁用户') }}
      </view>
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
    <Feed :query="profile ? 'user_id=' + profile.unique_id : ''" :tab="tab" />
  </view>
</template>
