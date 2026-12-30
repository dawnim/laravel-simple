// App 内的页面来自安装包，业务链接始终指向网站。
export const site = import.meta.env.VITE_SITE_URL || location.origin

export function mediaURL(path: string) {
  return path.startsWith('/') ? site + path : path
}

export interface MobileApp {
  platform: 'ios' | 'android'
  saveToken(token: string): Promise<void>
  share(url: string): Promise<void>
  save(url: string, name: string): Promise<void>
  photos(limit: number, camera?: boolean): Promise<File[]>
}

export const device: { app?: MobileApp } = {}
