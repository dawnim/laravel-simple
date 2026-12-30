# 拍照与相册 · Camera

`takePhoto` 打开相机，`chooseFromGallery` 从相册选择图片或视频。先按平台配置相机与照片用途。使用文件 URI 时按需读取内容，上传成功后把服务器返回的资源地址写入业务数据。

Android 调用外部相机期间可能回收进程，需关注 [App](apis-app.md) 的 `appRestoredResult`。Web 相册选择使用文件输入框。iOS 还需测试用户只授权部分照片的情况。

## 安装

```sh
npm install @capacitor/camera
npx cap sync
```

## 选择最多九张图片

```ts
import { Camera, MediaTypeSelection } from '@capacitor/camera'

const { results } = await Camera.chooseFromGallery({
  mediaType: MediaTypeSelection.Photo,
  allowMultipleSelection: true,
  limit: 9,
  quality: 90
})
const previews = results.map(photo => photo.webPath)
```

## 方法签名

```ts
takePhoto(options: TakePhotoOptions) => Promise<MediaResult>
recordVideo(options: RecordVideoOptions) => Promise<MediaResult>
playVideo(options: PlayVideoOptions) => Promise<void>
chooseFromGallery(options: ChooseFromGalleryOptions) => Promise<MediaResults>
editPhoto(options: EditPhotoOptions) => Promise<EditPhotoResult>
editURIPhoto(options: EditURIPhotoOptions) => Promise<MediaResult>
pickLimitedLibraryPhotos() => Promise<GalleryPhotos>
getLimitedLibraryPhotos() => Promise<GalleryPhotos>
checkPermissions() => Promise<PermissionStatus>
requestPermissions(permissions?: CameraPluginPermissions | undefined) => Promise<PermissionStatus>
getPhoto(options: ImageOptions) => Promise<Photo>
pickImages(options: GalleryImageOptions) => Promise<GalleryPhotos>
```

---

[英文原文](../en/capacitor/apis-camera.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/camera.md) · [Apache-2.0](/licenses/capacitor.txt)
