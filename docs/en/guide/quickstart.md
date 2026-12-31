# Quick start

[Laravel Simple](https://github.com/dawnim/laravel-simple) includes the admin panel, TealIsle Community, iOS and Android projects and a WeChat Mini Program. The default setup uses SQLite for application data, sessions, caching and queues. You can start developing without Redis.

| Goal | Start here |
| --- | --- |
| Explore the community or develop a feature | [Install locally](#install) or [use Docker](#docker) |
| Build an admin panel on its own | [Create a project](#cli) with the `admin` template |
| Develop an iOS or Android app | Start the website, then [set up Capacitor](./mobile.md#run-app) |
| Develop a WeChat Mini Program | Install the community, then [configure Taro and WeChat DevTools](./mobile.md#wechat) |
| Extend an existing Laravel Go application | Integrate the [server package](./server.md) and [admin pages](./admin.md) |

## Install locally {#install}

Install Git, Go 1.27+ and Node.js 22.12 or later. The mobile project requires Node.js 24 or later. The examples use npm. The website also supports pnpm 10.

Use the CLI to start a new application or clone the repository to follow the full example. To have a coding assistant run the installation, select **Agent** on the [docs home page](../index.md) and copy the prompt. It asks the assistant to install the admin panel and community in a new `my-app` directory and check both home pages.

### TealIsle CLI {#cli}

Choose one command and a new directory name. By default, the CLI creates the project, runs `admin:install` and starts the development servers.

```sh
# Admin panel, community website, PWA, apps and WeChat Mini Program
go run docs.tealisle.com/create@latest my-app --template=bbs

# Admin panel only
go run docs.tealisle.com/create@latest my-admin
```

The first command runs these steps on your computer.

1. **Run the CLI.** Go fetches the `docs.tealisle.com/create` module and runs it locally. When fetching directly from source, Go reads the domain’s [`go-import` tag](./docs.md#domain) to locate the [`create` directory in the Server repository](https://github.com/dawnim/laravel-go-server/tree/main/create).
2. **Download the template.** The CLI downloads `bbs.zip` from the [latest stable Simple release](https://github.com/dawnim/laravel-simple/releases/latest). Omit `--template=bbs` to get `admin.zip`. Each template pins the Server and Admin package versions.
3. **Set up the project.** The CLI extracts the template, runs `go mod tidy` and `admin:rename`, then moves the project into `my-app/`. It runs [`admin:install`](#first-run) there to install the application and start the development servers.

The CLI and Simple ship independently. Pin both versions for a repeatable setup.

| Option | Purpose |
| --- | --- |
| `create@latest` | Use the latest CLI. To pin the tool itself, use `create@vX.Y.Z` |
| `--version=vX.Y.Z` | Select a Simple release tag. Check [Releases](https://github.com/dawnim/laravel-simple/releases) for the ZIP that matches your template |

Replace each `vX.Y.Z` with the corresponding version. The directory name is the default Go module name. Set `--module=example.com/my-app` to use another module path.

You can also specify `--pm=pnpm` and `--database=mariadb`. To stop early, choose one option.

- `--no-install` resolves Go dependencies and sets the module name, then exits. Run `go run . admin:install` from the project root when ready.
- `--no-dev` exits after installation. Start the servers later with `npm run dev` or `pnpm dev`.

### Clone from GitHub {#github}

Cloning includes the community example, Git history, documentation, deployment script and workflows. CLI templates omit `docs/`, `deploy.sh` and workflows.

```sh
git clone https://github.com/dawnim/laravel-simple.git my-app
cd my-app
go run . admin:install
```

To [rename the project](#rename) or [use a separate database](#database), see the instructions below before running the last command.

### First run {#first-run}

The installer creates `.env`, generates application and WebSocket keys, runs migrations, seeds the database and installs the web dependencies. Enter an administrator password when prompted. Leave it blank to generate a password that the terminal displays once.

Development servers start automatically. Press Ctrl+C to stop them. Run `npm run dev` from the project directory to start them again. For pnpm, add `--pm=pnpm` to the installation command and use `pnpm dev` on subsequent runs.

| Service | Default address | Purpose |
| --- | --- | --- |
| Home page | [127.0.0.1:8000](http://127.0.0.1:8000/) | Community projects open the forum. Admin-only projects redirect to `/admin/` |
| Admin panel | [127.0.0.1:8000/admin/](http://127.0.0.1:8000/admin/) | Sign in as `admin` with the password from installation |
| WebSocket | `127.0.0.1:8080` | Deliver live events to the community and admin panel |
| Vite | `127.0.0.1:5173` | Serve development assets and hot updates. Open the website on port 8000 |

```mermaid
flowchart TD
    A[npm run dev or pnpm dev] --> B[Vite · 5173]
    A --> C[Air compiles the Go app]
    C --> D[admin:start]
    D --> E[Website and admin · 8000]
    D --> F[WebSocket · 8080]
    D --> G[Workers and scheduler]
```

### Verify the installation

For the admin template, sign in to the [admin panel](http://127.0.0.1:8000/admin/). For the community template, also verify that moderation changes appear on the site.

1. Register a community account and publish a short post in General Discussion.
2. Sign in to the admin panel. Under **Community → Topics**, pin the post.
3. Refresh the community feed and check that the post appears at the top. Unpin it when finished.

If a page fails to load, open a second terminal at the project root and run `go run . admin:status --wait=60s` to check HTTP, queue workers, the scheduler and WebSocket.

### Mobile web, PWA and apps

Open the site on a phone to see the mobile layout. With HTTPS enabled, add the [PWA](./mobile.md#web) to the home screen. Both update with the website.

The `bbs` template and full repository include two other projects. Keep the development servers running and open another terminal at the project root. Install dependencies for your target and configure the local endpoints and Reverb public key.

| Target | Install once | Run after configuration |
| --- | --- | --- |
| [iOS and Android](./mobile.md#local) | `npm --prefix mobile ci` | Run `npm run ios` or `npm run android`, then launch from the native IDE |
| [WeChat Mini Program](./mobile.md#wechat) | `npm --prefix mini ci` | Run `npm run wechat:dev` and import `mini/` into WeChat DevTools |

See the [community frontend](./frontend.md#clients) to find each client’s pages and the [mobile command reference](./mobile.md#build) for builds and packaging.

## Run with Docker {#docker}

With Docker Compose installed, run the following command at the repository root. The image build installs the Go and web dependencies.

```sh
docker compose up --build
```

On first launch, run `docker compose logs init` in a second terminal to find the generated password. The website and admin URLs are the same as above. Compose exposes ports 8000 and 8080 on the local machine. Use `docker compose down` to stop the services and keep the database, keys and uploads in the `storage` volume.

## Customize the installation

### Project name and module path {#rename}

After cloning the repository, run this command at the project root before installation.

```sh
go run . admin:rename example.com/my-app
```

The command updates the Go module path and local imports. It uses `my-app` for the project name and updates the root npm package and lockfile, default cache prefix, Reverb identifiers and systemd service description. It preserves the directory name, database connection and keys. Configure [mobile app identifiers](./mobile.md#app-links) separately and set the WeChat AppID in `mini/project.config.json`.

### Use a separate database {#database}

Create an empty database first. For a new MariaDB installation, run this command before creating `.env`. It replaces the default install command.

```sh
go run . admin:install --database=mariadb
```

When prompted, enter a connection URL such as `mariadb://app:password@127.0.0.1:3306/my_app`. URL-encode special characters in the password. The installer saves the URL in the new `.env` file. If you already set `DATABASE_URL`, its scheme must match `--database`.

::: tip First-time configuration
Leave `.env.example` in place and let the installer create `.env`. Copying the template as-is leaves the Reverb credentials empty, which can prevent the application from starting the installer.
:::

For multiple instances, share the database, cache and queues. See [Deployment and maintenance](./operations.md).

### Options for `go run . admin:install`

Only the installer accepts `--skip-frontend` and `--no-interaction`. With the CLI, create the project using `--no-install`, then run the installer from the new project directory.

| Option | Effect |
| --- | --- |
| `--pm=pnpm` | Use pnpm. The installer selects npm when both lockfiles exist |
| `--no-dev` | Exit after installing dependencies, useful in CI |
| `--skip-frontend` | Initialize the server only, useful for images with compiled web assets |
| `--no-interaction` | Skip prompts. Set the initial password through `ADMIN_PASSWORD` if needed |
| `--database` | Choose `sqlite`, `mariadb`, `mysql` or `postgres` |

## Create a project with local packages {#local-create}

To develop both packages locally, clone `laravel-go-server`, `laravel-admin` and `laravel-simple` into the same parent directory. Run `npm ci && npm run build` in `laravel-admin`. From `laravel-go-server`, choose one command and a destination that does not yet exist.

```sh
# Admin panel only (the default template)
go run ./create/main.go ../my-admin --local

# Admin panel, community website, apps and WeChat Mini Program
go run ./create/main.go ../my-forum --local --template=bbs --pm=pnpm --module=example.com/my-forum
```

Local creation requires a Simple Git checkout that includes `scripts/templates/`. Neither local option accepts `--version`.

- `--source=../laravel-simple` selects a local Simple checkout and keeps the package versions pinned by the template.
- `--local` uses `../laravel-simple` by default and copies both sibling packages into `.tealisle/` in the new project. Combine it with `--source` to select a different checkout.

### Maintain the templates

Run these commands in the Simple repository root to inspect the release packages. Each ZIP includes both lockfiles. The CLI keeps the one for the selected package manager.

```sh
go run ./scripts/templates admin > admin.zip
go run ./scripts/templates bbs > bbs.zip
```

When you push a stable Simple tag, the installation workflow tests both templates and attaches the ZIPs to the GitHub release once the checks pass. Template updates do not require a new CLI release.
