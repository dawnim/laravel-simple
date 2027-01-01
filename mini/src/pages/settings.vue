<script setup lang="ts">
  import { ref, watch } from 'vue'
  import Taro from '@tarojs/taro'
  import {
    billReasons,
    type Attachment,
    type Bills,
    type Profile
  } from '../../../resources/js/types'
  import palettes from '../../../resources/js/palettes.json'
  import {
    bbs,
    colors,
    download,
    layout,
    locale,
    mode,
    notice,
    palette,
    photos,
    setSession,
    t,
    theme,
    time,
    unavailable,
    usePage,
    useRecent,
    viewer
  } from '../forum'
  import Avatar from '../components/Avatar.vue'
  import Library from '../components/Library.vue'
  import SiteFooter from '../components/SiteFooter.vue'
  import Glyph from '../components/Icon.vue'

  usePage('个人设置')
  const modes = { auto: '跟随系统', light: '亮色', dark: '暗色' }
  const layouts = { auto: '自动', compact: '紧凑', square: '方形' }
  const bills = useRecent<Bills>('bills')
  const person = ref<Profile>()
  const library = ref<InstanceType<typeof Library>>()
  const avatarId = ref(0)
  const selectedLayout = ref(layout.value)
  const busy = ref(false)
  const editingAvatar = ref(false)
  let request = 0
  async function load(page = bills.value?.page || 1) {
    const id = ++request
    try {
      const data = await bbs.bills(page)
      if (id === request) bills.value = data
    } catch (e) {
      if (id === request && unavailable(e)) bills.value = undefined
      throw e
    }
  }
  watch(
    viewer,
    (value) => {
      person.value = value && { ...value }
      if (value) {
        selectedLayout.value = layout.value
        load()
      }
    },
    { immediate: true }
  )
  async function select(files: Attachment[]) {
    if (!files.length) return
    const id = files[0].id
    busy.value = true
    try {
      person.value!.avatar = await download('/api/attachments/' + id + '/download?thumb=1')
      avatarId.value = id
    } finally {
      busy.value = false
    }
  }
  function removeFile(id: number) {
    if (avatarId.value !== id) return
    avatarId.value = 0
    person.value!.avatar = viewer.value!.avatar
  }
  async function save() {
    const { name, avatar } = person.value!
    busy.value = true
    try {
      viewer.value = await bbs.updateProfile(name, avatar, avatarId.value)
      avatarId.value = 0
      layout.value = selectedLayout.value
      Taro.setStorageSync('bbs.layout.' + viewer.value!.unique_id, layout.value)
      notice('资料已更新')
    } finally {
      busy.value = false
    }
  }
  async function logout() {
    await bbs.logout()
    setSession('')
  }
