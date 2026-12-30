<script setup lang="ts">
  import { computed } from 'vue'
  import { useData, withBase } from 'vitepress'
  import desktop from '../../images/forum-desktop.webp'
  import mobile from '../../images/forum-mobile.webp'
  import chat from '../../images/forum-chat.webp'
  import layouts from '../../images/forum-layouts.webp'
  import dashboard from '../../images/admin-dashboard.webp'
  import topics from '../../images/admin-topics.webp'
  import permissions from '../../images/admin-permissions.webp'
  import service from '../../images/admin-service.webp'
  import queues from '../../images/admin-queues.webp'

  const { lang } = useData()
  const locale = computed(() => (lang.value === 'en' ? 'en' : 'zh'))
  const galleries = [
    {
      id: 'forum',
      title: { zh: '青屿社区', en: 'TealIsle Community' },
      description: {
        zh: '青屿，互联网里的一座小岛。',
        en: 'TealIsle, a little island on the internet.'
      },
      images: [
        { src: desktop, width: 2496, height: 1442, zh: '电脑端', en: 'Desktop' },
        { src: mobile, width: 2732, height: 1806, zh: '手机端', en: 'Mobile' },
        { src: chat, width: 2732, height: 1806, zh: '聊天广场', en: 'Chat plaza', short: { zh: '聊天', en: 'Chat' } },
        { src: layouts, width: 2590, height: 1836, zh: '朋友圈动态展示', en: 'Photo feed', short: { zh: '动态', en: 'Feed' } }
      ]
    },
    {
      id: 'admin',
      title: { zh: '管理后台', en: 'Admin panel' },
      description: {
        zh: '审核社区内容、分配角色权限，查看服务状态和队列积压。',
        en: 'Moderate discussions, assign roles and monitor servers and queues.'
      },
      images: [
        { src: dashboard, width: 3024, height: 2126, zh: '工作概览', en: 'Dashboard', short: { zh: '概览', en: 'Stats' } },
        { src: topics, width: 3000, height: 1870, zh: '主题管理', en: 'Topics', short: { zh: '主题', en: 'Topics' } },
        { src: permissions, width: 2920, height: 1800, zh: '角色权限', en: 'Role permissions', short: { zh: '权限', en: 'Roles' } },
        { src: service, width: 3520, height: 1592, zh: '服务监控', en: 'Server health', short: { zh: '服务', en: 'Server' } },
        { src: queues, width: 3620, height: 1592, zh: '队列监控', en: 'Queues', short: { zh: '队列', en: 'Queues' } }
      ]
    }
  ]
  const books = [
    {
      page: 'server',
      name: 'Laravel Go Server',
      zh: '注册接口与设置访问权限',
      en: 'Register routes and set permissions.'
    },
    {
      page: 'admin',
      name: 'Laravel Admin',
      zh: '配置版块列表与编辑表单',
      en: 'Build a board list and edit form.'
    },
    {
      page: 'forum',
      name: 'Laravel Simple',
      zh: '发帖、回复与消息通知',
      en: 'Explore posts, replies and notifications.'
    },
    {
      page: 'mobile',
      name: 'Capacitor · Taro 4',
      zh: '构建 App 与微信小程序',
      en: 'Build mobile apps and the WeChat Mini Program.'
    }
  ]
</script>

<template>
  <div class="home-stack">Go 1.27+ · Vue 3 · Capacitor · Taro 4 · MIT</div>
  <section class="showcase vp-raw">
    <div
      v-for="group in galleries"
      :key="group.id"
      class="previews"
      role="group"
      :aria-labelledby="group.id + '-title'"
      :style="{ '--count': group.images.length }"
    >
      <div>
        <h2 :id="group.id + '-title'">{{ group.title[locale] }}</h2>
        <p>{{ group.description[locale] }}</p>
      </div>
      <template v-for="(preview, i) in group.images" :key="preview.src">
        <input
          :id="group.id + '-' + i"
          class="visually-hidden"
          type="radio"
          :name="group.id + '-preview'"
          :aria-label="preview[locale]"
          :checked="i === 0"
        />
        <label :for="group.id + '-' + i">
          <span>{{ preview[locale] }}</span>
          <span v-if="'short' in preview" class="compact">{{ preview.short[locale] }}</span>
        </label>
        <a
          :href="preview.src"
          target="_blank"
          rel="noopener"
          :aria-label="locale === 'en' ? 'Open ' + preview.en + ' preview' : '查看' + preview.zh + '原图'"
          :data-loading="locale === 'en' ? 'Loading preview…' : '正在加载预览…'"
        >
          <img
            :src="preview.src"
            :alt="preview[locale]"
            :width="preview.width"
            :height="preview.height"
            :loading="i === 0 && group.id === 'forum' ? 'eager' : 'lazy'"
            decoding="async"
          />
        </a>
      </template>
    </div>
    <div class="books">
      <a
        v-for="book in books"
        :key="book.page"
        :href="withBase((locale === 'en' ? '/en' : '') + '/guide/' + book.page + '.html')"
      >
        <strong>{{ book.name }} <span>→</span></strong>
        {{ book[locale] }}
      </a>
    </div>
  </section>
