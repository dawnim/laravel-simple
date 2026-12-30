import type { Component } from 'vue'
import { createAdmin } from '@dawnim/laravel-admin'
import '@dawnim/laravel-admin/style.css'
import { community } from './views/bbs/locale'
import { reverb } from './reverb'

const pages = import.meta.glob<{ default: Component }>('./views/**/*.vue')

createAdmin({
  messages: { en: community },
  pages: Object.fromEntries(
    Object.entries(pages).map(([path, load]) => [path.slice('./views'.length, -'.vue'.length), load])
  ),
  baseURL: '/admin',
  reverb: reverb ?? undefined
}).mount('#app')
