import { attachmentPath } from '../resources/js/api/community'
import { Capacitor, registerPlugin } from '@capacitor/core'
import { Device } from '@capacitor/device'
import { Directory, Filesystem } from '@capacitor/filesystem'
import { FileTransfer } from '@capacitor/file-transfer'
import { Geolocation } from '@capacitor/geolocation'
import { NativeGeocoder } from '@capgo/capacitor-nativegeocoder'
import { CapacitorAudioRecorder as recorder } from '@capgo/capacitor-audio-recorder'
import { Haptics, ImpactStyle } from '@capacitor/haptics'
import { notice } from '../resources/js/forum'
import { t } from '../resources/js/i18n'
import { site, type MobileApp } from '../resources/js/platform'
import { token } from '../resources/js/session'

const files = registerPlugin<{
  save(options: {
    id: string
    name: string
    mime: string
    album: boolean
  }): Promise<{ saved: boolean }>
}>('FileExport')

let saving = false
export const save: MobileApp['save'] = async (source) => {
  if (saving) return
  const session = token.value
  const id = crypto.randomUUID()
  const folder = { directory: Directory.Cache, path: 'tealisle-export-' + id }
  const output = { ...folder, path: folder.path + '/data' }
  saving = true
  try {
    await Filesystem.mkdir(folder)
    let name: string, mime: string
    if (typeof source === 'string') {
      const response = await fetch(source)
      if (!response.ok) return notice(t('文件下载失败'))
      const image = await response.blob()
      mime = image.type
      name = 'TealIsle-' + Date.now() + '.' + mime.split('/')[1]
      const data = await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve((reader.result as string).split(',')[1])
        reader.onerror = () => reject(reader.error)
        reader.readAsDataURL(image)
      })
      await Filesystem.writeFile({ ...output, data })
    } else {
      if (!session) return notice(t('请重新登录'))
      const { message, file } = source
      name = file.name
      mime = file.mime
      // 私信附件只从本站鉴权接口下载，不把令牌交给外部链接。
      const request = {
        url: site + attachmentPath('/messages/' + message, file.id),
        headers: { Authorization: 'Bearer ' + session },
        disableRedirects: true
      }
      // Android 10 及以下的 FileTransfer 即使写应用缓存也会请求外部存储权限。
      if (Capacitor.getPlatform() === 'android' && (await Device.getInfo()).androidSDKVersion! < 30)
        await Filesystem.downloadFile({ ...request, ...output })
      else
        await FileTransfer.downloadFile({ ...request, path: (await Filesystem.getUri(output)).uri })
    }
    if (session !== token.value) return
    const { saved } = await files.save({ id, name, mime, album: typeof source === 'string' })
    if (saved) notice(t('已保存'))
  } catch {
    notice(t('保存失败，请检查权限和可用空间'))
  } finally {
    await Filesystem.rmdir({ ...folder, recursive: true }).catch(console.warn)
    saving = false
  }
}

export async function place() {
  const { coords } = await Geolocation.getCurrentPosition({
    enableHighAccuracy: true,
    timeout: 10000
  })
  const {
    addresses: [address]
  } = await NativeGeocoder.reverseGeocode({
    latitude: coords.latitude,
    longitude: coords.longitude,
    useLocale: true
  })
  const city = address.locality || address.subAdministrativeArea || address.administrativeArea
  const label = [...new Set([city, address.subLocality].filter(Boolean))].join(' · ')
  if (!label) throw new Error(t('无法获取位置，请手动填写'))
  return label
}

export async function startRecording() {
  if ((await recorder.checkPermissions()).recordAudio !== 'granted') {
    if ((await recorder.requestPermissions()).recordAudio !== 'granted')
      throw new Error(t('录音失败，请检查麦克风权限'))
    return false
  }
  await recorder.startRecording({ bitRate: 48000, sampleRate: 24000, resetToPlaybackOnStop: true })
  Haptics.impact({ style: ImpactStyle.Light }).catch(() => {})
  return true
}

export async function stopRecording() {
  const { uri, duration } = await recorder.stopRecording()
  if (!uri) throw new Error(t('录音失败，请检查麦克风权限'))
  try {
    const response = await fetch(Capacitor.convertFileSrc(uri))
    if (!response.ok) throw new Error(t('录音失败，请检查麦克风权限'))
    const seconds = Math.min(60, Math.max(1, Math.round(duration! / 1000)))
    return new File([await response.blob()], `voice-${Date.now()}-${seconds}.m4a`, {
      type: 'audio/mp4'
    })
  } finally {
    await Filesystem.deleteFile({ path: uri }).catch(console.warn)
  }
}

export const { cancelRecording, getCurrentAmplitude } = recorder
