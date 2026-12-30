# Maintaining the docs

One VitePress site serves both languages, the reference manuals and the home page. You can publish the same Markdown files under `/docs/`, on a separate domain or through GitHub Pages.

## Local preview

Run these commands at the root of a [full Simple checkout](./quickstart.md#github). CLI templates omit `docs/`. The diagram viewer comes from Laravel Admin. Skip the first line if the website dependencies are already installed.

```sh
npm ci
npm --prefix docs ci
npm --prefix docs run dev
```

Open the address in the terminal. Preview Chinese at `/docs/` and English at `/docs/en/`. The preview updates as you edit Markdown.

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

## Publish on a custom domain or GitHub Pages

The same source files can serve both [TealIsle Docs](https://go.tealisle.com/en/) and [GitHub Pages](https://dawnim.github.io/laravel-simple/en/). The key difference is where the site starts. The domain serves the home page at `/`. The GitHub project site serves it at `/laravel-simple/`.

### Custom domain {#domain}

For `https://go.tealisle.com/`, point the hostname at your web server and enable HTTPS. After installing the dependencies, build from the project root.

```sh
DOCS_BASE=/ DOCS_ORIGIN=https://go.tealisle.com npm --prefix docs run build:pages
```

Serve the contents of `docs/.vitepress/dist/` from the document root. Keep the source checkout outside the public directory. Check `/en/guide/mobile.html` and `/en/install.md` directly.

`DOCS_BASE` is the public path with leading and trailing slashes. `DOCS_ORIGIN` is the scheme and host for absolute links in `llms.txt`. The Agent instructions on the home page use the current site and language.

The TealIsle CLI uses the `go-import` tag at `/create/` to locate the project generator. Keep `create/index.html` in the published files and allow `/create` to redirect to `/create/`. Verify that the response identifies the `laravel-go-server` repository and its `create` subdirectory.

```sh
curl -fsSL 'https://go.tealisle.com/create?go-get=1' | grep 'name="go-import"'
```

### GitHub Pages {#github-pages}

1. In **Settings → Pages → Build and deployment**, choose **GitHub Actions** as the source.
2. The default path is `/<repository>/`. To change it, set the repository variable `DOCS_BASE` in **Settings → Secrets and variables → Actions → Variables**. Use `/` for a custom domain serving the docs at its root.
3. Under **Actions → Docs → Run workflow**, select `main`. Open the site from the `github-pages` environment after deployment.

The [Docs workflow](https://github.com/dawnim/laravel-simple/blob/main/.github/workflows/docs.yml) uses Node.js 24. Only changes under `docs/` trigger an automatic build. Pull requests check the build. Pushes to `main` publish the site to GitHub Pages.

To reproduce the project site locally, build with the same path and origin as the workflow. For a custom domain on Pages, set the repository variable `DOCS_ORIGIN` to your own origin.

```sh
DOCS_BASE=/laravel-simple/ DOCS_ORIGIN=https://dawnim.github.io npm --prefix docs run build:pages
```

Both commands write to `docs/.vitepress/dist/`. Publish each output before running the other command. You can also build `public/docs/` with `npm --prefix docs run build` to serve the guide at `/docs/` alongside the community.

### Verify the deployment

Run `npm --prefix docs run build:all` to check both builds. After publishing, open the mobile guide directly, switch languages, refresh a nested page and expand a diagram. If styles or nested pages fail to load, compare `DOCS_BASE` with the public path. See [VitePress deployment](https://vitepress.dev/guide/deploy) and [GitHub Pages workflows](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages).

## Update the references

- **Laravel Go**　After upgrading the dependency, run `npm run docs:sync` to copy the English reference from the Go module used by the project. Update the translations, examples, anchors and indexes listed in the output. Run `npm run docs:sync -- --check` to verify them.
- **Laravel PHP and Rust**　The [daily workflow](https://github.com/dawnim/laravel-simple/blob/main/.github/workflows/upstream.yml) compares both references with their upstream versions and checks Laravel Go for updates. Download `framework-review` for the review list and patch. Review and merge the changes before publishing.
- **Capacitor**　Compare the revision in the [reference index](../capacitor/index.md) with the [official repository](https://github.com/ionic-team/capacitor-docs). Pair English chapters in `docs/en/capacitor/` with Chinese guides under `docs/capacitor/`. Check any platform changes against the [mobile guide](./mobile.md).

Retain the version, sources, translator credits and license for each reference. Keep private development notes outside the published site.
