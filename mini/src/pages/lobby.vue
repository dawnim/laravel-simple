<script setup lang="ts">
  import Taro, { useDidHide, useDidShow } from '@tarojs/taro'
  import { lobbyOptions, useLobby } from '../../../resources/js/composables/lobby'
  import { bbs, colors, t, theme, usePage } from '../forum'
  import Avatar from '../components/Avatar.vue'

  usePage('聊天广场设置')
  const { profile, members, saving, error, toggle, load, resume, pause } = useLobby(bbs)
  useDidShow(resume)
  useDidHide(pause)
</script>
<template>
  <view class="screen pad" :class="theme" :style="colors">
    <view class="card lobby-options">
      <view v-for="(label, key) in lobbyOptions" :key="key" class="row item">
        <view class="grow">
          {{ t(label) }}
          <view v-if="key === 'lobby_mention_mute'" class="small muted">
            {{ t('包括回复我和引用我的消息') }}
          </view>
        </view>
        <switch
          :id="key"
          :checked="!!profile?.[key]"
          :disabled="!profile || saving"
          :color="colors['--brand']"
          @change="toggle(key)"
        />
      </view>
    </view>
    <view class="card">
      <view class="row name">
        {{ t('当前在线') }}
        <text v-if="members" class="tag">{{ members.total }}</text>
      </view>
      <button v-if="error" class="more brand" @tap="load()">{{ t('重新加载') }}</button>
      <view v-else-if="!members" class="empty">{{ t('正在加载…') }}</view>
      <template v-else>
        <view class="lobby-people">
          <button
            v-for="user in members.items"
            :key="user.unique_id"
            class="small"
            @tap="Taro.navigateTo({ url: '/pages/profile?user=' + user.unique_id })"
          >
            <Avatar :user="user" :size="44" />
            <view class="ellipsis">{{ user.name }}</view>
          </button>
        </view>
        <view v-if="members.total > members.per_page" class="row small brand">
          <button v-if="members.page > 1" @tap="load(members.page - 1)">{{ t('上一页') }}</button>
          <button
            v-if="members.page * members.per_page < members.total"
            class="push"
            @tap="load(members.page + 1)"
          >
            {{ t('下一页') }}
          </button>
        </view>
      </template>
    </view>
  </view>
</template>
<style>
  .lobby-options {
    padding-block: 2px;
  }
  .lobby-people {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(60px, 1fr));
    row-gap: 14px;
    padding-top: 16px;
  }
  .lobby-people button {
    min-width: 0;
    padding: 0 3px;
  }
  .lobby-people .avatar {
    margin: 0 auto 6px;
  }
  .lobby-people + .row {
    margin-top: 16px;
  }
</style>
