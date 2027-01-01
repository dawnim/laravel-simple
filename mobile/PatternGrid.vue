<script setup lang="ts">
  import { computed, onBeforeUnmount, shallowRef, watch } from 'vue'
  import { t } from '../resources/js/i18n'

  const props = defineProps<{ disabled?: boolean; invalid?: boolean }>()
  const emit = defineEmits<{ draw: [pattern: string] }>()
  const dots = Array.from({ length: 9 }, (_, i) => ({
    id: i + 1,
    x: (i % 3) * 100 + 50,
    y: Math.floor(i / 3) * 100 + 50
  }))
  const selected = shallowRef<typeof dots>([])
  const tip = shallowRef<DOMPoint>()
  const line = computed(() =>
    [...selected.value, tip.value!].map(({ x, y }) => `${x},${y}`).join(' ')
  )
  let pointer = -1
  let inverse: DOMMatrix
  let gesture: AbortController | undefined

  function cancel() {
    gesture?.abort()
    pointer = -1
    tip.value = undefined
    selected.value = []
  }
  watch(() => props.disabled, cancel)
  onBeforeUnmount(cancel)

  function start(event: PointerEvent) {
    if (props.disabled || !event.isPrimary || event.button !== 0) return
    const grid = event.currentTarget as SVGSVGElement
    grid.setPointerCapture(event.pointerId)
    pointer = event.pointerId
    inverse = grid.getScreenCTM()!.inverse()
    gesture = new AbortController()
    const { signal } = gesture
    window.addEventListener('pointerdown', cancel, { signal, capture: true })
    window.addEventListener('blur', cancel, { signal })
    document.addEventListener('visibilitychange', cancel, { signal })
    move(event)
  }

  function move(event: PointerEvent) {
    if (pointer !== event.pointerId) return
    const point = new DOMPoint(event.clientX, event.clientY).matrixTransform(inverse)
    const from = tip.value ?? point
    const dx = point.x - from.x,
      dy = point.y - from.y
    // 快速划动时，沿两次事件间的轨迹依次取点，避免跳过中间的点。
    const steps = Math.max(1, Math.ceil(Math.hypot(dx, dy) / 12))
    for (let i = 1; i <= steps; i++) {
      const x = from.x + (dx * i) / steps,
        y = from.y + (dy * i) / steps
      const hit = dots.find((d) => Math.hypot(x - d.x, y - d.y) < 29)
      if (!hit || selected.value.includes(hit)) continue
      selected.value = [...selected.value, hit]
    }
    tip.value = point
    if (event.type === 'pointerup') {
      const pattern = selected.value.map((d) => d.id).join('')
      cancel()
      if (pattern) emit('draw', pattern)
    }
  }
</script>
<template>
  <svg
    class="pattern-grid"
    :class="{ invalid: invalid && !tip }"
    viewBox="0 0 300 300"
    :aria-label="t('绘制图案')"
    :aria-disabled="disabled"
    @contextmenu.prevent
    @pointerdown.prevent="start"
    @pointermove="move"
    @pointerup="move"
    @pointercancel="cancel"
    @lostpointercapture="cancel"
  >
    <polyline
      v-if="selected.length"
      :points="line"
      fill="none"
      stroke="currentColor"
      stroke-width="5"
      stroke-linecap="round"
      stroke-linejoin="round"
      opacity=".65"
    />
    <g
      v-for="dot in dots"
      :key="dot.id"
      :transform="`translate(${dot.x} ${dot.y})`"
      :class="{ picked: selected.includes(dot) }"
    >
      <circle
        r="23"
        stroke="currentColor"
        stroke-opacity=".23"
        fill="var(--panel)"
        fill-opacity=".42"
      />
      <circle r="6" />
    </g>
  </svg>
</template>
<style scoped>
  .pattern-grid {
    display: block;
    width: 100%;
    aspect-ratio: 1;
    touch-action: none;
    user-select: none;
    -webkit-touch-callout: none;
    color: var(--accent);
    cursor: crosshair;
  }
  .pattern-grid[aria-disabled='true'] {
    opacity: 0.55;
    cursor: default;
  }
  .pattern-grid > * {
    pointer-events: none;
  }
  g {
    color: var(--accent);
    color: color-mix(in srgb, var(--accent) 70%, var(--secondary));
    fill: currentColor;
  }
  .picked {
    color: var(--accent);
  }
  .picked circle:first-child {
    fill: currentColor;
    stroke-opacity: 0.65;
    fill-opacity: 0.19;
  }
  .invalid g {
    color: var(--danger);
  }
</style>
