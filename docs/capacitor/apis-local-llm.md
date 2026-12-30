# 端侧模型（实验性） · Local LLM

用 `systemAvailability` 检查设备及模型可用性。按需准备模型，调用 `prompt` 生成内容，会话结束后执行 `endSession`。

该插件处于实验阶段，实际能力受设备、系统和模型限制。Android 模拟器不支持端侧模型，iOS 模拟器还依赖宿主机的 Apple Intelligence 配置。

## 安装

```sh
npm install @capacitor/local-llm
npx cap sync
```

## 检查模型状态

```ts
import { LocalLLM } from '@capacitor/local-llm'

const { status } = await LocalLLM.systemAvailability()
const ready = status === 'available'
```

## 方法签名

```ts
systemAvailability() => Promise<SystemAvailabilityResponse>
download() => Promise<void>
prompt(options: PromptOptions) => Promise<PromptResponse>
endSession(options: EndSessionOptions) => Promise<void>
generateImage(options: GenerateImageOptions) => Promise<GenerateImageResponse>
warmup(options: WarmupOptions) => Promise<void>
addListener(eventName: 'systemAvailabilityChange', listenerFunc: SystemAvailabilityChangeListener) => Promise<PluginListenerHandle>
removeAllListeners() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-local-llm.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/local-llm.md) · [Apache-2.0](/licenses/capacitor.txt)
