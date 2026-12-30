# Capacitor CLI - cap update

Updates the native plugins and dependencies referenced in `package.json`.

```bash
npx cap update [<platform>]
```

<strong>Inputs:</strong>

- `platform` (optional): `android`, `ios`

<strong>Options:</strong>

- `--deployment`: Podfile.lock won't be deleted and pod install will use `--deployment` option.

## Hooks

The following hooks are available for update command:

- `capacitor:update:before`
- `capacitor:update:after`

[More information](cli-hooks.md)

---

Contributors · dotNetkow

[Capacitor source](https://github.com/ionic-team/capacitor-docs/blob/7cc9c1f1596f1fc37832c90b5e1ee3ef159c8b01/docs/cli/commands/update.md) · Adapted for VitePress · [Apache-2.0](/licenses/capacitor.txt)
