import type { Attachment } from './types'

// App 在本地加载页面，业务链接始终指向网站。
export const site = import.meta.env.VITE_SITE_URL || location.origin

export function mediaURL(path: string) {
  return path.startsWith('/') ? site + path : path
}

export interface MobileApp {
  platform: 'ios' | 'android'
  version: string
  resourceVersion: string
  releaseNotes?: string
  checkUpdate(): Promise<string>
  saveToken(token: string): Promise<void>
  share(url: string): Promise<void>
  save(source: string | { message: number; file: Attachment }): Promise<void>
  place(): Promise<string>
  startRecording(): Promise<boolean>
  getCurrentAmplitude(): Promise<{ value: number }>
  stopRecording(): Promise<File>
  cancelRecording(): Promise<void>
  scan(): Promise<string>
  deviceId(): Promise<string>
  privacyLock: boolean
  setPrivacyLock(enabled: boolean): Promise<boolean>
  keepAwake(enabled: boolean): Promise<void>
  photos(limit: number, camera?: boolean): Promise<File[]>
}

export const device: { app?: MobileApp } = {}
