# Google 地图 · Google Maps

为各平台配置受限制的 Maps API Key，准备有实际宽高的地图容器，再调用 `GoogleMap.create`。添加标记、覆盖物后记录对象标识，便于更新与清理。

Android 原生地图在 WebView 下方显示时需要核对页面背景透明度。页面退出后销毁不再使用的实例。

## 安装

```sh
npm install @capacitor/google-maps
npx cap sync
```

## 在指定容器中加载地图

```ts
import { GoogleMap } from '@capacitor/google-maps'

const map = await GoogleMap.create({
  id: 'island',
  element: document.querySelector<HTMLElement>('capacitor-google-map')!,
  apiKey: 'YOUR_RESTRICTED_KEY',
  config: { center: { lat: 24.45, lng: 118.07 }, zoom: 12 }
})
```

## 方法签名

```ts
create(options: CreateMapArgs, callback?: MapListenerCallback<MapReadyCallbackData> | undefined) => Promise<GoogleMap>
enableTouch() => Promise<void>
disableTouch() => Promise<void>
enableClustering(minClusterSize?: number | undefined) => Promise<void>
disableClustering() => Promise<void>
addTileOverlay(tileOverlay: TileOverlay) => Promise<{ id: string; }>
removeTileOverlay(id: string) => Promise<void>
addMarker(marker: Marker) => Promise<string>
addMarkers(markers: Marker[]) => Promise<string[]>
removeMarker(id: string) => Promise<void>
removeMarkers(ids: string[]) => Promise<void>
addPolygons(polygons: Polygon[]) => Promise<string[]>
removePolygons(ids: string[]) => Promise<void>
addCircles(circles: Circle[]) => Promise<string[]>
removeCircles(ids: string[]) => Promise<void>
addPolylines(polylines: Polyline[]) => Promise<string[]>
removePolylines(ids: string[]) => Promise<void>
destroy() => Promise<void>
setCamera(config: CameraConfig) => Promise<void>
getMapType() => Promise<MapType>
setMapType(mapType: MapType) => Promise<void>
enableIndoorMaps(enabled: boolean) => Promise<void>
enableTrafficLayer(enabled: boolean) => Promise<void>
enableAccessibilityElements(enabled: boolean) => Promise<void>
enableCurrentLocation(enabled: boolean) => Promise<void>
setPadding(padding: MapPadding) => Promise<void>
getMapBounds() => Promise<LatLngBounds>
fitBounds(bounds: LatLngBounds, padding?: number | undefined) => Promise<void>
setOnBoundsChangedListener(callback?: MapListenerCallback<CameraIdleCallbackData> | undefined) => Promise<void>
setOnCameraIdleListener(callback?: MapListenerCallback<CameraIdleCallbackData> | undefined) => Promise<void>
setOnCameraMoveStartedListener(callback?: MapListenerCallback<CameraMoveStartedCallbackData> | undefined) => Promise<void>
setOnClusterClickListener(callback?: MapListenerCallback<ClusterClickCallbackData> | undefined) => Promise<void>
setOnClusterInfoWindowClickListener(callback?: MapListenerCallback<ClusterClickCallbackData> | undefined) => Promise<void>
setOnInfoWindowClickListener(callback?: MapListenerCallback<MarkerClickCallbackData> | undefined) => Promise<void>
setOnMapClickListener(callback?: MapListenerCallback<MapClickCallbackData> | undefined) => Promise<void>
setOnMarkerClickListener(callback?: MapListenerCallback<MarkerClickCallbackData> | undefined) => Promise<void>
setOnPolygonClickListener(callback?: MapListenerCallback<PolygonClickCallbackData> | undefined) => Promise<void>
setOnCircleClickListener(callback?: MapListenerCallback<CircleClickCallbackData> | undefined) => Promise<void>
setOnPolylineClickListener(callback?: MapListenerCallback<PolylineCallbackData> | undefined) => Promise<void>
setOnMarkerDragStartListener(callback?: MapListenerCallback<MarkerClickCallbackData> | undefined) => Promise<void>
setOnMarkerDragListener(callback?: MapListenerCallback<MarkerClickCallbackData> | undefined) => Promise<void>
setOnMarkerDragEndListener(callback?: MapListenerCallback<MarkerClickCallbackData> | undefined) => Promise<void>
setOnMyLocationButtonClickListener(callback?: MapListenerCallback<MyLocationButtonClickCallbackData> | undefined) => Promise<void>
setOnMyLocationClickListener(callback?: MapListenerCallback<MapClickCallbackData> | undefined) => Promise<void>
```

---

[英文原文](../en/capacitor/apis-google-maps.md) · [Capacitor 源文件](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/apis/google-maps.md) · [Apache-2.0](/licenses/capacitor.txt)
