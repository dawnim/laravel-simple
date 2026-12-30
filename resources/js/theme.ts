import { computed, ref, watch } from 'vue'
import logo from '../../public/pwa/island.svg?raw'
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
    const icon = document.querySelector<HTMLLinkElement>('link[rel="icon"][type="image/svg+xml"]')
    if (icon) icon.href = island.value
    const color = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')
    if (color) color.content = light
  },
  { immediate: true }
)
watch(palette, (value) => localStorage.setItem('bbs.palette', value))
