# Capacitor CLI - cap sync

This command runs [`copy`](cli-commands-copy.md) and then [`update`](cli-commands-update.md).

```bash
npx cap sync [options] [<platform>]
```

<strong>Inputs:</strong>

- `platform` (optional): `android`, `ios`

<strong>Options:</strong>

- `--deployment`: Podfile.lock won't be deleted and pod install will use `--deployment` option.
- `--inline`: After syncing, all JS source maps will be inlined allowing for debugging an Android Web View in Chromium based browsers.

## Hooks

The following hooks are available for sync command:

- `capacitor:sync:before`
- `capacitor:sync:after`

[More information](cli-hooks.md)

---

Contributors · dotNetkow

[Capacitor source](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/cli/commands/sync.md) · Adapted for VitePress · [Apache-2.0](/licenses/capacitor.txt)