</template>

<style scoped>
  .showcase {
    width: min(1080px, 90%);
    margin: 0 auto;
    padding-top: 30px;
    border-top: 1px solid var(--vp-c-divider);
  }
  .showcase h2 {
    padding: 0;
    margin: 0;
    border: 0;
    font-size: 26px;
    font-weight: 650;
    line-height: 1.4;
  }
  p,
  .books a {
    text-decoration: none;
    font-size: 15px;
    color: var(--vp-c-text-2);
  }
  .showcase p {
    margin: 6px 0 0;
  }
  .previews {
    position: relative;
    display: grid;
    grid-template-columns: minmax(0, 1fr) repeat(var(--count), auto);
    align-items: center;
    row-gap: 24px;
  }
  .previews + .previews {
    margin-top: 44px;
    padding-top: 36px;
    border-top: 1px solid var(--vp-c-divider);
  }
  .previews > div {
    padding-right: 20px;
  }
  .previews input {
    grid-row: 1 / 2;
  }
  .previews label {
    padding: 4px 0;
    background: var(--vp-c-bg-soft);
    cursor: pointer;
    text-align: center;
    white-space: nowrap;
  }
  .previews label:first-of-type {
    padding-left: 4px;
    border-radius: 12px 0 0 12px;
  }
  .previews label:last-of-type {
    padding-right: 4px;
    border-radius: 0 12px 12px 0;
  }
  .previews span {
    display: block;
    padding: 6px 14px;
    border-radius: 9px;
    color: var(--vp-c-text-2);
    font-size: 14px;
    font-weight: 550;
  }
  .previews .compact {
    display: none;
  }
  .previews input:focus-visible + label span {
    outline: 2px solid var(--vp-c-brand-1);
  }
  .previews input:checked + label span {
    background: var(--vp-c-bg);
    color: var(--vp-c-brand-1);
    box-shadow: 0 1px 5px #172b2b15;
  }
  .previews a {
    display: none;
    order: 1;
    grid-column: 1 / -1;
    position: relative;
    isolation: isolate;
    overflow: hidden;
    border-radius: 14px;
    border: 1px solid var(--vp-c-divider);
    box-shadow: 0 12px 38px #123e3610;
    cursor: zoom-in;
  }
  .previews input:checked + label + a {
    display: block;
  }
  .previews a::before {
    content: attr(data-loading);
    position: absolute;
    inset: 0;
    z-index: -1;
    display: grid;
    place-items: center;
    color: var(--vp-c-text-2);
    background: var(--vp-c-bg-soft);
  }
  .previews img {
    width: 100%;
  }
  .books {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 20px;
    margin: 38px auto;
  }
  .books strong {
    display: block;
    font-size: 18px;
    margin-bottom: 6px;
    color: var(--vp-c-text-1);
  }
  .books span,
  .books a:hover strong {
    color: var(--vp-c-brand-1);
  }
  @media (max-width: 959px) {
    .showcase {
      width: 100%;
    }
    .previews {
      grid-template-columns: repeat(var(--count), auto);
      row-gap: 16px;
    }
    .previews > div {
      grid-column: 1 / -1;
      padding-right: 0;
    }
    .previews input {
      grid-row: 2 / 3;
    }
    .previews span {
      padding: 6px 1.5vw;
    }
    .books {
      grid-template-columns: repeat(2, 1fr);
    }
    .previews + .previews {
      margin-top: 28px;
      padding-top: 24px;
    }
  }
  @media (max-width: 540px) {
    .books {
      grid-template-columns: 1fr;
    }
    .previews span:not(:last-child) {
      display: none;
    }
    .previews .compact {
      display: block;
      padding: 6px 2px;
    }
  }
</style>
