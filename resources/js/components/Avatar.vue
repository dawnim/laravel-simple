<script setup lang="ts">
  import { mediaURL } from '../platform'
  import { avatarInitial, avatarStyle } from '@dawnim/laravel-admin/media'
  import { avatarSeed, type Profile } from '../types'
  defineProps<{ user: Profile }>()
</script>
<template>
  <span
    class="avatar"
    :style="avatarStyle(avatarSeed(user))"
    role="img"
    :aria-label="user.name || user.username"
  >
    <img
      v-if="user.avatar"
      :key="user.avatar"
      :src="mediaURL(user.avatar)"
      alt=""
      @error="($event.target as HTMLImageElement).hidden = true"
    />
    <span>{{ avatarInitial(user.name || user.username) }}</span>
  </span>
</template>
<style scoped>
  .avatar {
    flex: none;
    display: inline-grid;
    place-items: center;
    font-weight: 600;
    line-height: 1;
    border-radius: 50%;
    overflow: hidden;
  }
  .avatar img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }
  .avatar img:not([hidden]) + span {
    display: none;
  }
</style>
