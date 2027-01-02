---
pageClass: mobile-guide
---

# Mobile apps and PWA

The mobile website, progressive web app (PWA) and Capacitor apps share Vue pages in `resources/js/pages/`. The WeChat Mini Program uses Taro pages in `mini/src/pages/`. All clients share accounts and data. See [client entry points](./frontend.md#clients) to locate the code for each platform.

<img src="../../images/forum-mobile.webp" alt="Community feed, illustrated article and replies to a short post" width="2732" height="1806">

<img src="../../images/forum-chat.webp" alt="Chat Plaza, Chat Plaza settings and personal settings" width="2732" height="1806">

- **[Mobile website](#web)**　Deploy the Go service and website assets. Readers can open a shared link without installing anything.
- **[PWA](#web)**　Serve the site over HTTPS so readers can add it to their home screen. The PWA updates with the website.
- **[iOS and Android apps](#run-app)**　Build a package for each platform to use native features such as the camera and system share sheet. Use [live updates](#live-updates) for page fixes and rebuild the app for native plugin changes.
- **[WeChat Mini Program](#wechat)**　Use Taro 4 and Vue 3 to build the pages in `mini/`. The Mini Program shares the community API, data types, and [color palettes](./forum.md#appearance) with the website and apps.

[Download page](#download) · [Command reference](#build) · [Run on a simulator](#simulator) · [Native features](#native) · [Deep links](#app-links) · [Push notifications](#push) · [Live updates](#live-updates) · [Full upgrades](#app-policy) · [Build an APK](#debug-apk) · [Export an IPA](#ipa)

## Website and PWA {#web}

On touchscreens, pinching or double-tapping the page keeps the layout at its current scale. Open a photo to zoom with two fingers or a double tap, drag the enlarged image, or swipe between photos.

1. Run `npm run build` in the project root. [Deploy](./operations.md) the Go service and `public/`. Route `/t/{id}` and `/announcements/{id}` to Go so the [initial HTML](./frontend.md#first-paint) includes the public content.
2. Open the HTTPS home page on your phone. In Safari on iPhone, choose **Share → Add to Home Screen**. On Android, choose **Install app** or **Add to Home screen** from the browser menu.
3. Launch the site from the home screen and check its icon, name, and opening page. After the first online visit, disconnect and reload a forum page. You should see the offline notice. Reconnect and reload to resume reading.

`public/pwa/manifest.json` defines the name, icons, and start URL. The production website registers `/sw.js` through `resources/js/main.ts`. The service worker caches only the offline page and an icon. It keeps posts, messages, credentials, and API responses out of that cache. You can still read [recent views held in memory](./frontend.md#navigation) if the connection drops. Reloading, reopening the app or sending new content requires a connection.

### Session lifetime {#session}

Forum sessions use a **rolling 90-day lifetime** in desktop and mobile browsers, the PWA, the WeChat Mini Program, and the iOS and Android apps. Once 24 hours have passed since the token was issued or renewed, the next authenticated request extends its expiry to 90 days from that request.

An unexpired short-lived token issued before the upgrade renews on the next authenticated request. Expired or revoked tokens require a new sign-in. Signing out revokes the current session and its push binding.

The [sign-in and registration endpoints](https://github.com/dawnim/laravel-simple/blob/main/handlers/apitokens/apitokens.go) use `platform` to identify the push platform. Browsers and the WeChat Mini Program omit it. The standalone PWA sends `pwa`, and native apps send `ios` or `android`.

### Configure the app download page {#download}

Choose **App** in the forum header to open `/download`. On a computer, scan the QR code to open the page on your phone. Native apps and standalone PWAs hide this link.

Set these URLs in the server’s `.env` and restart the Go service.

- `APP_URL` sets the forum’s public HTTPS address. The QR code opens `/download` at that address.
- `BBS_IOS_URL` links to the App Store listing.
- `BBS_ANDROID_URL` links to an app store listing or a signed release APK.

Both platform links accept HTTPS URLs or site paths starting with `/`. Leave a platform’s URL blank to show instructions for adding the website to the home screen.

To distribute Android builds from the forum, put the [signed release APK](#debug-apk) in `public/downloads/`. Include the version in the filename to avoid serving a cached build, for example `BBS_ANDROID_URL=/downloads/tealisle-1.1.2.apk`. Git ignores APKs in this directory. Upload each new build and update the URL before configuring [full app upgrades](#app-policy). Keep debug builds, signing keys and password files out of `public/`.

## Run the app {#run-app}

Choose the [community template](./quickstart.md#cli) (`--template=bbs`) or clone the full repository. The admin-only template omits `mobile/` and `mini/`. For the mobile website or PWA alone, follow the [website build instructions](#web).

The native projects are already in `mobile/ios/` and `mobile/android/`. Set up the [Capacitor development environment](../capacitor/getting-started-environment-setup.md) for your target platform.

| Target | Project requirements |
| --- | --- |
| Both | Node.js 24+. Check with `node -v` |
| iOS | macOS, Xcode 27+ with command line tools, and an iOS 16+ simulator |
| Android | JDK 21, Android SDK 37, Platform Tools, and an API 26+ emulator. Install Android Studio for the IDE workflow |

1. [Install the community](./quickstart.md) and leave the development servers running. For an existing installation, run `npm run dev` or `pnpm dev` in the project root. Publish a topic in the browser for testing.
2. Open a second terminal in the project root, where `go.mod` lives. The mobile project has its own npm lockfile. Use the commands below even if the root project uses pnpm.
3. Copy the example file only on first setup. Skip the second line if `mobile/.env.local` already exists.

```sh
npm --prefix mobile ci
cp mobile/.env.example mobile/.env.local
```

To enable [live updates](#live-updates), run `npm run hot:keys` once before the first native build so it includes the verification key. Reuse your existing keys if you already have them.

The installer sets up Vue, Vite and the shared editor at the project root. To restore missing root dependencies, run `npm ci` for npm or `pnpm install --frozen-lockfile` for pnpm.

### Connect to a local server {#local}

`npm run mobile:dev` defaults to `http://127.0.0.1:8000`. Before building the app, set `VITE_SITE_URL` in `mobile/.env.local` and copy the public key from `REVERB_APP_KEY` in the server’s `.env`.

```dotenv
VITE_SITE_URL=http://127.0.0.1:8000
VITE_REVERB_URL=http://127.0.0.1:8080
VITE_REVERB_APP_KEY=replace-with-local-public-key
VITE_PUSH_ENABLED=false
```

Use `http://` or `https://` for `VITE_REVERB_URL`. The client selects WS or WSS from the scheme. If you change the server ports, update both the URLs and the forwarding commands.

- **iOS simulator** — Connect directly to your Mac. Run `npm run ios`.
- **Android emulator** — Use a Debug build. Start the emulator, check that the device is online, forward both ports, then run `npm run android`.
- **Physical device** — Use a test site reachable over HTTPS. On a phone, `127.0.0.1` points to the phone itself. The mobile build allows HTTP only for `localhost` and `127.0.0.1`.

```sh
adb devices
adb reverse tcp:8000 tcp:8000
adb reverse tcp:8080 tcp:8080
adb reverse --list
```

With multiple devices attached, add `-s DEVICE_ID` after `adb`. To remove these mappings, run `adb reverse --remove tcp:8000` and `adb reverse --remove tcp:8080`.

Reverb allows `localhost,127.0.0.1` locally by default. If you restrict full origins, allow `capacitor://localhost` for iOS and `http://localhost` for Android when testing over HTTP.

## Mobile command reference {#build}

Run these commands in the **project root**. The IDE and packaging commands build and sync the web assets automatically. Packaging runs locally and requires no development server.

| Command | Purpose |
| --- | --- |
| `npm run dev` | Start the website, admin panel, Go server, workers, scheduler and WebSocket gateway. Open `http://127.0.0.1:8000/` |
| `npm run build` | Build the website and admin panel into `public/build/`. The PWA ships with the website |
| `npm run wechat:dev` | Compile the [Mini Program](#wechat) into `mini/dist/` and watch for changes |
| `npm run wechat:check` | Type-check the Mini Program without writing build files |
| `npm run wechat:build` | Build the Mini Program once for preview or upload |
| `npm run mobile:dev` | Start a separate Vite preview of the app in a browser. Open the URL in the terminal. A running API is required |
| `npm run mobile:build` | Build `mobile/dist/`, then run `cap sync` to update web assets and plugins in both native projects |
| `npm run hot:keys` | Generate the live update signing keys in `mobile/keys/` once |
| `npm run build:hot` | Build and sign a [live update](#live-updates) with `HOT_VERSION` and write the files to `mobile/build/hot/` |
| `npm run ios` | Sync and open Xcode. Select the App scheme and a simulator, then press ⌘R |
| `npm run android` | Sync and open Android Studio. Wait for Gradle sync, choose a device and click Run |
| `npm run build:apk` | Build an [installable APK](#debug-apk). Uses debug signing by default or creates a signed Release APK when you configure a keystore |
| `npm run build:ipa` | Archive and [export an IPA](#ipa) on macOS. The default export targets registered development devices |
| `npm run build:android` | Build an [AAB for Google Play](#distribution) using the same release key as the APK |
| `npm run build:ios` | Create an [Xcode archive](#distribution) and choose a distribution method later |

The website usually occupies Vite port 5173. Use the following commands in the root to check mobile types and preview the app on a fixed port. Test the layout and API calls in the browser, then verify camera access, sharing and notifications on a native device.

```sh
npx vue-tsc --noEmit -p mobile/tsconfig.json
npm run mobile:dev -- --host 127.0.0.1 --port 5174 --strictPort
```

### Run a simulator or emulator from the terminal {#simulator}

Run `npm run mobile:build` in the root, then change to `mobile/`. Choose a platform and use a Target ID from [`cap run --list`](../capacitor/cli-commands-run.md). The examples use `--no-sync` to skip the sync you just completed.

```sh
# iOS
npx cap run ios --list
npx cap run ios --target "SIMULATOR_ID" --no-sync
```

```sh
# Android
npx cap run android --list
npx cap run android --target emulator-5554 --no-sync
```

Open the topic you published in the browser to confirm the app uses the same site. Send a direct message from another account to test [realtime delivery](./realtime.md). The client polls for updates when the public key is missing, so a delayed message alone does not confirm a WebSocket connection.

### Run scripts inside mobile/ {#mobile-scripts}

The `mobile/` directory has its own `package.json`. Here, `npm run dev` starts only the mobile preview. Running `npm run build` is equivalent to `npm run mobile:build` in the root. The other scripts use the assets from the last sync.

| Run in `mobile/` | Effect |
| --- | --- |
| `npm run ios` / `npm run android` | [Open the native project](../capacitor/cli-commands-open.md) after a native-only change |
| `npm run build:apk` / `npm run build:ipa` | Package the last synced assets for Android or iOS |
| `npm run build:ios` / `npm run build:android` | Archive iOS or build an Android AAB without rebuilding or syncing web assets |
| `npx cap ls` | List installed plugins by platform |
| `npx cap copy android` | [Copy](../capacitor/cli-commands-copy.md) the existing `dist/` and configuration to Android |
| `npx cap sync android` | [Sync](../capacitor/cli-commands-sync.md) existing assets and update native dependencies. Use `ios` for iOS only or omit the platform to sync both |

After changing Vue pages, styles or `mobile/.env.local`, run `npm run mobile:build` in the root and launch the app from the IDE again. Running `cap sync` alone leaves the compiled Vue bundle unchanged.

## Connect to production {#production}

The website and app can use one domain for the API and WebSocket gateway. Set these values in `mobile/.env.local`, replacing the example domain and public key, then rebuild.

```dotenv
VITE_SITE_URL=https://forum.example.com
VITE_REVERB_URL=
VITE_REVERB_APP_KEY=replace-with-production-public-key
VITE_PUSH_ENABLED=false
```

- `VITE_SITE_URL` provides the scheme, host, and port for API calls, attachments, and shared links. Omitting `VITE_REVERB_URL` makes the realtime connection use the same origin. For a separate gateway, set it to an address such as `https://ws.example.com`.
- Before building, set `VITE_REVERB_APP_KEY` to the server’s public `REVERB_APP_KEY`. Without it, the app polls every 12 seconds after sign-in. Open Chat Plaza in the installed app and check the WebSocket connection.
- The bundle includes these values. Keep application secrets, `REVERB_APP_SECRET`, gateway tokens, and signing credentials out of the client.
- The API and WebSocket gateway check origins independently. If the proxy or middleware restricts cross-origin access to `/api/*`, allow `capacitor://localhost` for iOS and `https://localhost` for Android. Allow `OPTIONS` preflight requests and the `Authorization` and `Content-Type` headers.

Configure the gateway in the **server’s** `.env` and restart it. When using `mobile:dev`, include the actual development server origin as well.

```dotenv
REVERB_APP_ALLOWED_ORIGINS=forum.example.com,capacitor://localhost,https://localhost
```

## Native features {#native}

The website, PWA and apps share Vue pages. The app registers native features in [mobile/main.ts](https://github.com/dawnim/laravel-simple/blob/main/mobile/main.ts). Shared pages check [device.app](https://github.com/dawnim/laravel-simple/blob/main/resources/js/platform.ts) before calling them.

| Where | Behavior and permissions |
| --- | --- |
| Settings → Language | **Auto** reads the system language on launch and resume. It checks for an exact locale, then a translation in the same language, falling back to English. A manual choice takes priority until you switch back to **Auto**. |
| Settings → App lock | [Set an unlock pattern](#app-lock), optionally enable fingerprint or face unlock and choose when the app asks again after you switch away. |
| Header → Scan QR code | Allow camera access. A registered page on the forum opens in the app. Other HTTP(S) pages open in the [system browser view](../capacitor/apis-browser.md). Other content appears as text you can copy. |
| Short post → Locate | Allow access to the [current position](../capacitor/apis-geolocation.md) and pick a [nearby place](#nearby). Edit, clear or type the [place name](./forum.md#publish) before posting. |
| Chat → Microphone | After granting microphone access, hold to talk again. Release to send, or slide up and release to cancel. Each recording lasts up to 60 seconds and is sent to [chat](./forum.md#chat) as an M4A file. |
| Camera and photos | The app converts [Camera](../capacitor/apis-camera.md) results into `File` objects for the [forum upload flow](./media.md#upload). Users can also reuse photos from their forum library. |
| Share a post | [Share](../capacitor/apis-share.md) opens the system share sheet with the [public URL](./sharing.md). |
| Image preview → Save image | iOS requests permission to add photos. Android 10 and later save to `Pictures/TealIsle`. Earlier versions ask for a destination. |
| Chat → Download attachment | Use the system file picker to choose a filename and directory. Cancel to leave without saving. |

The Android back button closes open dialogs, input panels, the full-screen editor or menus before navigating back. On the home page with no history, it minimizes the app. After changing [keyboard behavior](../capacitor/apis-keyboard.md), check multiline chat input, emoji switching, landscape mode and the bottom safe area.

### App lock {#app-lock}

Open **Me**, tap the gear in the top right and go to **Settings → App lock**.

1. Enable **Pattern unlock**. Connect at least **four distinct dots** on the 3 × 3 grid in one stroke. Draw the same pattern again to confirm. With pattern unlock alone, the lock screen opens directly to the grid.
2. To enable **Fingerprint or face unlock**, draw your current pattern and complete the device’s biometric check. The system prompt now opens automatically whenever you need to unlock the app. If you cancel or the check fails, draw your pattern.
3. **Unlock duration** defaults to **15 minutes**. Choose 1, 5, 15, 30 or 60 minutes, or **Every time**. The timer starts when you unlock the app. You can switch away and return within that window without another check. Once it expires, the app asks the next time you return. It won’t interrupt you while you’re using it.

Returning directly from the QR scanner, camera or photo picker skips the extra check even with **Every time** selected. If the app process ends, the next launch always requires authentication.

If you press Home while scanning a code, the app checks the unlock duration when you return. Detecting this transition on Android requires rebuilding and installing the APK. A web resource update alone cannot enable it.

After five consecutive incorrect patterns, wait 30 seconds before drawing another. Changing the pattern or duration or turning off an unlock method requires authentication. Turning off biometrics keeps the pattern active. Turning off the pattern disables both methods.

When upgrading from a version with system authentication only, complete the previous check and set a pattern on first launch. If you already have a pattern, keep using it.

The device keeps pattern verification data and per-site login tokens in secure storage. App lock does not change [session expiry](#session).

### Nearby places {#nearby}

On the web (HTTPS or localhost), in the PWA and in the app, the client reads coordinates only after the user taps **Locate** and grants access. It rounds latitude and longitude to three decimal places and queries Photon directly for nearby places. The app also asks the system’s reverse geocoder for a place name. The forum receives only the final name, without coordinates.

On Android, the app requests a fix from the available GPS and network providers in parallel. If Google Play services are available, it also requests a fused location. The app accepts a fix with an estimated accuracy of 100 metres or better immediately. For a less accurate fix, it waits up to two more seconds for a better one. The overall timeout is 30 seconds. Closing the picker or moving the app to the background stops the request.

If location times out, the device has yet to return a usable fix. Check the system location settings and the app’s permission, then try again outdoors. If nearby places are temporarily unavailable, the app already has a fix. Check the Photon service below or enter a place manually.

When you pick a landmark, the client adds its city, for example **Beijing·Majiawan Wetland Park**. It keeps the original text if it already starts with the city name. If the city is unavailable, the client can use a county, district or other region. You can also type your own label.

The default endpoint is `https://photon.komoot.io/reverse`. The [public demo server](https://github.com/komoot/photon#demo-server) is for occasional queries and has no uptime guarantee. For production, host Photon yourself or use a compatible service. To override the default, set `VITE_PHOTON_URL` to the full reverse geocoding URL in the project’s root `.env` for the website and PWA or `mobile/.env.local` for the app. Rebuild the affected client after changing the URL.

### Use device features in a page {#plugins}

`mobile/media.ts` takes an image URL for previews or a message ID and attachment for chat files. Chat downloads use the forum’s authenticated endpoint and a temporary directory that the app clears after export or cancellation. In a Vue component under `resources/js/components/`, use the appropriate call in the button’s click handler.

```ts
import { device, mediaURL } from '../platform'

// Save an image from the preview
await device.app?.save(mediaURL(image.url))

// Choose where to save an attachment
await device.app?.save({ message: message.id, file })
```

The native projects already include the plugins below. Import them directly in `mobile/`. Expose features on `device.app` when shared pages need them. To add a [plugin](../capacitor/basics-using-plugins.md), install it in `mobile/`, review iOS permission descriptions and the Android manifest, run `npm run mobile:build` from the project root, then rebuild the native app.

| Feature | Usage |
| --- | --- |
| Keep the screen awake | Call `await device.app?.keepAwake(true)` when entering the page and pass `false` on exit. This uses `@capacitor-community/keep-awake`. |
| [Network status](../capacitor/apis-network.md) | Read `Network.getStatus()` and watch for changes with `Network.addListener('networkStatusChange', handler)`. Remove the listener on exit. |
| [Haptics](../capacitor/apis-haptics.md) | Call `Haptics.impact({ style: ImpactStyle.Light })` for a light tap when recording starts. |
| [Local notifications](../capacitor/apis-local-notifications.md) | Call `LocalNotifications.requestPermissions()` and use `schedule()` after permission is granted. Server messages use [push notifications](#native-push). |
| [Screen orientation](../capacitor/apis-screen-orientation.md) | Request landscape with `ScreenOrientation.lock({ orientation: 'landscape' })`. Call `ScreenOrientation.unlock()` on exit. |

### Device information and identifiers {#device}

[Device analytics](./devices.md) uses a random Capgo UUID on both Android and iOS. The native `device.app.deviceId()` API below is available separately to application code. On Android it returns a different value.

In the native entry point, use [Device](../capacitor/apis-device.md) methods `getInfo()` for the model and OS version and `getLanguageTag()` for the system language. To read a device identifier, call `await device.app?.deviceId()`.

- **Android** — The app calls `Device.getId()`. On Android 8.0 and later, [ANDROID_ID](https://developer.android.com/reference/android/provider/Settings.Secure#ANDROID_ID) depends on the app signing key, OS user and device. It may change after a signing key change or factory reset.
- **iOS** — `CapacitorUpdater.getDeviceId()` returns a random identifier. The plugin uses the keychain when available. [Keychain persistence after uninstall](https://developer.apple.com/forums/thread/36442) depends on system behavior.

Neither platform guarantees a stable identifier after reinstallation. Use the server’s user ID to associate data with an account and a valid session to authenticate requests.

### Change the app ID and domain {#app-links}

The default ID is `com.tealisle.bbs`. When changing `appId` in `mobile/capacitor.config.ts`, update the iOS Bundle Identifier and the Android `applicationId`, `namespace`, native package paths, and identifiers in `res/values/strings.xml`.

Use an ordinary topic URL such as `https://forum.example.com/t/42` in emails and messages. Once the phone verifies the association and allows the app to open links, tapping the URL can open the topic in the app. Without the app, readers can still open it in a browser. Set `VITE_SITE_URL` to your site and configure each platform.

- **iOS** — Enable Associated Domains for the App ID in the developer portal. Set `applinks:your-domain` in `mobile/ios/App/App/App.entitlements`. Use the actual App ID prefix and Bundle ID in the site association file. See [Apple associated domains](https://developer.apple.com/documentation/xcode/supporting-associated-domains).
- **Android** — Update `android:host` in `mobile/android/app/src/main/AndroidManifest.xml`. The website association file needs the package name and SHA-256 fingerprint of the release signing certificate. With Play App Signing, use the app signing certificate. The upload certificate may differ. See [Android website associations](https://developer.android.com/training/app-links/configure-assetlinks).

Create both files using the [deep link examples](../capacitor/guides-deep-links.md). Replace the hostname below and confirm both URLs return HTTP 200 and JSON without redirecting. Rebuild and install, then [test shared links](./sharing.md) with and without the app.

```sh
curl -i https://forum.example.com/.well-known/apple-app-site-association
curl -i https://forum.example.com/.well-known/assetlinks.json
```

## Push notifications {#push}

[WebSocket](./realtime.md) delivers live updates. Browsers and PWAs use Web Push. Native apps receive notifications through GoRush and either APNs or FCM. You can enable the two delivery paths independently. The WeChat Mini Program receives live updates in the foreground and refreshes unread counts when it resumes.

### Enable Web Push for the website and PWA {#web-push}

Serve the [production website](#web) over HTTPS and verify that the browser registered `/sw.js`. For the first deployment, generate a VAPID key pair in a trusted terminal with the [web-push CLI](https://github.com/web-push-libs/web-push#command-line).

```sh
npx web-push generate-vapid-keys --json
```

Copy the two values into the **server’s** `.env` and supply a contact email for the site operator. Reuse the same keys across deployments, application nodes and queue workers. Keep the private key on the server.

```dotenv
WEB_PUSH_PUBLIC_KEY=replace_with_publicKey
WEB_PUSH_PRIVATE_KEY=replace_with_privateKey
WEB_PUSH_SUBJECT=mailto:ops@example.com
```

1. Restart the Go service and [queue workers](./queue.md). The server checks that the keys match. If any setting is missing or the keys do not match, Settings shows “Notifications are not enabled on this site.”
2. Sign in with a supported browser, open **Settings → Allow notifications**, and grant permission. On [iPhone and iPad](https://webkit.org/blog/13878/web-push-for-web-apps-on-ios-and-ipados/), use iOS or iPadOS 16.4 or later. Add the site to the Home Screen and launch it from the icon first.
3. Put the page in the background. From a second account on another device, send a direct message. Select the notification and check that the right conversation opens. Turn off **Allow notifications** to unsubscribe this browser.

For troubleshooting, inspect `GET /api/web-push` in the browser’s network panel. It returns the public key and the current session’s subscription endpoint. The client uses `PUT` to bind the subscription and `DELETE` to remove it. The [delivery job](https://github.com/dawnim/laravel-simple/blob/main/jobs/send_web_push.go) clears expired subscriptions when the push service returns `404` or `410`.

### Enable push for iOS and Android apps {#native-push}

1. In Xcode, add Push Notifications under App → Signing & Capabilities. Configure signing and APNs. For Android, register the same package name in Firebase and put `google-services.json` in `mobile/android/app/`. See [Push Notifications](../capacitor/apis-push-notifications.md).
2. Configure APNs and FCM in [GoRush](https://github.com/appleboy/gorush). Enforce HTTPS and Bearer authentication at the gateway or proxy. Set `GORUSH_URL=https://push.example.com/api/push` and `GORUSH_TOKEN` in the server’s `.env`. Restart the server and [queue workers](./queue.md). Leaving either value empty disables native push.
3. Set `VITE_PUSH_ENABLED=true` in the mobile configuration. Rebuild and install the app. After sign-in and notification permission, the client binds the platform and device token to the current session via `POST /api/devices`. Signing out revokes that session.
4. Put the app in the background and send a direct message from another account. Tap the notification and check that the right conversation opens.

### Which messages trigger alerts? {#delivery}

The [push job](https://github.com/dawnim/laravel-simple/blob/main/jobs/send_push.go) checks active sessions, content visibility and [Chat Plaza preferences](./forum.md#lobby) at delivery time. It skips direct messages and interaction notifications already read on another device. Alerts show a generic message. The signed-in client fetches the content when the recipient opens the alert.

```mermaid
flowchart TD
    A["New message or interaction"] --> B["Worker checks recipients and preferences"]
    B --> C{"Eligible subscription or device?"}
    C -->|None| D["Stop"]
    C -->|Website or PWA| E["Web Push → Service worker"]
    C -->|Native app| F["GoRush → APNs or FCM"]
    E --> G["Open the conversation or topic from the alert"]
    F --> G
```

## Build and troubleshoot {#release}

```mermaid
flowchart TD
    A[Shared Vue pages] -->|npm run build| B["public/build/"]
    A -->|npm run mobile:build| C[Capacitor syncs native projects]
    I[Taro 4 pages] -->|npm run wechat:build| K["mini/dist/"]
    B -->|Deploy with Go| E[Website and PWA]
    C -->|Sign and package| G[iOS and Android]
    A -->|npm run build:hot| L["mobile/build/hot/"]
    L -->|deploy.sh| G
    K -->|Upload in WeChat DevTools| J[WeChat Mini Program]
    E & G & J --> H[Forum API and WebSocket]
```

### App live updates {#live-updates}

Open **Me** and tap `app v1.1.0 · res v1.1.1` at the bottom right of your profile card to read release notes or check for updates. The first number is the native app version. The second identifies the web assets currently in use. Both match when the app uses its built-in assets.

**Before the first build**, run `npm run hot:keys` once in the project root. Keep `mobile/keys/private.pem` in a trusted signing environment with a secure backup. Never commit it or place it in the web root. Build the APK or IPA with the matching `public.pem`. Older apps without a verification key need a full upgrade first.

**To ship a page fix**, suppose Android’s `versionName` and iOS’s `MARKETING_VERSION` both equal `1.1.0`. Use the same [`mobile/.env.local`](#production) as the native build and run this command in the project root.

```sh
HOT_VERSION=1.1.1 HOT_NOTES='Fix the comment layout' npm run build:hot
```

[Deploy](./operations.md#hot) both `1.1.1.zip` and `manifest.json` from `mobile/build/hot/`. Release notes are optional. Use three numeric components for the resource version and increment it beyond both the native version and the last published resource version. The signature binds the bundle to the site and native version. This example only runs on the same site and native version `1.1.0`.

**Automatic updates on cold start.** The app waits up to two seconds for the policy from `GET /api/bbs/app-update`. If compatible assets are available, the launch screen shows the target version, download progress and verification status. The app reloads immediately without confirmation or a second launch. If the check times out, the download fails or verification fails, it opens with the current assets. Resuming from the background does not trigger a check.

**Manual checks while using the app.** In **Me**, tap the version and select **Check for updates**. When new assets are available, choose **Update now** to download and reload, or cancel to keep the current page. After a manual update, the app tries to restore that page. Tap the version to read release notes at any time.

```mermaid
flowchart TD
    A[Read platform policy] --> B{Full upgrade required?}
    B -->|Yes| C[Prompt to install]
    B -->|No| D{Compatible new assets?}
    D -->|No| E[Check optional app upgrade]
    D -->|Yes| F[Verify signature]
    F -->|Auto or confirmed| G[Download and check SHA-256]
    G -->|Valid| H[Reload and mount page]
    H -->|Ready| I[Confirm and clean up]
    H -->|Timeout| J[Roll back and skip failed version]
```

[The updater](https://github.com/dawnim/laravel-simple/blob/main/mobile/updates.ts) checks the site, native and resource versions, signature and ZIP digest. After mounting the first page, the [app entry point](https://github.com/dawnim/laravel-simple/blob/main/mobile/main.ts) calls `notifyAppReady()`. The current `appReadyTimeout` is 20 seconds. On timeout, the app restores the last working assets or built-in pages and skips the failed resource version on this native version. Publish the fix with a higher `HOT_VERSION`.

The app uses [Capacitor Updater’s cleanup defaults](https://capgo.app/docs/plugins/updater/api/). After a successful launch, the plugin removes the previous downloaded version. It also cleans up failed bundles. Built-in pages stay available. The server separately [retains the latest three bundles](./operations.md#hot).

### Full app upgrades {#app-policy}

Publish and test the new package, configure its [download URL](#download), then enter three-part versions in **System settings → App updates**. Configure Android and iOS separately. Both compare the native `app` version. All version fields start blank. Without a download URL for that platform, the app skips full upgrade prompts.

| Setting | Effect |
| --- | --- |
| Enable live updates | On by default. Turn it off to stop serving new assets. Full upgrade prompts remain active. |
| Min. Android app, Min. iOS app | An app below the minimum must upgrade. Users cannot dismiss this prompt. It takes priority over live updates. |
| Latest Android app, Latest iOS app | An app below the latest version offers an optional upgrade. Compatible new assets take priority. **Not now** allows another prompt on launch. **Skip this version** applies to this version, site and platform only. Manual checks still show the offer. |

For example, set the minimum to `1.1.0` and the latest to `1.1.2`. With no new assets, `1.0.9` requires an upgrade, `1.1.0` and `1.1.1` offer one, and `1.1.2` shows no prompt. Keep the minimum at or below the version available to download.

**Android APKs distributed from your website**

1. Keep the original signing key, increase `versionCode` and `versionName`, then run `npm run build:apk`. Point `BBS_ANDROID_URL` to the `.apk` file on the forum’s HTTPS site. Set **Latest Android app** to the APK’s `versionName`.
2. Tap **Update now** to see download progress in the app. If the download fails, retry from the same screen. The app verifies the package name, version and signature before installation.
3. If Android requires permission, tap **Open settings**, allow TealIsle to install apps, then return to TealIsle. Confirm the update in the Android installer. If you cancel, tap **Continue installation** in the same dialog to reuse the download.

The direct APK includes compressed native libraries for all four CPU architectures. This reduces the download size. Android extracts the libraries for the device during installation.

TealIsle for Android `1.1.0` and earlier lack the native installer. Use your phone’s browser to download the new APK from the site and install it over the existing app to keep local data. Future APK downloads run inside the app. A live update cannot add the native installer.

**Store distribution.** Run `npm run build:android` to build the Google Play AAB and set `BBS_ANDROID_URL` to the store listing. Use `BBS_IOS_URL` for iOS. Tapping **Update now** opens the corresponding store.

**Before release**, sign in on a test site and save a draft. After a full upgrade, reopen the app and check the installed version, session and draft. For live updates, check automatic updates on cold start, cancellation after a manual check and startup offline. Using test keys, publish a test bundle that omits `notifyAppReady()` and verify rollback after timeout. The failed version should not download again on relaunch.

Ship a full build when changing native code, permissions, plugins or the embedded public key. Older clients need that build to use the new native features. Review [App Store guideline 2.5.2](https://developer.apple.com/app-store/review/guidelines/#software-requirements) before distributing iOS builds. Do not download code that introduces or changes app functionality.

### Build and install an Android APK {#debug-apk}

Run the command below in the project root. Android signs the APK with a debug key by default, so you can test it right away.

```sh
npm run build:apk
```

Connect a test device, enable USB debugging and install the default build from the project root.

```sh
adb install -r mobile/android/app/build/outputs/apk/debug/app-debug.apk
```

**Sign a release build**. Prepare a [release keystore](https://developer.android.com/studio/publish/app-signing) and keep it outside the repository. Copy `mobile/android/keystore.properties.example` to `keystore.properties` in the same directory. Set the following values.

```properties
storeFile=/path/to/upload.jks
storePassword=your-keystore-password
keyAlias=upload
```

Set `keyPassword` only if the key has a separate password. Run `npm run build:apk` again to produce `mobile/android/app/build/outputs/apk/release/app-release.apk`. Invalid credentials fail the build. Git ignores the local configuration. Keep keys and passwords out of version control.

Android prevents installing over an app with a different signature. Uninstalling the old build clears its local data. On Windows you can also run `npm run mobile:build`, then run `.\gradlew.bat :app:assembleApk` in `mobile/android/`.

### Export an iOS IPA {#ipa}

Run `npm run ios` on a Mac to open Xcode. Under **Signing & Capabilities** for the App target, choose your team and check the Bundle Identifier and Associated Domains. The local keychain must contain the signing certificate and private key. The provisioning profile must cover the app and [registered test devices](https://developer.apple.com/documentation/xcode/distributing-your-app-to-registered-devices). Then run the following command in the project root.

```sh
npm run build:ipa
```

The command archives the app and exports the IPA to `mobile/build/ipa/`. It uses the Xcode team and the `debugging` export method by default. The script generates `ExportOptions.plist` automatically. To override the team or distribution method, set the relevant values in `mobile/.env.local`.

```dotenv
IOS_TEAM_ID=ABCDE12345
IOS_EXPORT_METHOD=debugging
```

Replace the example with your Apple team ID. Use `debugging` for development devices, `release-testing` for distribution to registered testers, or `app-store-connect` to prepare an App Store Connect submission. All three methods export locally. Use `npm run ios` for the simulator.

### Store distribution and archives {#distribution}

Restore the [production endpoints](#production) and verify the app ID. Set Version and Build in Xcode. Update `versionName` and `versionCode` in `mobile/android/app/build.gradle`.

| Command | Output and distribution |
| --- | --- |
| `npm run build:ios` | Creates `mobile/build/TealIsle.xcarchive`. Open the archive in Xcode and choose a distribution method to export an IPA or upload to the [App Store](../capacitor/ios-deploying-to-app-store.md) |
| `npm run build:android` | Writes `mobile/android/app/build/outputs/bundle/release/app-release.aab`. Gradle uses your [release key](#debug-apk) when configured. Otherwise the bundle is unsigned. [Google Play](../capacitor/android-deploying-to-google-play.md) requires a signed bundle |

### Troubleshooting {#troubleshooting}

| Symptom | First checks |
| --- | --- |
| Xcode reports a missing team or profile | Check the team, bundle ID, capabilities and certificate. `IOS_TEAM_ID` overrides the team selected in Xcode |
| The shell cannot find `adb` | Install Android SDK Platform Tools and add the SDK’s `platform-tools/` directory to `PATH` |
| Gradle reports `languageVersion=21` | The camera plugin requires JDK 21. Point `JAVA_HOME` and Android Studio’s Gradle JDK to JDK 21. Run `./gradlew -q javaToolchains` in `mobile/android/` to verify discovery |
| The app opens but the feed fails to load | Open the site on the device. Check HTTPS, API cross-origin settings, and the WebView origin |
| The website changed but the app still shows old pages | Check the version under **Me** against the [live update manifest](./operations.md#hot). For a full release, confirm the new app is installed |
| Messages arrive late | Check the Reverb public key, allowed origins, and WebSocket proxy. The client refreshes unread counts on reconnection |
| Chat works but push does not | Check permission, session expiry, unread status and the queue. Inspect the [Web Push subscription](#web-push) in a browser or [GoRush logs and provider responses](#native-push) for a native app |
| Swift packages or Gradle dependencies are missing | Install dependencies in `mobile/` and sync. See the [iOS](../capacitor/ios-troubleshooting.md) or [Android](../capacitor/android-troubleshooting.md) troubleshooting guide |

## WeChat Mini Program {#wechat}

Use the `bbs` template or the full repository. The [Mini Program](https://github.com/dawnim/laravel-simple/tree/main/mini) uses Taro 4 and Vue 3. It has its own pages and navigation. It shares the [community API](https://github.com/dawnim/laravel-simple/blob/main/resources/js/api/community.ts), topic actions, message merging, and [color palettes](./forum.md#appearance) with the website. The existing forum username or email and password work here too.

### Run locally

1. Follow [Quick start](./quickstart.md) to install the community. Keep `npm run dev` running in one terminal.
2. In another terminal at the repository root, install the dependencies from `mini/package-lock.json`. Skip the copy if `mini/.env.local` exists.

   ```sh
   npm --prefix mini ci
   cp mini/.env.example mini/.env.local
   ```

3. Edit `mini/.env.local` as shown below. Replace the key with `REVERB_APP_KEY` from the server's `.env`.

   ```dotenv
   TARO_APP_SITE_URL=http://127.0.0.1:8000
   TARO_APP_REVERB_URL=ws://127.0.0.1:8080
   TARO_APP_REVERB_APP_KEY=your-local-public-key
   ```

4. Run `npm run wechat:dev`. Import **`mini/`** into WeChat DevTools. [project.config.json](https://github.com/dawnim/laravel-simple/blob/main/mini/project.config.json) points DevTools to `dist/`. The default `touristappid` is for local development. If DevTools blocks loopback requests, turn off domain checks for this local session.
5. Open a topic published on the website. Sign in, post a reply with a photo, and check it on the website. Send a direct message from a second account and verify [channel authorization](./realtime.md#channels) and the unread count. [Share a topic card](./sharing.md) and confirm the recipient opens the same topic.

The [build configuration](https://github.com/dawnim/laravel-simple/blob/main/mini/config/index.js) reads these values at compile time. Restart the watcher after changes. Development defaults to `http://127.0.0.1:8000`. Set `TARO_APP_SITE_URL` before running `npm run wechat:build`. Only `127.0.0.1` and `localhost` support HTTP.

The socket uses the site host and port by default. If Reverb uses another port, set `TARO_APP_REVERB_URL` to the gateway address without the `/app/` path. Without a public key the client syncs every 12 seconds in the foreground. The Mini Program stops syncing and closes the socket in the background, then reconnects on return. Keep `REVERB_APP_SECRET` on the server.

If a board shows a hash symbol instead of its icon, [add the icon name](./structure.md#board-icon) to `mini/.env.local` and rebuild.

### Preview on a phone and publish

Use your Mini Program AppID in `mini/project.config.json`. On a phone, loopback points to the phone itself. Follow the [main site example](./operations.md#site) to configure `mini/.env.local` with a reachable HTTPS site, its WSS gateway and the matching public key. Register the HTTPS hosts for `request`, `uploadFile`, and `downloadFile` and the WSS host for `socket` in the Mini Program console. Turn domain checks back on.

Stop the watcher before building. Both commands that compile the Mini Program write to `mini/dist/`.

```sh
npm run wechat:check
npm run wechat:build
```

Use DevTools to preview the build on a phone and upload it for review. Publishing a website build leaves the Mini Program unchanged. Keep public links such as `/t/42` routed to Go for [server-rendered HTML](./forum.md#seo).
