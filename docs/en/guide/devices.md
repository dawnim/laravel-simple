# Devices

Open **Devices** under operations to see how many devices first used your application, how many returned, and which versions reported errors. The dashboard shows today's totals. To investigate one account, choose **Login devices** on the community users page or look up the public user number in the device list.

![Device activations, daily activity and platform distribution with sample data](../../images/admin-devices-en.webp)

## Reading the numbers

| Metric | How it is counted |
| --- | --- |
| Activation | The first valid report for a platform and client UUID, including guests. A download or an older client that has never reported does not count. |
| Activity | Each device counts once per calendar day in the site's time zone. The 7-day and 30-day totals count distinct devices over each window, including today. |
| Retention | Devices are grouped by activation date. Each column shows the share active on day 1, 3, 7 or 30 after activation. If 35 of Monday's 100 new devices return on Tuesday, day 1 retention is 35%. A dash means the date has yet to arrive or no devices were activated. |
| Version adoption | The share of devices active in the last 30 days that reached the target version. The app target comes from the app update settings. When live updates are enabled, the resource target comes from `public/updates/manifest.json` and only devices running the compatible native version count. |

One phone using a browser, a standalone PWA and the Android app counts as three devices. Two accounts on the same client count as one. Each authenticated session is linked once, when it first reports successfully. Signing out ends the session and preserves the account association.

## Identifiers and access

Android and iOS use `CapacitorUpdater.getDeviceId()` for analytics. Web, PWA and WeChat Mini Program clients generate and store separate random UUIDs locally. Clearing data or reinstalling may change a UUID. Android's [Device.getId()](./mobile.md#device) remains available separately. Analytics does not collect Android IDs, advertising IDs or hardware serial numbers.

`admin_devices.device_key` stores the original client UUID. The platform and UUID form a unique pair. List and detail responses expose only the first and last four characters. Tell users what you collect, why, and for how long. Restrict access to the following permissions.

| Permission | Access |
| --- | --- |
| `admin.devices.index` | Overview and retention |
| `admin.devices.detail` | Device records, linked accounts and the last 30 days of activity |
| `admin.devices.identifier` | Reveal the complete UUID on demand, with detail access |
| `admin.devices.errors` | Client errors. Filtering by user number also requires detail access. |

The last three permissions require access to Devices and the **All data** scope. The server derives account ownership from the authenticated session. A device UUID cannot authenticate a user.

## Investigating a client error

If a user reports a location failure, find their device, check the model, OS, app and resource versions, then filter **Client errors** by device number.

- `location_timeout` means the client timed out waiting for coordinates. `location_unavailable` indicates a positioning failure. `place_lookup` indicates a failed place lookup.
- `update_download`, `update_verify` and `update_rollback` cover download failures, verification failures and rollbacks. When known, the error records the failed resource version. Device details continue to show the running version.
- `native_plugin`, `js_error` and `unhandled_rejection` cover native plugin and script errors. A crash before reporting or a device that remains offline can leave no record.

Clients report the same error code at most once per minute. The server groups reports by day, device, app version, resource version and code. Reports exclude exception text, chat content and GPS coordinates. The server resolves the request IP and keeps only the first and most recent regions in the device record.

## Integrating another application

Server provides `handlers/deviceactivity.Store` and the admin queries. Simple registers `POST /api/device-activity` in `routes/api.go` for guests and authenticated users. A minimal request looks like this.

```json
{
  "platform": "android",
  "device_key": "e44e0bde-8eb4-4d0a-b145-bced852c9b20"
}
```

Use `android`, `ios`, `web`, `pwa` or `weapp` and a lowercase UUID v4. Optional fields include `manufacturer`, `model`, `os_version`, `app_version`, `resource_version`, `channel`, `language` and `timezone`. Native builds read `VITE_APP_CHANNEL` from `mobile/.env` and default to `official`. The first report determines the channel, initial version and initial region. For errors, include `error_code` and, when known, the failed live update version in `error_version`.

The response `{"day_remaining": 3600}` gives the seconds until midnight at the site. Clients report at startup and sign-in. Resuming within 15 minutes skips a duplicate report for the same session. The first interaction after midnight triggers a new report without a background timer. Reporting failures leave the login session intact. Native push tokens still use `POST /api/devices`.

To link accounts, set `a.DeviceUsers = community.DeviceUsers` in `bootstrap/app.go`. See `handlers/community/devices.go` for session binding, public number resolution and batch account lookup. Server has no dependency on the forum user table.

## Updating an existing site

Fresh installations only need the migrations. Existing community sites also need the `device_id` column and index on `user_tokens`. Review the [schema changes](./data.md) before applying the expected additions.

```sh
./app migrate --force
./app admin:schema check --tables=user_tokens --json
./app admin:schema sync --tables=user_tokens --force
./app admin:schema check --strict
```

Existing sessions link on their next report. Counts begin when clients start reporting. Previous sign-in records cannot reconstruct historical device totals.
