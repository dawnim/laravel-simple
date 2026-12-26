<script setup lang="ts">
  import { ref, onBeforeUnmount } from 'vue'
  import { Upload, Check } from 'lucide-vue-next'
  import { api, viewer, upload, notice, layout, openImages, type Profile } from './forum'
  import Avatar from './Avatar.vue'
  const profile = ref({ ...viewer.value! })
  const avatar = ref(viewer.value?.avatar || '')
  const chosenLayout = ref(layout.value)
  const avatarId = ref(0)
  const busy = ref(false)
  let blob = ''
  async function change(e: Event) {
    const target = e.target as HTMLInputElement
    const file = target.files?.[0]
    if (!file) return
    target.value = ''
    busy.value = true
    try {
      const [result] = await upload([file])
      if (blob) URL.revokeObjectURL(blob)
      avatarId.value = result.id
      avatar.value = result.name
      profile.value.avatar = blob = URL.createObjectURL(file)
    } finally {
      busy.value = false
    }
  }
  onBeforeUnmount(() => {
    if (blob) URL.revokeObjectURL(blob)
  })
  async function save() {
    const u = await api<Profile>('/me', 'PATCH', {
      name: profile.value.name,
      ...(avatarId.value ? { avatar_id: avatarId.value } : { avatar: avatar.value })
    })
    viewer.value = u
    layout.value = chosenLayout.value
    avatarId.value = 0
    avatar.value = profile.value.avatar = u.avatar
    localStorage.setItem('bbs.layout.' + u.id, layout.value)
    notice('资料已更新')
  }
</script>
<template>
  <section class="panel stack settings" v-if="viewer">
    <h2>个人设置</h2>
    <div class="row">
      <button @click="profile.avatar && openImages([profile.avatar])"><Avatar :user="profile" /></button>
      <input
        type="text"
        placeholder="头像地址 https://"
        v-model.trim="avatar"
        @input="
          (e) => {
            avatarId = 0
            profile.avatar = (e.target as HTMLInputElement).value
          }
        "
      />
      <button class="subtle" @click="($refs.file as HTMLInputElement).click()">
        <Upload />
        上传
      </button>
      <input type="file" accept="image/*" hidden ref="file" @change="change" />
    </div>
    <label>
      昵称
      <input v-model="profile.name" maxlength="40" />
    </label>
    <label>
      用户名
      <input :value="'@' + profile.username" disabled />
    </label>
    <label v-if="profile.unique_id">
      用户编号
      <input :value="profile.unique_id" readonly />
    </label>
    <label>图片排版</label>
    <div class="filters row">
      <button
        v-for="(name, key) in { auto: '自动', compact: '紧凑', square: '方形' }"
        :key="key"
        :class="{ active: chosenLayout === key }"
        @click="chosenLayout = key"
      >
        {{ name }}
      </button>
    </div>
    <small>自动模式在电脑上使用紧凑排版，在手机上使用方形排版。</small>
    <button class="primary" :disabled="busy" @click="save">
      <Check />
      保存设置
    </button>
  </section>
</template>
