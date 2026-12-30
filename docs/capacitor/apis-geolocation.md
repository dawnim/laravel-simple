# 地理位置 · Geolocation

`getCurrentPosition` 获取一次定位，`watchPosition` 持续监听，使用返回的 ID 调用 `clearWatch` 停止。

按实际需求选择定位精度和超时。用户可能只允许近似位置，拒绝授权时保留手动选择入口。持续定位会增加耗电。

## 安装

```sh
npm install @capacitor/geolocation
npx cap sync
```

## 按需获取一次位置

```ts
import { Geolocation } from '@capacitor/geolocation'

const point = await Geolocation.getCurrentPosition({
  enableHighAccuracy: false,
  timeout: 10000,
  maximumAge: 60000
})
const accuracyInMeters = point.coords.accuracy
```

## 方法签名

```ts
getCurrentPosition(options?: PositionOptions | undefined) => Promise<Position>
watchPosition(options: PositionOptions, callback: WatchPositionCallback) => Promise<CallbackID>
clearWatch(options: ClearWatchOptions) => Promise<void>
checkPermissions() => Promise<PermissionStatus>
requestPermissions(permissions?: GeolocationPluginPermissions | undefined) => Promise<PermissionStatus>
getLocationButtonState() => Promise<LocationButtonState>
```

---

[英文原文](../en/capacitor/apis-geolocation.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/geolocation.md) · [Apache-2.0](/licenses/capacitor.txt)
