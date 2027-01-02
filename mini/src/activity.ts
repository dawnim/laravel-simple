import Taro from '@tarojs/taro'
import { bytesToHex } from '@noble/hashes/utils.js'
import { createActivity } from '../../resources/js/api/activity'
import { site, token } from './forum'

export const activity = createActivity(token, async (session, error_code) => {
  const key = 'bbs.device.' + site
  let device_key = Taro.getStorageSync<string>(key)
  if (!device_key) {
    const buffer = await new Promise<ArrayBuffer>((resolve, reject) =>
      Taro.getUserCryptoManager().getRandomValues({
        length: 16,
        success: (res) => resolve(res.randomValues),
        fail: reject
      })
    )
    const bytes = new Uint8Array(buffer)
    bytes[6] = (bytes[6] & 15) | 64
    bytes[8] = (bytes[8] & 63) | 128
    // 冷启动期间登录或异常也可能触发上报，只保存第一份 UUID。
    device_key =
      Taro.getStorageSync(key) ||
      bytesToHex(bytes).replace(/^(.{8})(.{4})(.{4})(.{4})(.+)$/, '$1-$2-$3-$4-$5')
    Taro.setStorageSync(key, device_key)
  }
  const { brand, model, system } = Taro.getDeviceInfo()
  const { statusCode, data } = await Taro.request<{ day_remaining: number }>({
    url: site + '/api/device-activity',
    method: 'POST',
    header: session ? { Authorization: 'Bearer ' + session } : {},
    data: {
      device_key,
      platform: 'weapp',
      channel: 'official',
      manufacturer: brand,
      model,
      os_version: system,
      app_version: Taro.getAccountInfoSync().miniProgram.version,
      language: Taro.getAppBaseInfo().language,
      timezone: typeof Intl === 'undefined' ? '' : Intl.DateTimeFormat().resolvedOptions().timeZone,
      error_code
    },
    timeout: 8000
  })
  if (statusCode === 200) return data.day_remaining
})
