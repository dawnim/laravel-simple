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
  setSystemBars(dark: boolean): Promise<void>
  saveToken(token: string): Promise<void>
  share(url: string): Promise<void>
  save(source: string | { message: number; file: Attachment }): Promise<void>
  position(options: PositionOptions, signal: AbortSignal): Promise<{
    coords: { latitude: number; longitude: number }
  }>
  place(latitude: number, longitude: number): Promise<string>
  startRecording(): Promise<boolean>
  getCurrentAmplitude(): Promise<{ value: number }>
  stopRecording(): Promise<File>
  cancelRecording(): Promise<void>
  impact(): void
  scan(): Promise<string>
  deviceId(): Promise<string>
  privacy: {
    readonly enabled: boolean
    readonly biometric: boolean
    readonly minutes: number
    edit(action: 'pattern' | 'change' | 'biometric'): void
    edit(action: 'duration', minutes: number): void
    protect(): Promise<void>
  }
  keepAwake(enabled: boolean): Promise<void>
  photos(limit: number, camera?: boolean): Promise<File[]>
}

export const device: { app?: MobileApp } = {}
