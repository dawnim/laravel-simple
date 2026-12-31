import { readdirSync, readFileSync, statSync, writeFileSync } from 'node:fs'
import { posix, relative } from 'node:path'
import { slug } from 'github-slugger'
import { defineConfig, type DefaultTheme } from 'vitepress'

const base = process.env.DOCS_BASE || '/'
const baseURL = new URL(base, process.env.DOCS_ORIGIN || 'https://docs.tealisle.com').href
const frameworks: Record<string, string> = {
  'laravel-go': 'Laravel Go',
  'laravel-php': 'Laravel PHP',
  'laravel-rust': 'Laravel Rust',
  capacitor: 'Capacitor'
}

// README是唯一目录来源，官网与GitHub Pages共用同一份导航。
function sidebar(file: string): DefaultTheme.SidebarItem[] {
  const items: DefaultTheme.SidebarItem[] = []
  const index = readFileSync(new URL(`../${file}`, import.meta.url), 'utf8')
  for (const [, section, label, link] of index.matchAll(
    /^## (.+)$|^(?:-|\|) \[([^\]]+)\]\(([^)]+\.md)\)/gm
  )) {
    if (section) items.push({ text: section, items: [] })
    else
      items
        .at(-1)!
        .items!.push({
          text: label,
          link: `/${posix.join(posix.dirname(file), link).slice(0, -3)}`
        })
  }
  if (file.includes('capacitor/')) items.forEach((item) => (item.collapsed = true))
  return items
}

function navigation(english = false): DefaultTheme.Config {
  const prefix = english ? '/en' : ''
  const text = (zh: string, en: string) => (english ? en : zh)
  const page = (zh: string, en: string, path: string) => ({
    text: text(zh, en),
    link: `${prefix}/${path}`
  })
  const references = Object.entries(frameworks).map(([key, label]) => ({
    text: label,
    link: `${prefix}/${key}/`
  }))
  return {
    nav: [
      page('开发手册', 'Guide', 'README'),
      page('框架功能', 'Features', 'guide/features'),
      page('青屿社区', 'Community', 'guide/forum'),
      page('移动开发', 'Mobile', 'guide/mobile'),
      { text: text('技术参考', 'Reference'), items: references }
    ],
    sidebar: {
      ...Object.fromEntries(
        references.map((item) => [item.link, [item, ...sidebar(item.link.slice(1) + 'index.md')]])
      ),
      [`${prefix}/`]: [
        page('文档导航', 'Overview', 'README'),
        ...sidebar(`${english ? 'en/' : ''}README.md`)
      ]
    },
    editLink: {
      text: text('查看源文件', 'View source'),
      pattern: 'https://github.com/dawnim/laravel-simple/blob/main/docs/:path'
    },
    outline: { level: [2, 3], label: text('本页目录', 'On this page') },
    docFooter: { prev: text('上一篇', 'Previous page'), next: text('下一篇', 'Next page') },
    sidebarMenuLabel: text('菜单', 'Menu'),
    returnToTopLabel: text('返回顶部', 'Return to top'),
    skipToContentLabel: text('跳转至正文', 'Skip to content'),
    darkModeSwitchLabel: text('切换主题', 'Appearance'),
    lightModeSwitchTitle: text('切换至亮色', 'Switch to light theme'),
    darkModeSwitchTitle: text('切换至暗色', 'Switch to dark theme'),
    langMenuLabel: text('切换语言', 'Change language'),
    footer: {
      message: `<a href="https://github.com/dawnim/laravel-simple">GitHub</a> · <a href="${base}licenses/dawn.txt">Dawn</a> · <a href="https://github.com/dawnim/laravel-simple/blob/main/LICENSE">MIT</a>`
    }
  }
}

