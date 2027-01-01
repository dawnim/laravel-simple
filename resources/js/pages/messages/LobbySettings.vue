<script setup lang="ts">
  import { onMounted, onBeforeUnmount, ref, watch } from 'vue'
  import { ChevronLeft, X } from 'lucide-vue-next'
  import { bbs } from '../../api/request'
  import { mobile } from '../../forum'
  import { online } from '../../live'
  import { t } from '../../i18n'
  import { useLobby, lobbyOptions } from '../../composables/lobby'
  import Avatar from '../../components/Avatar.vue'
  import Pager from '../../components/Pager.vue'

  defineEmits<{ close: [] }>()
  const dialog = ref<HTMLDialogElement>()
  const { profile, members, saving, error, toggle, load, resume, pause } = useLobby(bbs)
  const visibility = () => (document.hidden ? pause() : resume())
  onMounted(() => {
    dialog.value!.showModal()
    document.addEventListener('visibilitychange', visibility)
    return resume()
  })
  watch(online, (ready) => {
    if (ready && !document.hidden) return load()
  })
  onBeforeUnmount(() => document.removeEventListener('visibilitychange', visibility))
</script>

<template>
  <dialog
    ref="dialog"
    class="lobby-settings"
    aria-labelledby="lobby-title"
    @close="$emit('close')"
    @click.self="dialog?.close()"
  >
    <section>
      <div class="heading">
        <button class="round" :aria-label="t('关闭')" @click="dialog?.close()">
          <ChevronLeft v-if="mobile" /><X v-else />
        </button>
        <h3 id="lobby-title">{{ t('聊天广场设置') }}</h3>
      </div>
      <div class="panel">
        <button
          v-for="(label, key) in lobbyOptions"
          :key="key"
          class="preference row"
          role="switch"
          :aria-checked="!!profile?.[key]"
          :disabled="!profile || saving"
          @click="toggle(key)"
        >
          <span
            >{{ t(label)
            }}<small v-if="key === 'lobby_mention_mute'">{{
              t('包括回复我和引用我的消息')
            }}</small></span
          >
          <i class="push toggle" />
        </button>
      </div>
      <div class="panel">
        <h3 class="row"
          >{{ t('当前在线') }} <small v-if="members">{{ members.total }}</small></h3
        >
        <button v-if="error" class="subtle" @click="load()">{{ t('重新加载') }}</button>
        <template v-else-if="members">
          <div class="people">
            <RouterLink
              v-for="u in members.items"
              :key="u.unique_id"
              :to="'/u/' + u.unique_id"
              @click="dialog?.close()"
            >
              <Avatar :user="u" /><span>{{ u.name }}</span>
            </RouterLink>
          </div>
          <Pager v-bind="members" @go="load" />
        </template>
        <small v-else>{{ t('正在加载…') }}</small>
      </div>
    </section>
  </dialog>
</template>

<style scoped>
  .lobby-settings {
    margin: 0 0 0 auto;
    width: min(100%, 420px);
    height: 100%;
    max-height: none;
    max-width: none;
    padding: 0;
    border: none;
    overscroll-behavior: contain;
    background: var(--bg);
  }
  section {
    min-height: 100%;
    padding: env(safe-area-inset-top) 16px calc(20px + env(safe-area-inset-bottom));
  }
  .heading {
    position: sticky;
    top: 0;
    z-index: 1;
    background: var(--bg);
    display: grid;
    grid-template-columns: 1fr auto 1fr;
    align-items: center;
    min-height: 56px;
  }
  .heading button {
    grid-area: 1 / 3;
    justify-self: end;
  }
  .heading h3 {
    grid-area: 1 / 2;
  }
  .panel {
    margin-top: 12px;
    padding: 0 16px;
  }
  .preference,
  .panel h3 {
    width: 100%;
    padding: 16px 0;
    text-align: left;
  }
  .preference + .preference {
    border-top: 1px solid var(--line);
  }
  small {
    display: block;
    color: var(--muted);
    font-weight: 400;
  }
  .people {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(62px, 1fr));
    padding-bottom: 6px;
  }
  .people a {
    min-width: 0;
    text-align: center;
    margin: 2px 3px 14px;
  }
  .people .avatar {
    width: 44px;
    height: 44px;
    font-size: 17px;
  }
  .people a > span:last-child {
    display: block;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: 12px;
  }
  @media (max-width: 720px), (pointer: coarse) and (max-height: 520px) {
    .lobby-settings {
      width: 100%;
    }
    .heading button {
      grid-column: 1;
      justify-self: start;
    }
  }
</style>
