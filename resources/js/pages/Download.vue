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
  const link = location.origin + '/download'

  function showGuide(name: string) {
    platform.value = name
    copied.value = false
    guide.value?.showModal()
  }

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(link)
      copied.value = true
    } catch {
      window.prompt(t('复制页面链接'), link)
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
            <img :src="'/download/qr.png'" width="116" height="116" alt="App" />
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
        <button class="subtle" @click="copyLink">
          <Check v-if="copied" /><Copy v-else />{{ t(copied ? '链接已复制' : '复制页面链接') }}
        </button>
      </div>
    </dialog>
  </section>
</template>

<style scoped>
  .download {
    position: relative;
    isolation: isolate;
    overflow: hidden;
    background:
      radial-gradient(ellipse at 13% 30%, #ffffffde, transparent 60%),
      linear-gradient(165deg, #daf3f3, #cbece9 40%, #fff5db 86%);
  }
  .coast {
    position: absolute;
    bottom: 0;
    z-index: -1;
    width: 100%;
    height: clamp(214px, 27.5vw, 42%);
  }
  .hero {
    min-height: calc(100svh - 69px);
    display: grid;
    grid-template-columns: 46% 54%;
    align-items: center;
    padding: 54px 0 100px;
  }
  .intro-copy {
    justify-self: start;
    padding-left: 3%;
    color: #103d3c;
  }
  .wordmark {
    display: flex;
    align-items: center;
    gap: 15px;
    font-size: 21px;
    font-weight: 680;
  }
  .wordmark img {
    filter: drop-shadow(0 6px 8px #07695520);
  }
  .wordmark span {
    display: block;
    font-size: 11px;
    letter-spacing: 0.22em;
    color: var(--accent);
  }
  h1 {
    font-size: clamp(36px, 4.25vw, 61px);
    line-height: 1.23;
    font-weight: 780;
    margin: 32px 0 18px;
    letter-spacing: -0.04em;
    text-wrap: balance;
  }
  .intro-copy p {
    font-size: clamp(15px, 1.4vw, 19px);
    color: #446661;
    line-height: 1.75;
    text-wrap: balance;
  }
  .choices {
    width: min(100%, 372px);
    display: grid;
    grid-template-columns: 136px 1fr;
    grid-template-rows: repeat(2, 62px);
    gap: 12px 20px;
    margin-top: 42px;
  }
  .qr {
    overflow: hidden;
    justify-items: center;
    display: grid;
    background: #fff;
    border-radius: 18px;
    grid-row: span 2;
    box-shadow: 0 6px 28px #21535217;
  }
  .qr span {
    gap: 5px;
    margin: -6px 0 6px;
    font-size: 12px;
    color: #385b59;
  }
  .qr .lucide {
    width: 14px;
    height: 14px;
  }
  .platform {
    display: flex;
    justify-content: start;
    gap: 14px;
    align-items: center;
    color: white;
    text-align: left;
    border-radius: 15px;
    padding: 0 21px;
    background: #192829;
    box-shadow: 0 7px 16px -7px #123a3952;
    font-weight: 630;
    font-size: 18px;
    line-height: 1.25;
    transition:
      transform 0.2s,
      box-shadow 0.2s;
  }
  .platform:last-child {
    background: var(--fill);
  }
  .platform small {
    display: block;
    margin-top: 2px;
    color: #ffffffdb;
    font-size: 12px;
    font-weight: 450;
  }
  .platform svg:first-child {
    width: 29px;
    fill: currentColor;
  }
  .platform .lucide {
    opacity: 0.84;
  }
  @media (hover: hover) {
    .platform:hover {
      transform: translateY(-2px);
      box-shadow: 0 12px 22px -7px #123a3963;
    }
  }
  .phones {
    width: min(96%, clamp(335px, 85svh - 195px, 543px));
    aspect-ratio: 0.85;
    justify-self: end;
    position: relative;
    container-type: inline-size;
    user-select: none;
  }
  .phone {
    position: absolute;
    width: 52%;
    top: 0;
    left: 4%;
    padding: 1.35%;
    background: #111416;
    border-radius: 8.8cqw;
    color: #101820;
    box-shadow:
      inset 0 0 0 0.35cqw #ffffff4d,
      0 0 0 0.27cqw #8f999b,
      0 0 0 0.49cqw #171d1f,
      0 3cqw 6cqw -1.5cqw #09292d52,
      0 9cqw 13cqw -5cqw #14343850;
    transform: rotate(-6deg);
  }
  .phone:first-child {
    top: 7%;
    left: 44%;
    color: #fff;
    transform: rotate(8deg) scale(0.935);
  }
  .screen {
    background: white;
    overflow: hidden;
    border-radius: 7.6cqw;
  }
  .phone:first-child .screen {
    background: #192629;
  }
  .status {
    height: 5.6cqw;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.45cqw 4.7cqw 0;
    font: 650 1.9cqw system-ui;
  }
  .status::before {
    content: '';
    position: absolute;
    left: 36%;
    width: 28%;
    height: 3.7cqw;
    background: #050606;
    border-radius: 3cqw;
  }
  .status svg {
    width: 8.3cqw;
  }
  .screen img {
    display: block;
    width: 100%;
    height: auto;
  }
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
  [data-theme='dark'] .download {
    background:
      radial-gradient(1.5px at 18% 15%, #fff9, transparent),
      radial-gradient(2px at 76% 38%, #e3fdfc9c, transparent),
      radial-gradient(1.5px at 52% 82%, #c5fafd99, transparent),
      linear-gradient(160deg, #101f28, #153c41 55%, #346769);
    background-size:
      227px 205px,
      362px 293px,
      199px 251px,
      auto;
  }
  [data-theme='dark'] .coast {
    filter: brightness(0.58) saturate(1.22) hue-rotate(13deg);
  }
  [data-theme='dark'] .intro-copy {
    color: var(--ink);
  }
  [data-theme='dark'] .intro-copy :is(p, .wordmark span) {
    color: #bcd8d4;
  }
  [data-theme='dark'] .platform {
    box-shadow: inset 0 0 0 1px #ffffff29;
  }
  @media (min-width: 721px) and (max-width: 920px) {
    .hero {
      grid-template-columns: 49% 51%;
    }
    .intro-copy {
      width: 96%;
    }
    .choices {
      gap: 12px;
    }
    .platform {
      padding: 0 12px;
      gap: 8px;
    }
  }
  @media (max-width: 720px), (pointer: coarse) and (max-height: 520px) {
    .coast {
      height: 46%;
      width: 164%;
      left: -32%;
    }
    .hero {
      min-height: calc(100svh - 57px - env(safe-area-inset-top));
      grid-template-columns: 1fr;
      justify-items: center;
      align-content: center;
      gap: clamp(30px, 5vh, 48px);
      padding: 38px 18px calc(46px + env(safe-area-inset-bottom));
    }
    .intro-copy {
      width: 100%;
      padding: 0;
      text-align: center;
    }
    .wordmark {
      justify-content: center;
      text-align: left;
      gap: 10px;
      font-size: 17px;
    }
    .wordmark img {
      width: 44px;
      height: 44px;
    }
    .wordmark span {
      font-size: 9px;
    }
    h1 {
      font-size: clamp(30px, 8.9vw, 44px);
      margin: 20px 0 10px;
    }
    .choices {
      grid-template-columns: 1fr 1fr;
      grid-template-rows: 54px;
      gap: 10px;
      margin: 24px auto 0;
    }
    .platform {
      gap: 9px;
      padding: 0 clamp(10px, 3.6vw, 18px);
      border-radius: 14px;
      font-size: 16px;
    }
    .platform svg:first-child {
      width: 24px;
    }
    .platform small {
      font-size: 11px;
    }
    .platform .lucide {
      width: 16px;
    }
    .phones {
      width: min(96%, 47vh, 390px);
      justify-self: center;
    }
  }
  @media (max-width: 360px) {
    .platform .push {
      display: none;
    }
  }
</style>
