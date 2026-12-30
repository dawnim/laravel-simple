# Capacitor CLI - cap copy

Copy the web app build and Capacitor configuration file into the native platform project. Run this each time you make changes to your web app or change a configuration value.

```bash
npx cap copy [<platform>]
```

<strong>Inputs:</strong>

- `platform` (optional): `android`, `ios`

<strong>Options:</strong>

- `--inline`: After syncing, all JS source maps will be inlined allowing for debugging an Android Web View in Chromium based browsers.

## Hooks

The following hooks are available for copy command:

- `capacitor:copy:before`
- `capacitor:copy:after`

[More information](cli-hooks.md)

---

Contributors · dotNetkow

[Capacitor source](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/cli/commands/copy.md) · Adapted for VitePress · [Apache-2.0](/licenses/capacitor.txt)
