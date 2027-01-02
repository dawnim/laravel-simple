import { SecureStoragePlugin as storage } from 'capacitor-secure-storage-plugin'

export interface PatternLock {
  salt: string
  digest: string
  biometric: boolean
  minutes?: number
  attempts: number
  until: number
}

const key = 'bbs.privacy'

// Android 启动扫码、相机或系统选择器时，主 Activity 也会收到 onStop。
export let picking: 'scan' | 'media' | undefined
export function pick<T>(result: Promise<T>, mode: 'scan' | 'media' = 'media') {
  picking = mode
  return result.finally(() => (picking = undefined))
}

export async function readLock() {
  if (!(await storage.keys()).value.includes(key)) return
  const lock: PatternLock = JSON.parse((await storage.get({ key })).value)
  if (!lock.salt || !lock.digest) throw new Error()
  return lock
}

export async function saveLock(lock?: PatternLock) {
  if (!lock) {
    await storage.remove({ key })
    localStorage.removeItem(key)
    return
  }
  const value = JSON.stringify(lock)
  await storage.set({ key, value })
  // Android 安全存储可能静默写入失败。读回成功后再变更界面，保留旧资源包的锁标记。
  if ((await storage.get({ key })).value !== value) throw new Error()
  localStorage.setItem(key, '1')
}

export async function patternDigest(pattern: string, salt: string) {
  const encoder = new TextEncoder()
  const input = await crypto.subtle.importKey('raw', encoder.encode(pattern), 'PBKDF2', false, [
    'deriveBits'
  ])
  const bits = await crypto.subtle.deriveBits(
    { name: 'PBKDF2', hash: 'SHA-256', salt: encoder.encode(salt), iterations: 600000 },
    input,
    256
  )
  return btoa(String.fromCharCode(...new Uint8Array(bits)))
}
