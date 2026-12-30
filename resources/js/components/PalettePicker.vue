<script setup lang="ts">
  import { Check } from 'lucide-vue-next'
  import { palette, palettes } from '../theme'
  import { t } from '../i18n'
</script>

<template>
  <div class="palette row" role="group" :aria-label="t('主题色')">
    <span>{{ t('主题色') }}</span>
    <button
      v-for="color in palettes"
      :key="color.name"
      type="button"
      :aria-label="t(color.label)"
      :title="t(color.label)"
      :aria-pressed="palette === color.name"
      :style="{ '--swatch': color.light }"
      @click="palette = color.name"
    >
      <Check v-if="palette === color.name" />
    </button>
  </div>
</template>

<style scoped>
  .palette {
    gap: 4px;
  }
  span {
    margin-right: 10px;
  }
  button {
    position: relative;
    width: 34px;
    height: 34px;
    border-radius: 50%;
    background: var(--swatch);
    border: 5px solid var(--panel);
  }
  button[aria-pressed='true'],
  button:hover {
    box-shadow:
      inset 0 0 0 2px var(--panel),
      0 0 0 1.5px var(--swatch);
    border-width: 2px;
  }
  svg.lucide {
    color: white;
    stroke-width: 2.6;
    width: 15px;
  }
  .pop .palette {
    padding: 8px;
    border-block: 1px solid var(--line);
    margin-block: 7px;
  }
  .pop .palette span {
    display: none;
  }
</style>
