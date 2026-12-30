import { shallowRef } from 'vue'

export const md = shallowRef<typeof import('@dawnim/laravel-admin/editor')>()
export async function loadMarkdown() {
  md.value ??= await import('@dawnim/laravel-admin/editor')
}
