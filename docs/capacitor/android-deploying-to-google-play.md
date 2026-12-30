# 发布到 Google Play

更新 `versionCode` 与 `versionName`，确认 applicationId 对应目标商店应用。使用 Android Studio 的 Generate Signed Bundle / APK 创建已签名的 Android App Bundle。

将 AAB 上传到 Play Console 的内部测试轨道，核对设备兼容性与数据安全声明。妥善保管签名文件及密钥，CI 从受控凭据读取。

## 在工程目录生成发布包

```sh
cd android
./gradlew bundleRelease
```

---

[英文原文](../en/capacitor/android-deploying-to-google-play.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/main/android/deploying-to-google-play.md) · [Apache-2.0](/licenses/capacitor.txt)
