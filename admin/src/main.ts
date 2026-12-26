import type { Component } from 'vue'
import { createAdmin } from '@dawnim/laravel-admin'
import '@dawnim/laravel-admin/style.css'
import { community } from './views/bbs/locale'

const env = import.meta.env

const pages = import.meta.glob<{ default: Component }>('./views/**/*.vue')

createAdmin({
  messages: {
    en: {
      ...community,
      文章管理: 'Articles',
      文章: 'Article'
    }
  },
  pages: Object.fromEntries(
    Object.entries(pages).map(([path, load]) => [path.slice('./views'.length, -'.vue'.length), load])
  ),
  baseURL: '/admin',
  reverb: {
    key: env.VITE_REVERB_APP_KEY,
    host: env.VITE_REVERB_HOST,
    port: Number(env.VITE_REVERB_PORT),
    scheme: env.VITE_REVERB_SCHEME
  }
}).mount('#app')