</script>
<template>
  <view class="screen pad" :class="theme" :style="colors">
    <view v-if="person" class="card personal">
      <view class="row identity gap">
        <button
          id="avatar"
          class="edit-avatar"
          :disabled="busy"
          :aria-label="t('修改头像')"
          @tap="editingAvatar = true"
        >
          <Avatar :user="person" :size="66" />
          <view class="camera"
            ><Glyph name="camera" :size="14" :color="theme === 'dark' ? '#102322' : '#fff'"
          /></view>
        </button>
        <view class="grow">
          <view class="profile-name ellipsis">@{{ person.username }}</view>
          <view class="small muted">{{ t('用户编号') }} · {{ person.unique_id }}</view>
        </view>
      </view>
      <label class="row setting-row">
        <text>{{ t('昵称') }}</text>
        <input v-model.trim="person.name" class="grow" :maxlength="40" :placeholder="t('昵称')" />
        <Glyph name="edit" :size="15" />
      </label>
      <view class="row between setting-row">
        <text>{{ t('图片排版') }}</text>
        <view class="tabs row">
          <view
            v-for="(label, id) in layouts"
            :key="id"
            class="option"
            :class="{ active: selectedLayout === id }"
            @tap="selectedLayout = id"
            >{{ t(label) }}</view
          >
        </view>
      </view>
      <button
        v-if="person.name !== viewer?.name || avatarId || layout !== selectedLayout"
        id="save-profile"
        class="primary"
        :disabled="busy || !person.name"
        @tap="save"
      >
        {{ t('保存设置') }}
      </button>
    </view>
    <view class="card preferences">
      <view class="row between setting-row">
        <text>{{ t('切换主题') }}</text>
        <view class="tabs row">
          <view
            v-for="(label, id) in modes"
            :key="id"
            class="option"
            :class="{ active: mode === id }"
            @tap="mode = id"
            >{{ t(label) }}</view
          >
        </view>
      </view>
      <view class="row between setting-row">
        <text>{{ t('主题色') }}</text>
        <view class="row swatches">
          <button
            v-for="p in palettes"
            :key="p.name"
            :aria-label="t(p.label)"
            class="swatch"
            :class="{ selected: palette === p.name }"
            :style="{ background: p[theme === 'dark' ? 'dark' : 'light'] }"
            @tap="palette = p.name"
          >
            <Glyph
              v-if="palette === p.name"
              name="check"
              :size="15"
              :color="theme === 'dark' ? '#102322' : '#fff'"
            />
          </button>
        </view>
      </view>
      <view class="row between setting-row">
        <text>{{ t('语言') }}</text>
        <view class="tabs row">
          <view class="option" :class="{ active: locale === 'zh-CN' }" @tap="locale = 'zh-CN'"
            >简体中文</view
          >
          <view class="option" :class="{ active: locale === 'en-US' }" @tap="locale = 'en-US'"
            >English</view
          >
        </view>
      </view>
    </view>
    <view v-if="person && bills" class="card">
      <view class="row between name"
        >{{ t('积分明细') }} <text class="brand">{{ bills.balance }}</text></view
      >
      <view v-for="item in bills.items" :key="item.id" class="item row">
        <view class="grow"
          >{{ t(billReasons[item.kind])
          }}<view class="small muted">{{ time(item.created_at) }}</view></view
        >
        <view class="amount" :class="item.value > 0 ? 'brand' : 'danger'"
          >{{ item.value > 0 ? '+' : '' }}{{ item.value
          }}<view class="small muted">{{ t('余额') }} {{ item.after }}</view></view
        >
      </view>
      <view v-if="!bills.total" class="empty">{{ t('暂无积分记录') }}</view>
      <view class="row between small brand">
        <text v-if="bills.page > 1" @tap="load(bills.page - 1)">{{ t('上一页') }}</text>
        <text
          v-if="bills.page * bills.per_page < bills.total"
          class="push"
          @tap="load(bills.page + 1)"
          >{{ t('下一页') }}</text
        >
      </view>
    </view>
    <button v-if="person" id="logout" class="subtle danger" @tap="logout">
      {{ t('退出登录') }}
    </button>
    <SiteFooter />
    <view v-if="editingAvatar" class="overlay" @tap="editingAvatar = false">
      <view class="sheet">
        <view class="row between sheet-title">
          <view class="title">{{ t('修改头像') }}</view>
          <button class="round" :aria-label="t('关闭')"><Glyph name="close" :size="17" /></button>
        </view>
        <button id="avatar-local" class="row gap source" @tap="photos(1).then(select)">
          <Glyph name="image" color="brand" />{{ t('上传图片') }}
        </button>
        <button id="avatar-library" class="row gap source" @tap="library?.open(1)">
          <Glyph name="folder" color="brand" />{{ t('个人图库') }}
        </button>
      </view>
    </view>
    <Library ref="library" @select="select" @removed="removeFile" />
  </view>
</template>

<style>
  .personal,
  .preferences {
    padding: 4px 17px;
  }
  .identity {
    padding: 14px 0 18px;
  }
  .profile-name {
    font-size: 18px;
    font-weight: 650;
    margin-bottom: 3px;
  }
  .edit-avatar {
    position: relative;
    border-radius: 50%;
  }
  .camera {
    position: absolute;
    right: -2px;
    bottom: -1px;
    width: 25px;
    height: 25px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--brand);
    border: 2px solid var(--surface);
  }
  .setting-row,
  .source {
    min-height: 56px;
    line-height: 1.35;
    font-size: 14px;
  }
  .setting-row + .setting-row,
  .identity + .setting-row,
  .source + .source {
    border-top: 1px solid var(--line);
  }
  .setting-row input {
    text-align: right;
  }
  .setting-row .tabs {
    width: 65%;
    max-width: 300px;
  }
  .setting-row .option {
    font-size: 12px;
    height: 29px;
  }
  .preferences .option:first-child {
    flex: 1.24;
  }
  .swatches {
    gap: 12px;
    padding-right: 4px;
  }
  .swatch {
    width: 27px;
    height: 27px;
    border-radius: 50%;
    display: flex;
    align-items: center;
    justify-content: center;
  }
  .swatch.selected {
    box-shadow:
      0 0 0 2px var(--surface),
      0 0 0 3.5px var(--brand);
  }
  .personal .primary {
    margin: 5px 0 12px;
  }
  .amount {
    text-align: right;
    font-variant-numeric: tabular-nums;
  }
  .sheet-title {
    padding: 2px 0 10px;
  }
  .source {
    width: 100%;
    text-align: left;
  }
  @media (max-width: 365px) {
    .swatches {
      gap: 9px;
    }
    .swatch {
      width: 24px;
      height: 24px;
    }
    .setting-row .option {
      font-size: 11px;
    }
  }
</style>
