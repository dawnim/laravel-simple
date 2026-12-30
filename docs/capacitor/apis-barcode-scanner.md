# 条码与二维码 · Barcode Scanner

调用 `scanBarcode`，根据场景选择可识别的条码类型。先在 iOS 声明相机用途，检查 Android 最低 SDK 与插件要求。扫描结果属于外部输入，打开网址前检查协议和目标。

## 安装

```sh
npm install @capacitor/barcode-scanner
npx cap sync
```

## 只识别二维码

```ts
import { CapacitorBarcodeScanner, CapacitorBarcodeScannerTypeHint } from '@capacitor/barcode-scanner'

const { ScanResult } = await CapacitorBarcodeScanner.scanBarcode({
  hint: CapacitorBarcodeScannerTypeHint.QR_CODE
})
```

## 方法签名

```ts
scanBarcode(options: CapacitorBarcodeScannerOptions) => Promise<CapacitorBarcodeScannerScanResult>
```

---

[英文原文](../en/capacitor/apis-barcode-scanner.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/barcode-scanner.md) · [Apache-2.0](/licenses/capacitor.txt)
