import { computed, ref, watch } from 'vue'
import logo from '../../public/pwa/island.svg?raw'
import bay from './images/bay.svg?raw'
import palettes from './palettes.json'

export { palettes }
const root = document.documentElement
export const palette = ref(localStorage.getItem('bbs.palette') || palettes[0].name)
const selected = computed(() => palettes.find((p) => p.name === palette.value) ?? palettes[0])
export const island = computed(
  () => 'data:image/svg+xml,' + encodeURIComponent(logo.replace('#0b8975', selected.value.light))
)

watch(
  selected,
  ({ name, light, dark }) => {
    root.dataset.palette = name
    root.style.setProperty('--accent-light', light)
    root.style.setProperty('--accent-dark', dark)
    root.style.setProperty('--island', `url("${island.value}")`)
    // 背景图片不会继承页面的 CSS 变量，给个人主页的海湾插画配一套透明底色。
    const scene = bay.replace(
      '<svg ',
      `<svg style="--sky:transparent;--dawn:transparent;--sun:#ffbc62;--foam:white;--star:transparent;--coast:${light};--fill:${light};--secondary:${light};--water:${light}60;--wash:transparent" `
    )
    root.style.setProperty('--bay', `url("data:image/svg+xml,${encodeURIComponent(scene)}")`)
    const icon = document.querySelector<HTMLLinkElement>('link[rel="icon"][type="image/svg+xml"]')
    if (icon) icon.href = island.value
    const color = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')
    if (color) color.content = light
  },
  { immediate: true }
)
watch(palette, (value) => localStorage.setItem('bbs.palette', value))
