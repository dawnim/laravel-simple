# 健康与运动 · Health Fitness

先配置平台健康服务并按数据类型请求权限。使用 `getData` 或 `getWorkoutData` 读取指定时间段的数据，写入前核对数据来源、单位与去重规则。

只申请实际使用的权限，处理撤销授权、断开连接和缺少历史数据的情况。

此插件仅支持 iOS 与 Android。

## 安装

```sh
npm install @capacitor/health-fitness
npx cap sync
```

## 读取授权后的最近一次步数

```ts
import { HealthFitness } from '@capacitor/health-fitness'

const { results } = await HealthFitness.getLastRecord({ variable: 'STEPS' })
```

## 方法签名

```ts
requestHealthPermissions(options: RequestHealthPermissionsOptions) => Promise<void>
getData(options: AdvancedQueryOptions) => Promise<AdvancedQueryResult>
getWorkoutData(options: WorkoutAdvancedQueryOptions) => Promise<WorkoutAdvancedQueryResult>
writeData(options: WriteDataOptions) => Promise<void>
getLastRecord(options: GetLastRecordOptions) => Promise<AdvancedQueryResult>
setBackgroundJob(options: SetBackgroundJobOptions) => Promise<void>
deleteBackgroundJob(options: DeleteBackgroundJobOptions) => Promise<void>
listBackgroundJobs() => Promise<ListBackgroundJobsResult>
updateBackgroundJob(options: UpdateBackgroundJobOptions) => Promise<void>
disconnectFromHealthConnect() => Promise<void>
openHealthConnect() => Promise<void>
```

---

[英文原文](../en/capacitor/apis-health-fitness.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/health-fitness.md) · [Apache-2.0](/licenses/capacitor.txt)
