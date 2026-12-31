# Maintaining the docs

Both languages and all technical references live in `docs/`. VitePress builds one static site in `public/docs/`. The documentation domain and GitHub Pages use the same build command with different base paths.

## Local preview

Run these commands at the root of a [full Simple checkout](./quickstart.md#github). CLI templates omit `docs/`. The diagram viewer comes from Laravel Admin. Skip the first line if the website dependencies are already installed.

```sh
npm ci
npm --prefix docs ci
npm --prefix docs run dev
```

Open the address in the terminal. Preview Chinese at `/` and English at `/en/`. The preview updates as you edit Markdown.

## Maintain both languages

The [sharing guide](./sharing.md) illustrates how the files fit together.

| Content | Chinese | English |
| --- | --- | --- |
| Chapter | `docs/guide/sharing.md` | `docs/en/guide/sharing.md` |
| Contents and sidebar | `docs/README.md` | `docs/en/README.md` |
| Home page | `docs/index.md` | `docs/en/index.md` |
| Agent installation guide | `docs/public/install.md` | `docs/public/en/install.md` |

Give each language the same file name. Add a row to the appropriate table in each index. The build updates the sidebars, the `llms.txt` index and the full text in `llms-full.txt`.

Link to other pages with relative paths such as `[Mobile setup](./mobile.md#run-app)`. Headings differ between languages. Give shared targets an explicit ID, for example `## Run the app {#run-app}`.

Use `mermaid` code blocks for flowcharts and sequence diagrams. The toolbar at the bottom right lets readers zoom, reset the view, copy source, save a PNG and toggle full screen.

Open a screenshot to zoom in. The homepage groups community and admin screenshots separately. In the guide, browse images within the current article. On desktop, use the left and right arrow keys to navigate, scroll to zoom and press Esc to close. On a phone, swipe between images, double-tap or pinch to zoom, drag to pan and tap once to close.

## Publish on a custom domain or GitHub Pages

The same source files can serve both [TealIsle Docs](https://docs.tealisle.com/en/) and [GitHub Pages](https://dawnim.github.io/laravel-simple/en/). The key difference is where the site starts. The domain serves the home page at `/`. The GitHub project site serves it at `/laravel-simple/`.

### Custom domain {#domain}

For `https://docs.tealisle.com/`, point the hostname at your web server and enable HTTPS. After installing the dependencies, build from the project root.

```sh
npm --prefix docs run build
```

Set the document root for `docs.tealisle.com` to `public/docs/` inside the project. Keep the main site's document root at `public/`. Build locally or in CI and [deploy the static files](./operations.md#source) from a separate staging directory. Building directly in the live directory clears it first.

`DOCS_BASE` defaults to `/`. `DOCS_ORIGIN` defaults to `https://docs.tealisle.com` and sets the domain in `llms.txt`. The Agent instructions on the homepage use the current site and language.

#### How Go finds the installer

In `go run docs.tealisle.com/create@latest my-app --template=bbs`, `@latest` selects a CLI version. The server only needs to serve `/create`. When fetching directly, Go requests `/create?go-get=1`. The build copies `docs/public/create/index.html` unchanged to `public/docs/create/index.html`. It tells Go where the module lives.

```html
<meta name="go-import" content="docs.tealisle.com/create git https://github.com/dawnim/laravel-go-server create">
```

Go looks in the [Server repository](https://github.com/dawnim/laravel-go-server/tree/main/create) under `create/` for the module and uses tags such as `create/v1.0.1`. A module proxy or cache can serve the code too. The CLI runs on the user's machine and downloads `bbs.zip` from the [latest Simple release](https://github.com/dawnim/laravel-simple/releases/latest). [CLI and template versions](./quickstart.md#cli) are independent.

To serve the module entry directly with Nginx, add this location to the docs virtual host. After publishing a matching CLI tag, check both discovery and execution.

```nginx
location = /create {
    try_files /create/index.html =404;
}
```

```sh
curl -fsSL 'https://docs.tealisle.com/create?go-get=1' | grep 'name="go-import"'
go run docs.tealisle.com/create@latest --help
```

### GitHub Pages {#github-pages}

1. In **Settings → Pages → Build and deployment**, choose **GitHub Actions** as the source.
2. The default path is `/<repository>/`. To change it, set the repository variable `DOCS_BASE` in **Settings → Secrets and variables → Actions → Variables**. Use `/` for a custom domain serving the docs at its root.
3. Under **Actions → Docs → Run workflow**, select `main`. Open the site from the `github-pages` environment after deployment.

The [Docs workflow](https://github.com/dawnim/laravel-simple/blob/main/.github/workflows/docs.yml) uses Node.js 24. Changes under `docs/` or to the shared viewer `resources/js/components/ImagePreview.vue` trigger a build. Pull requests check the build. Pushes to `main` publish the site to GitHub Pages.

To reproduce the project site locally, build with the same path and origin as the workflow. For a custom domain on Pages, set the repository variable `DOCS_ORIGIN` to your own origin.

```sh
DOCS_BASE=/laravel-simple/ DOCS_ORIGIN=https://dawnim.github.io npm --prefix docs run build
```

Each build replaces `public/docs/`. The Pages workflow uses its own checkout. For local verification, serve the output at `/laravel-simple/`. Open the mobile guide, switch languages, refresh a nested page and expand a diagram.

## Update the references

- **Laravel Go**　After upgrading the dependency, run `npm run docs:sync` to copy the English reference from the Go module used by the project. Update the translations, examples, anchors and indexes listed in the output. Run `npm run docs:sync -- --check` to verify them.
- **Laravel PHP and Rust**　The [daily workflow](https://github.com/dawnim/laravel-simple/blob/main/.github/workflows/upstream.yml) compares both references with their upstream versions and checks Laravel Go for updates. Download `framework-review` for the review list and patch. Review and merge the changes before publishing.
- **Capacitor**　Compare the revision in the [reference index](../capacitor/index.md) with the [official repository](https://github.com/ionic-team/capacitor-docs). Pair English chapters in `docs/en/capacitor/` with Chinese guides under `docs/capacitor/`. Check any platform changes against the [mobile guide](./mobile.md).

Retain the version, sources, translator credits and license for each reference. Keep private development notes outside the published site.