export default defineConfig({
  lang: 'zh-CN',
  title: '青屿Admin',
  description: '使用 Laravel Go 和 Vue 3 开发管理后台与社区网站，通过 Capacitor 构建 iOS 和 Android 应用，用 Taro 4 开发微信小程序。',
  base,
  outDir: '../public/docs',
  srcExclude: ['public/**'],
  buildConcurrency: 6,
  metaChunk: true,
  buildEnd({ outDir }) {
    const index = ['# TealIsle Admin']
    const full: string[] = []
    for (const prefix of ['', 'en/']) {
      const guide = readFileSync(new URL(`../${prefix}README.md`, import.meta.url), 'utf8')
      index.push('', prefix ? '## English' : '## 中文')
      index.push(`- [${prefix ? 'Install' : '安装指南'}](${baseURL}${prefix}install.md)`)
      full.push(readFileSync(new URL(`../public/${prefix}install.md`, import.meta.url), 'utf8'))
      for (const [, title, file] of guide.matchAll(/^\| \[([^\]]+)\]\((guide\/[\w-]+\.md)\)/gm)) {
        index.push(`- [${title}](${baseURL}${prefix}${file.replace(/\.md$/, '.html')})`)
        full.push(readFileSync(new URL(`../${prefix}${file}`, import.meta.url), 'utf8'))
      }
    }
    writeFileSync(outDir + '/llms.txt', index.join('\n') + '\n')
    writeFileSync(outDir + '/llms-full.txt', full.join('\n\n'))

    // 发布时核对上传是否完整，并区分文档产物和站点自行维护的文件。
    const files: Record<string, number> = {}
    for (const entry of readdirSync(outDir, { recursive: true, withFileTypes: true })) {
      if (!entry.isFile()) continue
      const path = posix.join(relative(outDir, entry.parentPath).replaceAll('\\', '/'), entry.name)
      files[path] = statSync(outDir + '/' + path).size
    }
    writeFileSync(outDir + '/manifest.json', JSON.stringify({ base, files }))
  },
  // 首页优先加载预览图。
  shouldPreload(link, page) {
    if (page !== 'index.md' && page !== 'en/index.md') return true
    return /\/(framework|theme)\.|\.lean\.js$/.test(link)
  },
  vite: {
    resolve: { dedupe: ['vue'] },
    optimizeDeps: { include: ['mermaid', 'vant/es/image-preview', 'element-plus/es/components/image-viewer/index.mjs'] }
  },
  ignoreDeadLinks: ['http://localhost:8000', 'http://localhost:8025', 'http://localhost:3550'],
  transformPageData(page) {
    const path = page.relativePath.replace(/^en\//, '')
    const name = frameworks[path.split('/')[0]]
    if (name) return { titleTemplate: `:title | ${name}` }
  },
  locales: {
    root: { label: '简体中文', lang: 'zh-CN', themeConfig: navigation() },
    en: {
      label: 'English',
      lang: 'en',
      title: 'TealIsle Admin',
      description: 'Build an admin panel and a community website with Laravel Go and Vue 3. Use Capacitor for iOS and Android and Taro 4 for WeChat Mini Programs.',
      themeConfig: navigation(true)
    }
  },
  head: [
    [
      'link',
      {
        rel: 'icon',
        type: 'image/svg+xml',
        href: `${base}logo.svg`
      }
    ]
  ],
  markdown: {
    anchor: { slugify: slug },
    toc: { slugify: slug },
    languageAlias: { env: 'dotenv', cron: 'shellscript' },
    config(md) {
      // Laravel's table of contents uses named anchors. VitePress scrolls to IDs.
      md.core.ruler.before('block', 'laravel-anchors', (state) => {
        if (!/(?:^|\/)laravel-(?:go|rust|php)\//.test(state.env.relativePath || '')) return
        if (state.env.relativePath.includes('laravel-php/')) {
          state.src = state.src
            .replace(/^# (.+)$/m, '# $1 {#page-title}')
            .replace(/<style>[\s\S]*?<\/style>/g, '')
            .replace(/ \{\.collection-method[^}]*\}$/gm, '')
        }
        state.src = state.src
          .replace(/^<a name="([\w.-]+)"><\/a>\n+(#{1,6} .+)$/gm, '$2 {#$1}')
          .replace(/^<a name="([\w.-]+)"><\/a>$/gm, '<a id="$1"></a>')
      })
      md.core.ruler.after('inline', 'laravel-php-links', (state) => {
        if (!state.env.relativePath?.includes('laravel-php/')) return
        for (const token of state.tokens.flatMap((token) => token.children || [])) {
          if (token.type !== 'link_open') continue
          const href = decodeURI(token.attrGet('href')!)
          const local = href.match(/^\/docs\/\{\{version\}\}\/([\w-]+)(#.*)?$/)
          if (local)
            token.attrSet(
              'href',
              ('./' + local[1] + '.md' + (local[2] || '')).replace(
                'ai-sdk.md#tool-input-schemas',
                'ai-sdk.md#tools'
              )
            )
          else if (href.startsWith('/') && !href.startsWith('/licenses/'))
            token.attrSet('href', 'https://laravel.com' + href)
        }
      })
      const indentedCode = md.renderer.rules.code_block!
      md.renderer.rules.code_block = (...args) => {
        if (args[3].relativePath?.includes('laravel-php/')) args[0][args[1]].attrSet('v-pre', '')
        return indentedCode(...args)
      }
      const inlineCode = md.renderer.rules.code_inline!
      md.renderer.rules.code_inline = (...args) => {
        const token = args[0][args[1]]
        if (token.content.includes('{{')) token.attrSet('v-pre', '')
        return inlineCode(...args)
      }
      const fence = md.renderer.rules.fence!
      md.renderer.rules.fence = (...args) => {
        const [tokens, index, , env] = args
        const block = tokens[index]
        if (block.info.trim() === 'mermaid') {
          return `<Diagram source="${encodeURIComponent(block.content)}" />`
        }
        if (env.relativePath?.includes('laravel-php/')) {
          const label = md.utils.escapeHtml(block.info.replace(' tab=', ' · '))
          return `<div class="language-php"><button title="Copy Code" class="copy"></button><span class="lang">${label}</span><pre v-pre><code>${md.utils.escapeHtml(block.content)}</code></pre></div>`
        }
        return fence(...args)
      }
    }
  },
  themeConfig: {
    logo: '/logo.svg',
    socialLinks: [
      {
        icon: 'github',
        link: 'https://github.com/dawnim/laravel-simple'
      }
    ],
    search: {
      provider: 'local',
      options: {
        miniSearch: {
          options: {
            tokenize(text) {
              return Array.from(
                new Intl.Segmenter('zh-CN', {
                  granularity: 'word'
                }).segment(text)
              )
                .filter((part) => part.isWordLike)
                .map((part) => part.segment)
            }
          }
        },
        locales: {
          root: {
            translations: {
              button: {
                buttonText: '搜索文档',
                buttonAriaLabel: '搜索文档'
              },
              modal: {
                displayDetails: '显示详情',
                resetButtonTitle: '清除搜索',
                backButtonTitle: '关闭搜索',
                noResultsText: '没有找到相关内容',
                footer: { selectText: '选择', navigateText: '切换', closeText: '关闭' }
              }
            }
          }
        }
      }
    }
  }
})
