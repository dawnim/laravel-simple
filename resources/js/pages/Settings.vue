<script setup lang="ts">
  import { onMounted, ref, watch } from 'vue'
  import { useRoute } from 'vue-router'
  import {
    Camera,
    Eye,
    Upload,
    Check,
    Images,
    X,
    Fingerprint,
    LockKeyhole,
    ChevronRight
  } from 'lucide-vue-next'
  import { imageAccept } from '@dawnim/laravel-admin/media'
  import { api, upload, bbs } from '../api/request'
  import { requireLogin, viewer } from '../session'
  import { mobile, notice, layout, openImages, time } from '../forum'
  import { billReasons } from '../types'
  import { device, mediaURL, site } from '../platform'
  import { languages, preference, t } from '../i18n'
  import { usePage } from '../composables/pages'
  import { useList } from '../composables/list'
  import { useAttachments, type FileChip } from '../composables/attachments'
  import Avatar from '../components/Avatar.vue'
  import PalettePicker from '../components/PalettePicker.vue'
  import AttachmentLibrary from '../components/AttachmentLibrary.vue'
  import ContentSkeleton from '../components/ContentSkeleton.vue'
  import WebPush from '../components/WebPush.vue'
  import Pager from '../components/Pager.vue'
  const { page, list } = usePage('bills', () => {
    const page = ref(1)
    return { page, list: useList(() => bbs.bills(page.value)) }
  })
  const { data: bills, loading, load: loadBills } = list
  watch(
    [page, () => viewer.value?.balance],
    () => {
      if (viewer.value) return loadBills()
    },
    { immediate: true }
  )
  // 等明细替换骨架后再定位，避免页面过短时只滚到半途。
  if (useRoute().hash === '#points') {
    const scroll = () => document.getElementById('points')?.scrollIntoView()
    if (bills.value) onMounted(scroll)
    else watch(bills, scroll, { once: true, flush: 'post' })
  }
  const profile = ref({ ...viewer.value! })
  const avatar = ref(viewer.value?.avatar || '')
  const chosenLayout = ref(layout.value)
  const avatarId = ref(0)
  const sources = ref<HTMLDialogElement>()
  const library = ref<InstanceType<typeof AttachmentLibrary>>()
  const attachments = useAttachments()
  const picker = ref<HTMLInputElement>()
  const privacy = device.app?.privacy
  const busy = ref(false)
  watch(
    () => profile.value.avatar,
    (url, _, cleanup) => {
      if (url?.startsWith('blob:')) cleanup(() => URL.revokeObjectURL(url))
    }
  )
  async function change(source: File | string | FileChip) {
    busy.value = true
    try {
      if (typeof source === 'string') source = await bbs.importImage(source, site)
      const file = source instanceof File ? (await upload([source]))[0] : source
      const preview =
        source instanceof File
          ? URL.createObjectURL(source)
          : await api<string>(`/api/attachments/${file.id}/download`)
      if (!picker.value) return URL.revokeObjectURL(preview)
      avatarId.value = file.id
      avatar.value = file.name
      profile.value.avatar = preview
    } finally {
      busy.value = false
    }
  }
  async function pickAvatar() {
    if (!device.app) return picker.value?.click()
    const [photo] = await device.app.photos(1)
    if (photo) await change(photo)
  }
  function select(event: Event) {
    const input = event.target as HTMLInputElement
    const file = input.files?.[0]
    input.value = ''
    if (file) return change(file)
  }
  function resetAvatar() {
    avatarId.value = 0
    avatar.value = profile.value.avatar = viewer.value!.avatar
  }
  async function save() {
    if (avatar.value && !avatarId.value && avatar.value !== viewer.value?.avatar)
      await change(avatar.value)
    busy.value = true
    try {
      const u = await bbs.updateProfile(profile.value.name, avatar.value, avatarId.value)
      viewer.value = u
      layout.value = chosenLayout.value
      resetAvatar()
      localStorage.setItem('bbs.layout.' + u.unique_id, layout.value)
      notice(t('资料已更新'))
    } finally {
      busy.value = false
    }
  }
