<script lang="ts">
  import { registerPlugin } from '@capacitor/core'

  const installer = registerPlugin<{
    install(request: {
      version?: string
      minimum?: string
      requestPermission: boolean
    }): Promise<void>
  }>('AppInstaller')
</script>

<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue'
  import { Capacitor } from '@capacitor/core'
  import { ArrowRight, Download, RefreshCw } from 'lucide-vue-next'
  import { t } from '../resources/js/i18n'
  import bay from '../resources/js/images/bay.svg?raw'
  import { downloadToCache } from './media'
  import { reportError } from '../resources/js/activity'

  const props = defineProps<{
    native: string
    version?: string
    minimum?: string
    url: URL
    force: boolean
  }>()
  const emit = defineEmits<{ close: [skip: boolean] }>()
  const dialog = ref<HTMLDialogElement>()
  const direct =
    Capacitor.isPluginAvailable('AppInstaller') &&
    props.url.protocol === 'https:' &&
    /\.apk$/i.test(props.url.pathname)
  const screens = {
    offer: [
      props.force ? '请更新 App' : '发现 App 新版本',
      '立即更新',
      props.force ? '更新到新版本后即可继续使用。' : ''
    ],
    downloading: ['正在下载更新'],
    checking: ['正在验证安装包'],
    failed: ['更新未完成', '重新下载', '下载失败，请检查网络和可用空间。'],
    invalid: ['更新未完成', '重新下载', '安装包校验失败，请重新下载。'],
    permission: ['安装包已就绪', '前往设置', '请在系统设置中允许青屿安装应用。'],
    ready: ['安装包已就绪', '继续安装', '请在系统安装界面确认更新。'],
    blocked: ['安装包已就绪', '继续安装', '无法打开安装界面，请重试。']
  }
  const stage = ref<keyof typeof screens>('offer')
  const screen = computed(() => screens[stage.value])
  const busy = computed(() => stage.value === 'downloading' || stage.value === 'checking')
  const bytes = ref(0)
  const total = ref(0)
  const percent = computed(() =>
    total.value > 0 ? Math.floor((100 * bytes.value) / total.value) : undefined
  )
  onMounted(() => dialog.value!.showModal())

  async function update() {
    if (stage.value === 'offer' || stage.value === 'failed' || stage.value === 'invalid') {
      stage.value = 'downloading'
      bytes.value = total.value = 0
      try {
        const request = { url: props.url.href, connectTimeout: 15000, readTimeout: 60000 }
        await downloadToCache(request, 'tealisle-update.apk', (event) => {
          if (event.url !== props.url.href) return
          bytes.value = event.bytes
          total.value = event.contentLength
        })
      } catch {
        reportError('update_download')
        stage.value = 'failed'
        return
      }
    }
    const requestPermission = stage.value === 'permission'
    stage.value = 'checking'
    try {
      await installer.install({ version: props.version, minimum: props.minimum, requestPermission })
      stage.value = 'ready'
    } catch (e) {
      const { code } = e as { code: string }
      if (code === 'INVALID_APK') {
        reportError('update_verify')
        stage.value = 'invalid'
      } else if (code === 'PERMISSION_DENIED') stage.value = 'permission'
      else stage.value = 'blocked'
    }
  }
</script>

