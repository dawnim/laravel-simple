const { icons } = require('@iconify-json/ri/icons.json')

// 只打包界面和版块用到的图标。自定义版块图标可在构建时追加。
const actions = {
  home: 'home-5-line',
  grid: 'layout-grid-line',
  plus: 'add-line',
  chat: 'chat-3-line',
  user: 'user-3-line',
  location: 'map-pin-line',
  edit: 'edit-line',
  search: 'search-line',
  'arrow-left': 'arrow-left-line',
  right: 'arrow-right-s-line',
  down: 'arrow-down-s-line',
  send: 'send-plane-line',
  image: 'image-line',
  folder: 'folder-image-line',
  paperclip: 'attachment-2',
  smile: 'emotion-line',
  keyboard: 'keyboard-line',
  'more-horizontal': 'more-line',
  close: 'close-line',
  check: 'check-line',
  read: 'check-double-line',
  speaker: 'megaphone-line',
  bookmark: 'bookmark-line',
  heart: 'heart-line',
  eye: 'eye-line',
  share: 'share-2-line',
  settings: 'settings-4-line',
  hash: 'hashtag',
  camera: 'camera-line',
  remove: 'delete-bin-6-line',
  link: 'links-line'
}
const boards = [
  'discuss-line',
  'chat-3-line',
  'article-line',
  'github-fill',
  'book-open-line',
  'gamepad-line',
  'hashtag',
  'camera-line',
  'film-line',
  'heart-line',
  'code-s-slash-line',
  'lightbulb-line',
  'music-2-line',
  'planet-line',
  'landscape-line',
  'quill-pen-line',
  'group-line',
  'question-answer-line',
  'chat-smile-2-line',
  'gallery-line',
  'fire-line',
  'megaphone-line',
  'notification-line',
  'star-line',
  'briefcase-line',
  'compass-3-line',
  'palette-line',
  ...(process.env.TARO_APP_BOARD_ICONS || '').split(',').filter(Boolean)
]
const selected = { ...actions, ...Object.fromEntries(boards.map((name) => ['ri:' + name, name])) }

if (process.env.NODE_ENV === 'production' && !process.env.TARO_APP_SITE_URL)
  throw new Error('请在 mini/.env.local 中设置 TARO_APP_SITE_URL')
const site = process.env.TARO_APP_SITE_URL || 'http://127.0.0.1:8000'
if (!/^https:\/\//.test(site) && !/^http:\/\/(127\.0\.0\.1|localhost)(:\d+)?$/.test(site))
  throw new Error('TARO_APP_SITE_URL 请使用 HTTPS')

const socket = process.env.TARO_APP_REVERB_URL || site.replace(/^http/, 'ws')
if (site.startsWith('https:') && !socket.startsWith('wss:'))
  throw new Error('TARO_APP_REVERB_URL 请使用 WSS')

module.exports = {
  projectName: 'tealisle',
  sourceRoot: 'src',
  outputRoot: 'dist',
  framework: 'vue3',
  compiler: { type: 'vite', vitePlugins: [] },
  plugins: ['@tarojs/plugin-html'],
  designWidth: 750,
  defineConstants: {
    __ICONS__: JSON.stringify(
      Object.fromEntries(Object.entries(selected).map(([name, icon]) => [name, icons[icon].body]))
    ),
    'process.env.TARO_APP_REVERB_URL': JSON.stringify(socket.replace(/\/$/, '')),
    'process.env.TARO_APP_REVERB_APP_KEY': JSON.stringify(
      process.env.TARO_APP_REVERB_APP_KEY || ''
    ),
    'process.env.TARO_APP_SITE_URL': JSON.stringify(site.replace(/\/$/, ''))
  },
  mini: { postcss: { pxtransform: { enable: false } } },
  h5: {}
}