</script>
<template>
  <section class="panel stack settings" v-if="viewer">
    <h2 v-if="!mobile">{{ t('个人设置') }}</h2>
    <div class="avatar-input row">
      <button
        class="edit-avatar"
        :disabled="busy"
        :aria-label="t('修改头像')"
        @click="sources?.showModal()"
      >
        <Avatar :user="profile" />
        <Camera />
      </button>
      <input
        type="text"
        :placeholder="t('头像地址 https://')"
        v-model.trim="avatar"
        :disabled="busy"
        @paste.prevent="
          change(
            $event.clipboardData!.files[0] || $event.clipboardData!.getData('text/plain').trim()
          )
        "
        @input="
          () => {
            avatarId = 0
            profile.avatar = avatar ? viewer?.avatar || '' : ''
          }
        "
      />
      <input type="file" :accept="imageAccept" hidden ref="picker" @change="select" />
    </div>
    <dialog
      class="panel avatar-sources"
      ref="sources"
      :aria-label="t('修改头像')"
      @click.self="sources?.close()"
    >
      <form method="dialog">
        <div class="row">
          <h3>{{ t('修改头像') }}</h3>
          <button class="push round" :aria-label="t('关闭')"><X /></button>
        </div>
        <button class="row" @click="pickAvatar"><Upload />{{ t('上传图片') }}</button>
        <button class="row" @click="library?.open()"><Images />{{ t('个人图库') }}</button>
        <button
          v-if="profile.avatar"
          class="row"
          @click="
            openImages([
              mediaURL(
                profile.avatar.startsWith('/') ? profile.avatar + '?thumb=0' : profile.avatar
              )
            ])
          "
        >
          <Eye />{{ t('预览头像') }}
        </button>
      </form>
    </dialog>
    <AttachmentLibrary
      ref="library"
      :attachments="attachments"
      @upload="pickAvatar"
      @select="change"
      @removed="$event === avatarId && resetAvatar()"
    />
    <label>
      {{ t('昵称') }}
      <input v-model="profile.name" maxlength="40" :disabled="busy" />
    </label>
    <dl class="identity">
      <div>
        <dt>{{ t('用户名') }}</dt>
        <dd>@{{ viewer.username }}</dd>
      </div>
      <div v-if="viewer.unique_id">
        <dt>{{ t('用户编号') }}</dt>
        <dd>{{ viewer.unique_id }}</dd>
      </div>
    </dl>
    <PalettePicker />
    <div class="filters row">
      <span>{{ t('图片排版') }}</span>
      <button
        v-for="(name, key) in { auto: '自动', compact: '紧凑', square: '方形' }"
        :key="key"
        :class="{ active: chosenLayout === key }"
        :aria-pressed="chosenLayout === key"
        :disabled="busy"
        @click="chosenLayout = key"
      >
        {{ t(name) }}
      </button>
    </div>
    <div class="row save">
      <small>{{ t('自动模式在电脑上使用紧凑排版，在手机上使用方形排版。') }}</small>
      <button class="primary" :disabled="busy" @click="save">
        <Check />
        {{ t('保存设置') }}
      </button>
    </div>
    <WebPush v-if="!device.app" />
    <template v-else>
      <div class="filters row">
        <span>{{ t('语言') }}</span>
        <button
          :aria-pressed="preference === 'auto'"
          :class="{ active: preference === 'auto' }"
          @click="preference = 'auto'"
        >
          {{ t('自动') }}
        </button>
        <button
          v-for="lang in languages"
          :key="lang.code"
          :aria-pressed="preference === lang.code"
          :class="{ active: preference === lang.code }"
          @click="preference = lang.code"
        >
          {{ lang.name }}
        </button>
      </div>
      <section v-if="privacy" class="privacy">
        <h3>{{ t('应用锁') }}</h3>
        <small>{{ t('打开应用或从后台返回时验证身份。') }}</small>
        <button
          class="row"
          role="switch"
          :aria-checked="privacy.enabled"
          @click="privacy.edit('pattern')"
        >
          <LockKeyhole />{{ t('图案解锁') }}<i class="push toggle" />
        </button>
        <button
          class="row"
          role="switch"
          :aria-checked="privacy.biometric"
          :disabled="!privacy.enabled"
          @click="privacy.edit('biometric')"
        >
          <Fingerprint />{{ t('指纹或面容解锁') }}<i class="push toggle" />
        </button>
        <button v-if="privacy.enabled" class="row change" @click="privacy.edit('change')">
          {{ t('修改解锁图案') }}<ChevronRight class="push" />
        </button>
        <small v-else>{{ t('请先设置解锁图案，再开启指纹或面容解锁。') }}</small>
      </section>
    </template>
    <section id="points" class="points">
      <h3 class="row">
        {{ t('积分明细') }}
        <strong v-if="bills" class="push accent">{{ t('可用积分') }} {{ bills.balance }}</strong>
      </h3>
      <template v-if="bills">
        <div class="row bill" v-for="bill in bills.items" :key="bill.id">
          <div>
            {{ t(billReasons[bill.kind]) }}<small>{{ time(bill.created_at) }}</small>
          </div>
          <div class="push" :class="bill.value > 0 ? 'accent' : 'danger'">
            {{ bill.value > 0 ? '+' : '' }}{{ bill.value }}
            <small>{{ t('余额') }} {{ bill.after }}</small>
          </div>
        </div>
        <p class="empty" v-if="!bills.items.length">{{ t('暂无积分记录') }}</p>
        <Pager v-bind="bills" @go="page = $event" />
      </template>
      <ContentSkeleton v-else-if="loading" :count="3" compact />
      <div v-else class="empty">
        <button @click="loadBills">{{ t('重新加载') }}</button>
      </div>
    </section>
  </section>
  <div v-else class="panel empty">
    <h2 v-if="!mobile">{{ t('个人设置') }}</h2>
    <button class="primary" @click="requireLogin">{{ t('登录') }}</button>
  </div>
