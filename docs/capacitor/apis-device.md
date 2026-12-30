# 设备信息 · Device

`getInfo` 读取系统与设备信息，`getBatteryInfo` 获取电量，`getLanguageTag` 返回带地区信息的语言标签。语言选择可先按完整标签匹配，再按基础语言匹配。

`getId` 返回的平台标识可能随重装或系统策略变化，用户身份以服务器账号为准。

## 安装

```sh
npm install @capacitor/device
npx cap sync
```

## 读取带地区的语言标签

```ts
import { Device } from '@capacitor/device'

const { value } = await Device.getLanguageTag()
const label = new Intl.DisplayNames([value], { type: 'language' }).of(value)
```

## 方法签名

```ts
getId() => Promise<DeviceId>
getInfo() => Promise<DeviceInfo>
getBatteryInfo() => Promise<BatteryInfo>
getLanguageCode() => Promise<GetLanguageCodeResult>
getLanguageTag() => Promise<LanguageTag>
```

---

[英文原文](../en/capacitor/apis-device.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/device.md) · [Apache-2.0](/licenses/capacitor.txt)
