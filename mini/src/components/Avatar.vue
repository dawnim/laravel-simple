<script setup lang="ts">
  import { computed, ref } from 'vue'
  import { avatarSeed, type Profile } from '../../../resources/js/types'
  import { mediaURL } from '../forum'
  const props = defineProps<{ user: Profile; size?: number }>()
  const failed = ref('')
  const hue = computed(() => (avatarSeed(props.user) * 67 + 98) % 360)
  const sizePx = computed(() => (props.size || 36) + 'px')
</script>
<template>
  <view
    class="avatar"
    :style="{
      width: sizePx,
      height: sizePx,
      backgroundColor: 'hsl(' + hue + ',50%,89%)',
      color: 'hsl(' + hue + ',40%,32%)'
    }"
  >
    <image
      v-if="user.avatar && failed !== user.avatar"
      :src="mediaURL(user.avatar)"
      mode="aspectFill"
      :style="{ width: sizePx, height: sizePx }"
      @error="failed = user.avatar"
    />
    <text v-else>{{ Array.from(user.name || user.username)[0] }}</text>
  </view>
</template>
<style>
  .avatar {
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 600;
    overflow: hidden;
    flex-shrink: 0;
  }
</style>
