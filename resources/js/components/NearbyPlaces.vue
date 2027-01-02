<script setup lang="ts">
  import { onMounted, onBeforeUnmount, ref } from 'vue'
  import { LocateFixed, MapPin, X } from 'lucide-vue-next'
  import { locale, t } from '../i18n'
  import { device } from '../platform'
  import { reportError } from '../activity'

  const emit = defineEmits<{ select: [name: string]; close: [] }>()
  const dialog = ref<HTMLDialogElement>()
  const local = ref('')
  const places = ref(new Map<string, string>())
  const status = ref('定位中…')
  const controller = new AbortController()
  onBeforeUnmount(() => controller.abort())

  onMounted(async () => {
    dialog.value!.showModal()
    const options = { enableHighAccuracy: true, timeout: 15000, maximumAge: 30000 }
    let position
    try {
      position = device.app
        ? await device.app.position(options, controller.signal)
        : await new Promise<GeolocationPosition>((resolve, reject) =>
            navigator.geolocation.getCurrentPosition(resolve, reject, options)
          )
    } catch (error) {
      const code = String((error as { code: string | number }).code)
      if (!dialog.value?.open || code === 'cancelled') return dialog.value?.close()
      if (['1', 'OS-PLUG-GLOC-0003', 'OS-PLUG-GLOC-0008'].includes(code))
        status.value = '未获定位权限，请允许定位或手动填写'
      else if (code === '3' || code === 'OS-PLUG-GLOC-0010') {
        reportError('location_timeout')
        status.value = '定位超时，请稍后重试或手动填写'
      } else if (['OS-PLUG-GLOC-0007', 'OS-PLUG-GLOC-0009', 'OS-PLUG-GLOC-0017'].includes(code))
        status.value = '请开启系统定位或手动填写'
      else {
        reportError('location_unavailable')
        status.value = '无法获取位置，请手动填写'
      }
      return
    }
    if (!dialog.value?.open) return
    const { latitude, longitude } = position.coords
    status.value = '正在查询附近地点…'
    // 系统地址和附近地点可独立返回，任一服务失败仍能选用另一方的结果。
    device.app
      ?.place(latitude, longitude)
      .then((address) => (local.value = address))
      .catch(() => {})

    const timeout = setTimeout(() => controller.abort(), 7000)
    try {
      const url = new URL(import.meta.env.VITE_PHOTON_URL || 'https://photon.komoot.io/reverse')
      if (url.protocol !== 'https:' && !['localhost', '127.0.0.1'].includes(url.hostname))
        throw new Error()
      const params = url.searchParams
      params.set('lat', latitude.toFixed(3))
      params.set('lon', longitude.toFixed(3))
      params.set('radius', '1.5')
      params.set('limit', '20')
      params.set('lang', locale.value.startsWith('en') ? 'en' : 'default')
      for (const tag of [
        'amenity',
        'shop',
        'tourism',
        'historic',
        'leisure',
        'public_transport',
        'railway',
        'office',
        'place'
      ])
        params.append('osm_tag', tag)
      const response = await fetch(url, {
        signal: controller.signal,
        credentials: 'omit',
        referrerPolicy: 'no-referrer',
        cache: 'no-store'
      })
      if (!response.ok) throw new Error()
      const { features } = await response.json()
      for (const { properties: p } of features) {
        // 直辖市的 city 可能是区名，市名在 state。
        const city = p.state?.endsWith('市') ? p.state : p.city || p.county || p.district || p.state
        const district = p.city && p.city !== city ? p.city : p.district
        const area = [...new Set([city, district].filter(Boolean))].join('·')
        if (!places.value.size && area) places.value.set(area, '')
        if (!p.name) continue
        const name = city && !p.name.startsWith(city) ? `${city}·${p.name}` : p.name
        if (places.value.has(name)) continue
        const detail = [district, p.street].filter((s) => s && !name.includes(s))
        places.value.set(name, detail.join(' · '))
      }
      status.value = places.value.size ? '' : '附近没有可选地点，可以手动填写'
    } catch {
      if (dialog.value?.open) reportError('place_lookup')
      status.value = '附近地点暂时不可用，可以手动填写'
    } finally {
      clearTimeout(timeout)
    }
  })

  function choose(name: string) {
    emit('select', Array.from(name).slice(0, 80).join(''))
    dialog.value!.close()
  }
</script>
<template>
  <dialog
    ref="dialog"
    class="panel nearby"
    :aria-label="t('附近地点')"
    @click.self="dialog?.close()"
    @close="emit('close')"
  >
    <header class="row">
      <h3>{{ t('附近地点') }}</h3>
      <button class="round push" :aria-label="t('关闭')" @click="dialog?.close()"><X /></button>
    </header>
    <div class="choices">
      <button v-if="local" class="accent" @click="choose(local)"><LocateFixed />{{ local }}</button>
      <template v-for="[name, detail] in places" :key="name">
        <button v-if="name !== local" @click="choose(name)">
          <MapPin />
          <span
            >{{ name }}<small v-if="detail">{{ detail }}</small></span
          >
        </button>
      </template>
      <p v-if="status" class="quiet" role="status">{{ t(status) }}</p>
    </div>
    <footer v-if="places.size" class="quiet">
      Photon ·
      <a href="https://www.openstreetmap.org/copyright" target="_blank" rel="noopener noreferrer"
        >© OpenStreetMap contributors</a
      >
    </footer>
  </dialog>
</template>
<style scoped>
  .nearby[open] {
    padding: 0;
    width: min(420px, 94vw);
    max-height: 75dvh;
    display: flex;
    flex-direction: column;
  }
  /* 单独合成海湾插画，避免 Android WebView 将遮罩裁到地点列表上。 */
  .nearby::before {
    transform: translateZ(0);
  }
  header {
    padding: 12px 14px 10px 20px;
  }
  .choices {
    overflow-y: auto;
    overscroll-behavior: contain;
  }
  .choices button {
    width: 100%;
    padding: 12px 20px;
    justify-content: flex-start;
    gap: 12px;
    text-align: left;
    font-size: 15px;
    overflow-wrap: anywhere;
    border-top: 1px solid var(--line);
  }
  @media (hover: hover) {
    .choices button:hover {
      background: var(--wash);
    }
  }
  .choices svg {
    color: var(--accent);
  }
  .choices span,
  .choices small {
    min-width: 0;
    text-overflow: ellipsis;
    white-space: nowrap;
    overflow: hidden;
  }
  .choices small {
    display: block;
    margin-top: 2px;
  }
  .choices p {
    padding: 30px 18px;
    text-align: center;
  }
  footer {
    padding: 10px;
    text-align: center;
    font-size: 12px;
    border-top: 1px solid var(--line);
  }
</style>
