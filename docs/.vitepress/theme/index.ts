import DefaultTheme from 'vitepress/theme'
import type { Theme } from 'vitepress'
import Diagram from './Diagram.vue'
import Install from './Install.vue'
import Showcase from './Showcase.vue'
import './style.css'

export default {
  extends: DefaultTheme,
  enhanceApp({ app }) {
    app.component('Diagram', Diagram)
    app.component('Install', Install)
    app.component('Showcase', Showcase)
  }
} satisfies Theme
