import { onBeforeUnmount, toValue } from 'vue'
import { requestBlob } from '@dawnim/laravel-admin'
import { enhanceMarkdown, renderMarkdown } from '@dawnim/laravel-admin/editor'

export function useImages(base: string | (() => string)) {
  const urls = new Map<string, Promise<string>>()
  let controller = new AbortController()
  function loadImage(id: number, full = false, upload = false) {
    const path = upload
      ? '/attachments/' + id + '/download'
      : toValue(base) + '/attachments/' + id + (full ? '' : '?thumb=1')
    if (!urls.has(path))
      urls.set(path, requestBlob(path, controller.signal).then(URL.createObjectURL))
    return urls.get(path)!
  }
  const observer = new IntersectionObserver((entries) => {
    for (const { target, isIntersecting } of entries) {
      if (!isIntersecting) continue
      observer.unobserve(target)
      const image = target as HTMLImageElement
      const { ref, attachment } = image.dataset
      loadImage(Number(ref || attachment), false, !!attachment).then(
        (src) => (image.src = src),
        () => image.classList.add('md-image-broken')
      )
    }
  })
  function clearImages() {
    observer.disconnect()
    controller.abort()
    controller = new AbortController()
    for (const url of urls.values()) url.then(URL.revokeObjectURL, () => {})
    urls.clear()
  }
  onBeforeUnmount(clearImages)
  const options = {
    mediaUploader: undefined,
    render: (text: string) => renderMarkdown(text, { privateAttachments: true }),
    enhance(root: HTMLElement, locale: 'zh' | 'en') {
      observer.disconnect()
      enhanceMarkdown(root, locale)
      for (const image of root.querySelectorAll('img[data-ref], img[data-attachment]'))
        observer.observe(image)
    }
  }
  return { options, loadImage, clearImages }
}