<template>
  <dialog
    ref="dialog"
    id="upgrade"
    aria-labelledby="upgrade-title"
    :data-force="force || busy ? '1' : undefined"
    @cancel="(force || busy) && $event.preventDefault()"
    @close="emit('close', dialog?.returnValue === 'ignore')"
  >
    <div class="profile-art" v-html="bay" />
    <div class="brand row"><i />TealIsle</div>
    <form method="dialog">
      <div class="row release">
        v{{ native }} <ArrowRight /> <b>v{{ version || minimum }}{{ version ? '' : '+' }}</b>
      </div>
      <header class="row">
        <h2 id="upgrade-title" role="status" autofocus tabindex="-1">{{ t(screen[0]) }}</h2>
        <strong v-if="busy && percent != null" class="accent push">{{ percent }}%</strong>
      </header>
      <template v-if="busy">
        <progress max="100" :value="percent" aria-labelledby="upgrade-title" />
        <small v-if="bytes"
          >{{ (bytes / 1e6).toFixed(1)
          }}<template v-if="total > 0"> / {{ (total / 1e6).toFixed(1) }}</template> MB</small
        >
        <small v-else>{{ t('正在连接下载服务…') }}</small>
      </template>
      <template v-else>
        <p
          v-if="screen[2]"
          :class="{ danger: stage === 'failed' || stage === 'invalid' || stage === 'blocked' }"
        >
          {{ t(screen[2]) }}
        </p>
        <button v-if="direct" type="button" class="primary" @click="update">
          <Download v-if="stage === 'offer'" /><RefreshCw
            v-else-if="stage === 'failed' || stage === 'invalid'"
          />
          {{ t(screen[1]) }}
        </button>
        <a v-else class="primary" :href="url.href" target="_blank" rel="noopener">{{
          t('立即更新')
        }}</a>
        <footer v-if="!force" class="row">
          <button value="ignore">{{ t('忽略此版本') }}</button>
          <button value="later">{{ t('稍后再说') }}</button>
        </footer>
      </template>
    </form>
  </dialog>
</template>

<style>
  #upgrade {
    width: min(354px, 88vw);
    padding: 0;
    border: 0;
    border-radius: 26px;
    box-shadow: 0 16px 64px #071f303d;
    background: var(--panel);
    font-variant-numeric: tabular-nums;
  }
  #upgrade .profile-art {
    position: relative;
    z-index: 0;
    aspect-ratio: 444 / 174;
    overflow: hidden;
  }
  #upgrade .profile-art svg {
    bottom: 0;
  }
  #upgrade .profile-art::after {
    background: linear-gradient(0deg, var(--panel), transparent 27%);
  }
  #upgrade .brand {
    position: absolute;
    top: 19px;
    left: 23px;
    font-size: 16px;
    font-weight: 680;
    gap: 7px;
  }
  #upgrade .brand i {
    background: var(--island) center / contain no-repeat;
    width: 25px;
    height: 25px;
  }
  #upgrade form {
    padding: 6px 24px 24px;
    min-height: 184px;
  }
  #upgrade .release {
    color: var(--muted);
    font-size: 13px;
    gap: 7px;
  }
  #upgrade .release b {
    color: var(--accent);
    font-weight: 600;
  }
  #upgrade header {
    font-size: 22px;
    margin: 6px 0;
  }
  #upgrade h2 {
    font-size: inherit;
    outline: none;
  }
  #upgrade p {
    font-size: 14px;
    line-height: 1.55;
  }
  #upgrade p:not(.danger) {
    color: var(--muted);
  }
  #upgrade .primary {
    margin-top: 20px;
    min-height: 46px;
    width: 100%;
    font-size: 16px;
    border-radius: 15px;
  }
  #upgrade footer {
    margin: 12px 0 -10px;
    color: var(--muted);
    gap: 0;
  }
  #upgrade footer button {
    min-height: 40px;
    flex: 1;
  }
  #upgrade footer::before {
    content: '';
    width: 1px;
    height: 14px;
    background: var(--line);
  }
  #upgrade footer button:first-child {
    order: -1;
  }
  #upgrade progress {
    display: block;
    appearance: none;
    height: 8px;
    width: 100%;
    border-radius: 8px;
    overflow: hidden;
    margin: 14px 0 9px;
  }
  @media (prefers-reduced-motion: no-preference) {
    #upgrade .profile-art svg > g:last-child {
      animation: upgrade-boat 4s ease-in-out infinite alternate;
    }
    @keyframes upgrade-boat {
      from {
        translate: -4px 1px;
      }
      to {
        translate: 5px -1px;
      }
    }
  }
  #upgrade progress::-webkit-progress-bar {
    background: var(--wash);
  }
  #upgrade progress::-webkit-progress-value {
    background: var(--accent);
    border-radius: 8px;
    background: linear-gradient(
      90deg,
      var(--accent),
      color-mix(in srgb, var(--accent), #54e6dd 42%)
    );
    transition: width 120ms linear;
  }
</style>