</template>
<style scoped>
  .identity {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(min(100%, 150px), 1fr));
    gap: 12px;
    margin: 0;
    padding: 14px 16px;
    border-radius: 10px;
    background: var(--bg);
  }
  dt {
    color: var(--muted);
    font-size: 13px;
  }
  dd {
    margin: 2px 0 0;
    font-variant-numeric: tabular-nums;
    overflow-wrap: anywhere;
    user-select: all;
  }
  .settings :deep(.palette > span),
  .filters > span {
    min-width: 4.5em;
    margin-right: 0;
  }
  .save {
    justify-content: space-between;
  }
  .edit-avatar {
    position: relative;
    flex: none;
    border-radius: 50%;
  }
  .edit-avatar :deep(.avatar) {
    width: 64px;
    height: 64px;
    font-size: 23px;
  }
  .edit-avatar svg {
    position: absolute;
    right: -2px;
    bottom: -2px;
    width: 26px;
    height: 26px;
    padding: 4px;
    border: 2px solid var(--panel);
    color: white;
    background: var(--fill);
    border-radius: 50%;
  }
  .avatar-input {
    gap: 18px;
  }
  .avatar-input input {
    min-width: 0;
    flex: 1;
  }
  .avatar-sources {
    padding: 0;
    width: min(380px, 94vw);
  }
  .avatar-sources form {
    padding: 15px 22px max(12px, env(safe-area-inset-bottom));
  }
  .avatar-sources form > button {
    width: 100%;
    padding: 16px 0;
    gap: 14px;
  }
  .avatar-sources form > button + button {
    border-top: 1px solid var(--line);
  }
  .avatar-sources form > button svg {
    color: var(--accent);
  }
  .avatar-sources form > button:hover {
    color: var(--accent);
  }
  @media (max-width: 540px) {
    .save {
      flex-direction: column;
      align-items: stretch;
    }
    .avatar-sources {
      margin: auto 0 0;
      width: 100%;
      max-width: none;
      border-radius: 20px 20px 0 0;
    }
  }
  .privacy button {
    width: 100%;
    min-height: 48px;
    font-size: 15px;
  }
  .privacy svg {
    color: var(--accent);
  }
  .privacy .change {
    padding-left: 28px;
    color: var(--accent);
    font-size: 14px;
  }
  .privacy,
  .points,
  .bill {
    border-top: 1px solid var(--line);
    padding-top: 16px;
  }
  .bill {
    margin-top: 14px;
    font-variant-numeric: tabular-nums;
  }
  .bill .push {
    text-align: right;
  }
  .bill small {
    display: block;
    margin-top: 2px;
    color: var(--muted);
  }
</style>
