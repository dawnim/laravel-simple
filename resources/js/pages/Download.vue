<script setup lang="ts">
  import { ref } from 'vue'
  import { ArrowDownToLine, Check, ChevronRight, Copy, ScanLine, X } from 'lucide-vue-next'
  import { mobile } from '../forum'
  import { t } from '../i18n'
  import { island } from '../theme'
  import feed from '../images/app-feed.webp'
  import story from '../images/app-story.webp'

  const links = document.querySelector<HTMLMetaElement>('meta[name="bbs-download"]')?.dataset
  const platforms = [
    { name: 'iPhone', url: links?.ios },
    { name: 'Android', url: links?.android }
  ]
  const guide = ref<HTMLDialogElement>()
  const platform = ref('')
  const copied = ref(false)
  const manual = ref(false)
  const link = location.origin + '/download'

  function showGuide(name: string) {
    platform.value = name
    copied.value = manual.value = false
    guide.value?.showModal()
  }

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(link)
      copied.value = true
    } catch {
      manual.value = true
    }
  }
</script>

<template>
  <section class="download">
    <img class="coast" src="../images/coast.svg" alt="" />
    <div class="shell hero">
      <div class="intro-copy">
        <div class="wordmark">
          <img :src="island" width="60" height="60" alt="" />
          <div>{{ t('青屿社区') }}<span>TEALISLE</span></div>
        </div>
        <h1>{{ t('把青屿装进口袋') }}</h1>
        <p>{{ t('记录生活里的小事，和有趣的人聊聊。') }}</p>

        <div class="choices">
          <div v-if="!mobile" class="qr">
            <img :src="'/download/qr'" width="116" height="116" :alt="t('手机扫码打开')" />
            <span class="row"><ScanLine />{{ t('手机扫码打开') }}</span>
          </div>
          <component
            :is="item.url ? 'a' : 'button'"
            v-for="item in platforms"
            :key="item.name"
            :href="item.url || undefined"
            :download="item.url?.endsWith('.apk') ? '' : undefined"
            class="platform"
            @click="!item.url && showGuide(item.name)"
          >
            <svg v-if="item.name === 'iPhone'" viewBox="0 0 24 24" aria-hidden="true">
              <path
                d="M17.1 1c.2 1.4-.5 2.9-1.4 3.9-1 1.1-2.3 1.7-3.7 1.6-.2-1.5.6-3 1.5-3.9C14.4 1.7 15.9 1 17.1 1ZM21 17.4c-.5 1.4-1 2.3-1.9 3.6-1 1.3-1.9 2.2-3.3 2.2-1.2 0-1.9-.9-3.7-.9-1.8 0-2.6.9-3.8.9-1.4 0-2.4-1.1-3.5-2.7C2 16.4 1.6 11 4.3 8.2c1.3-1.3 2.7-1.8 4.2-1.8s2.7.9 3.7.9c1 0 2.5-1 4.4-1 1.1 0 3.1.4 4.2 2.1-3.8 2.2-3.5 7.4.2 9Z"
              />
            </svg>
            <svg v-else viewBox="0 0 28 24" aria-hidden="true">
              <path
                d="M1 20a13 13 0 0 1 6.5-10.8L5.2 5a.7.7 0 1 1 1.2-.7L8.8 8.6a13.5 13.5 0 0 1 10.4 0l2.4-4.3a.7.7 0 0 1 1.2.7l-2.3 4.2A13 13 0 0 1 27 20Zm7-3.8a1.2 1.2 0 1 0 0-2.4 1.2 1.2 0 0 0 0 2.4Zm12 0a1.2 1.2 0 1 0 0-2.4 1.2 1.2 0 0 0 0 2.4Z"
                fill-rule="evenodd"
              />
            </svg>
            <span
              >{{ item.name }}<small>{{ t(item.url ? '前往下载' : '安装指南') }}</small></span
            >
            <ArrowDownToLine v-if="item.url" class="push" />
            <ChevronRight v-else class="push" />
          </component>
        </div>
      </div>

      <div class="phones" role="img" :aria-label="t('青屿社区的广场和长帖预览')">
        <div v-for="image in [story, feed]" :key="image" class="phone" aria-hidden="true">
          <div class="screen">
            <div class="status">
              9:41
              <svg viewBox="0 0 60 12" fill="currentColor">
                <path
                  d="M0 8h3v4H0zm4.5-2h3v6h-3zM9 3h3v9H9zm4.5-3h3v12h-3zM21 4q7-7 14 0l-1.6 1.6q-5.4-5.4-10.8 0zm3 3q4-4 8 0l-1.6 1.6q-2.4-2.4-4.8 0zm2.5 2.7q1.5-1.7 3 0l-1.5 2z"
                />
                <rect
                  x="39"
                  y="1"
                  width="18"
                  height="10"
                  rx="3"
                  fill="none"
                  stroke="currentColor"
                />
                <rect x="40.5" y="2.5" width="15" height="7" rx="1.5" />
                <path d="M59 4q2 2 0 4z" />
              </svg>
            </div>
            <img :src="image" width="780" height="1632" alt="" />
          </div>
        </div>
      </div>
    </div>
    <dialog
      ref="guide"
      class="panel guide"
      aria-labelledby="guide-title"
      @click.self="guide?.close()"
    >
      <div class="stack">
        <header class="row">
          <img :src="island" width="36" height="36" alt="" />
          <div>
            <small>{{ platform }} · {{ t('青屿社区网页版') }}</small>
            <h2 id="guide-title">{{ t('添加到主屏幕') }}</h2>
          </div>
          <button class="round push" :aria-label="t('关闭')" @click="guide?.close()"><X /></button>
        </header>
        <ol v-if="platform === 'iPhone'">
          <li>{{ t('用 Safari 打开此页，点击「分享」。') }}</li>
          <li>{{ t('选择「添加到主屏幕」，再点击「添加」。') }}</li>
        </ol>
        <ol v-else>
          <li>{{ t('用 Chrome 打开此页，点击右上角的菜单。') }}</li>
          <li>{{ t('选择「添加到主屏幕」或「安装应用」，按提示确认。') }}</li>
        </ol>
        <input
          v-if="manual"
          readonly
          :aria-label="t('复制页面链接')"
          :value="link"
          @click="($event.target as HTMLInputElement).select()"
        />
        <button v-else class="subtle" @click="copyLink">
          <Check v-if="copied" /><Copy v-else />{{ t(copied ? '链接已复制' : '复制页面链接') }}
        </button>
      </div>
    </dialog>
  </section>
</template>

<style scoped>
  .guide {
    padding: 0;
    width: min(392px, 92vw);
  }
  .guide > div {
    padding: 24px;
  }
  .guide ol {
    padding-left: 24px;
    margin: 0 0 5px;
  }
  .guide li + li {
    margin-top: 8px;
  }
  .guide li::marker {
    color: var(--accent);
    font-weight: 650;
  }
</style>
