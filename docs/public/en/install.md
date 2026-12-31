# TealIsle Admin installation guide

Install the admin panel and community in a new directory. The defaults are npm and SQLite. Check the destination, tool versions and ports first. Preserve existing databases, configuration files and running services.

## Install the example project

Use Git, Go 1.27+ and Node.js 22.12 or later. Mobile development requires Node.js 24 or later.

Choose one installation method. The CLI downloads a template from the [latest stable Simple release](https://github.com/dawnim/laravel-simple/releases/latest) by default. The following command uses `bbs.zip` for the community. Omit `--template=bbs` to use `admin.zip` for the admin panel alone.

```sh
go run docs.tealisle.com/create@latest my-app --template=bbs --no-install
cd my-app
go run . admin:install --no-dev --no-interaction
npm run dev
```

`@latest` selects the latest CLI. If the user requests a particular Simple release, append `--version=vX.Y.Z` to the first command, replacing `vX.Y.Z` with the requested tag. Check its [release assets](https://github.com/dawnim/laravel-simple/releases) first. If the ZIP is missing, report the problem without switching versions.

To keep the full repository, or if the CLI domain is unavailable, use GitHub. Only start in an unused directory.

```sh
git clone https://github.com/dawnim/laravel-simple.git my-app
cd my-app
go run . admin:install --no-dev --no-interaction
npm run dev
```

The installer creates `.env`, generates keys, initializes the database and installs web dependencies. Read the generated administrator password in the local terminal. Keep credentials, local configuration and uploads out of the report.

For pnpm 10, add `--pm=pnpm` to `admin:install` and, if using the CLI, to `create` as well. Replace the last line with `pnpm dev`. To restart the servers later, repeat only the last line from the project root.

## Use local packages

Use this option when all three repositories share a parent directory. Run `npm ci && npm run build` in `laravel-admin`, then choose one command below from `laravel-go-server`. Use a new destination directory.

```sh
# Community website, admin panel and mobile projects
go run ./create/main.go ../my-app --local --template=bbs

# Admin panel only
go run ./create/main.go ../my-app --local --template=admin
```

`--local` builds the template from the sibling Simple checkout and uses the two local packages. Add `--source=../laravel-simple` to specify the source directory. Using `--source` alone keeps the package versions pinned by the template. Omit `--version` with local sources.

The CLI installs the project and starts the development servers by default. Set the Go module path with `--module=example.com/my-app`. With `--no-install`, the CLI exits after resolving Go dependencies and setting the module name. The `bbs` template includes [shared frontend code](guide/frontend.html).

## Mobile development

The mobile site and PWA use the web build. To test the other clients, install the corresponding dependencies from the project root.

- [iOS and Android](guide/mobile.html#local) — Run `npm --prefix mobile ci`. Set the local server URL and public key in `mobile/.env.local`, then run `npm run ios` or `npm run android`.
- [WeChat Mini Program](guide/mobile.html#wechat) — Run `npm --prefix mini ci`. Set the local site and WebSocket connection in `mini/.env.local`, then run `npm run wechat:dev`. Import `mini/` in WeChat DevTools.

Both example files point to the production site. Check the target before local testing and preserve existing settings.

## Verify the installation

1. In a second terminal at the project root, run `go run . admin:status --wait=60s` to check the processes.
2. Open <http://127.0.0.1:8000/admin/> and verify the sign-in page. The default administrator is `admin`.
3. For the community template, check the home page at <http://127.0.0.1:8000/>. Community members register separately.
4. Report the project path, start command and working URLs. If a step failed, report the error and leave the environment intact for diagnosis.
