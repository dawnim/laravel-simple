import { CapacitorUpdater as updater } from '@capgo/capacitor-updater'
import { h, render } from 'vue'
import Upgrade from './Upgrade.vue'
import { site, type MobileApp } from '../resources/js/platform'
import { locale, t } from '../resources/js/i18n'
import { reportError } from '../resources/js/activity'

const versions = new Intl.Collator('en', { numeric: true })
const semver = /^\d+\.\d+\.\d+$/

export async function updates(platform: MobileApp['platform']) {
  const [{ native, bundle }, rollback] = await Promise.all([
    updater.current(),
    updater.getFailedUpdate()
  ])
  const resourceVersion = bundle.id === 'builtin' ? native : bundle.version
  const ignore = 'bbs.ignore.' + site + '.' + platform
  const key = 'bbs.failed.' + site + '.' + native
  if (rollback?.bundle) {
    localStorage.setItem(key, rollback.bundle.version)
    reportError('update_rollback', rollback.bundle.version)
  }
  const failed = localStorage.getItem(key)

  async function check(manual: boolean) {
    const res = await fetch(site + '/api/bbs/app-update', {
      signal: AbortSignal.timeout(manual ? 10000 : 2000)
    })
    if (!res.ok) throw new Error(res.statusText)
    const policy = await res.json()
    const min = policy[platform + '_min']
    const latest = policy[platform + '_latest']
    const url = policy[platform + '_url']
    const force = semver.test(min) && versions.compare(native, min) < 0
    // 最低版本已提高但最新版本尚未同步时，只要求安装包达到最低版本。
    const validLatest = semver.test(latest) && (!force || versions.compare(latest, min) >= 0)
    const offer =
      validLatest &&
      versions.compare(native, latest) < 0 &&
      (manual || localStorage.getItem(ignore) !== latest)
    const pub = import.meta.env.HOT_PUBLIC_KEY
    const { version, sha256, notes, signature, size } = policy.bundle ?? {}
    const hot =
      policy.enabled &&
      pub &&
      policy.bundle?.site === site &&
      policy.bundle.native === native &&
      semver.test(version) &&
      versions.compare(version, resourceVersion) > 0 &&
      version !== failed

    // 强制升级优先。普通整包提示不阻止兼容的资源更新。
    if (url && (force || (!hot && offer))) {
      const host = document.querySelector('#app-update')!
      render(
        h(Upgrade, {
          native,
          force,
          url: new URL(url, site),
          minimum: force ? min : undefined,
          version: validLatest ? latest : undefined,
          onClose(skip: boolean) {
            if (skip) localStorage.setItem(ignore, latest)
            render(null, host)
          }
        }),
        host
      )
      return ''
    }
    if (!policy.enabled || !pub) return t('暂未开启热更新')
    if (!hot) return version === failed ? t('此版本启动失败，已回滚') : t('已是最新版本')

    // 先校验站点、原生版本、资源版本、文件摘要和说明，再由原生插件核对 ZIP。
    const algorithm = { name: 'RSASSA-PKCS1-v1_5', hash: 'SHA-256' }
    const bytes = (value: string) => Uint8Array.from(atob(value), (c) => c.charCodeAt(0))
    try {
      const publicKey = await crypto.subtle.importKey('spki', bytes(pub), algorithm, false, [
        'verify'
      ])
      const message = new TextEncoder().encode(
        JSON.stringify([site, native, version, sha256, notes])
      )
      if (!(await crypto.subtle.verify(algorithm, publicKey, bytes(signature), message)))
        throw new Error(t('热更新签名无效'))
    } catch (error) {
      reportError('update_verify', version)
      throw error
    }

    if (manual) {
      const prompt = document.querySelector<HTMLDialogElement>('#confirm-update')!
      prompt.querySelector('h3')!.textContent = t('发现资源更新')
      prompt.querySelector('p')!.textContent = t('更新至 v:version 后将重新加载应用。', { version })
      prompt.querySelector('[value=apply]')!.textContent = t('立即更新')
      prompt.querySelector('[value=cancel]')!.textContent = t('取消')
      prompt.returnValue = ''
      prompt.showModal()
      await new Promise((resolve) => prompt.addEventListener('close', resolve, { once: true }))
      if (prompt.returnValue !== 'apply') return ''
    }

    const splash = document.querySelector<HTMLDialogElement>('.forum-start')!
    const stage = splash.querySelector('strong')!
    const progress = splash.querySelector('progress')!
    const detail = splash.querySelector('small')!
    const total = size
      ? ' · ' +
        (size / 1e6).toLocaleString(locale.value, {
          style: 'unit',
          unit: 'megabyte',
          maximumFractionDigits: 2
        })
      : ''
    const label = 'v' + version + total
    const listener = await updater.addListener('updaterEvent', ({ type, data }) => {
      if (type !== 'download' || data.bundle.version !== version) return
      progress.value = data.percent
      detail.textContent = label + ' · ' + data.percent + '%'
      if (data.percent === 100) stage.textContent = t('正在验证资源…')
    })
    stage.textContent = t('正在更新资源')
    progress.value = 0
    detail.textContent = label
    splash.dataset.force = '1'
    splash.oncancel = (event) => event.preventDefault()
    splash.querySelector('div')!.hidden = false
    if (manual) splash.showModal()
    try {
      // 若下载后被系统中断，复用已通过同一份签名和摘要校验的资源。
      const { bundles } = await updater.list({ raw: true })
      if (bundles.some((item) => item.version === version && item.status === 'downloading'))
        return t('正在更新资源')
      const cached = bundles.find(
        (item) => item.version === version && item.status === 'pending' && item.checksum === sha256
      )
      const next =
        cached ??
        (await updater.download({
          version,
          checksum: sha256,
          url: site + '/updates/' + version + '.zip'
        }))
      if (document.hidden)
        await new Promise((resolve) =>
          document.addEventListener('visibilitychange', resolve, { once: true })
        )
      stage.textContent = t('正在启动新版本…')
      progress.value = 100
      detail.textContent = label
      if (manual)
        sessionStorage.setItem(
          'bbs.update.path',
          location.pathname + location.search + location.hash
        )
      await updater.set({ id: next.id })
      return ''
    } catch (error) {
      reportError(/checksum/i.test(String(error)) ? 'update_verify' : 'update_download', version)
      sessionStorage.removeItem('bbs.update.path')
      throw error
    } finally {
      if (manual) splash.close()
      else {
        delete splash.dataset.force
        splash.querySelector('div')!.hidden = true
      }
      await listener.remove()
    }
  }

  // 首次载入的新资源必须先完成页面挂载，由 main.ts 确认启动成功。
  if (bundle.id === 'builtin' || bundle.status === 'success') await check(false).catch(console.warn)
  return {
    version: native,
    resourceVersion,
    releaseNotes: import.meta.env.HOT_NOTES,
    checkUpdate: () => check(true)
  }
}
