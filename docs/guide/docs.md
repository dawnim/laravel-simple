# 文档维护与发布

中英文手册、技术参考和首页都在 `docs/` 中维护。VitePress 统一输出到 `public/docs/`。独立域名和 GitHub Pages 共用构建命令，按各自的访问路径发布。

## 本地预览

在[完整克隆的 Simple 仓库](./quickstart.md#github)根目录执行以下命令。CLI 模板不含 `docs/`。Mermaid 图表使用 Laravel Admin 提供的查看器，已安装网站依赖时可跳过第一行。

```sh
npm ci
npm --prefix docs ci
npm --prefix docs run dev
```

打开终端显示的地址，在 `/` 预览中文站点，在 `/en/` 预览英文站点。修改 Markdown 后页面会自动更新。

## 维护双语内容

以[分享链接与 App 跳转](./sharing.md)为例。

| 内容 | 中文 | 英文 |
| --- | --- | --- |
| 正文 | `docs/guide/sharing.md` | `docs/en/guide/sharing.md` |
| 目录与侧栏 | `docs/README.md` | `docs/en/README.md` |
| 首页 | `docs/index.md` | `docs/en/index.md` |
| Agent 安装指南 | `docs/public/install.md` | `docs/public/en/install.md` |

新增章节时，两种语言使用相同的文件名。在两份目录的相应表格各加一行。侧栏、`llms.txt` 目录和 `llms-full.txt` 全文会在构建时更新。

跨页链接使用相对路径，例如 `[移动工程](./mobile.md#run-app)`。中英文标题可能不同，需要跨页引用的小节统一指定锚点，如 `## 首次运行 App {#run-app}`。

流程图和时序图使用 `mermaid` 代码块。读者可用图表右下角的工具栏缩放、重置、复制源码、下载 PNG 或切换全屏。

点击截图可放大查看。首页按社区和后台分组，手册按当前文章切换图片。电脑上可用左右方向键切换、鼠标滚轮缩放，按 Esc 关闭。手机上左右滑动切换，双击或双指缩放，放大后按住拖动，轻点关闭。

## 使用独立域名或 GitHub Pages

[青屿文档](https://docs.tealisle.com/)和 [GitHub Pages](https://dawnim.github.io/laravel-simple/) 可以从同一份源码分别发布。前者从域名根目录 `/` 访问，后者从项目路径 `/laravel-simple/` 访问。

### 独立域名 {#domain}

以 `https://docs.tealisle.com/` 为例。将域名解析到文档服务器并启用 HTTPS。安装依赖后，在项目根目录构建。

```sh
npm --prefix docs run build
```

在宝塔中，将 `docs.tealisle.com` 的网站根目录指向项目下的 `public/docs/`，主站仍指向 `public/`。请在本机或 CI 构建，再通过独立的临时目录[发布静态文件](./operations.md#source)。构建会先清空输出目录，避免直接在运行中的站点构建。

`DOCS_BASE` 默认是 `/`。`DOCS_ORIGIN` 默认是 `https://docs.tealisle.com`，用于生成 `llms.txt` 中的绝对地址。首页的 Agent 安装指令会采用当前站点和语言。

#### Go 如何找到安装程序

运行 `go run docs.tealisle.com/create@latest my-app --template=bbs` 时，`@latest` 指定创建工具的版本。直接获取源码时，Go 请求 `/create?go-get=1`。文档构建会将 `docs/public/create/index.html` 原样复制到 `public/docs/create/index.html`，里面有一行仓库信息。

```html
<meta name="go-import" content="docs.tealisle.com/create git https://github.com/dawnim/laravel-go-server create">
```

Go 据此到 [Server 仓库的 create 子目录](https://github.com/dawnim/laravel-go-server/tree/main/create) 查找模块，按 `create/v1.0.1` 这样的标签选择版本。模块代理或本地缓存也可以提供源码。创建工具在用户电脑上运行，从 [Simple 最新正式版](https://github.com/dawnim/laravel-simple/releases/latest) 下载 `bbs.zip`。[创建工具和模板](./quickstart.md#cli)可以分别指定版本。

在文档站的 Nginx 配置中添加以下规则，让 Go 直接拿到入口文件。发布对应的 CLI 标签后，检查模块发现和命令执行。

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

1. 在仓库的 **Settings → Pages → Build and deployment** 中，将 **Source** 设为 **GitHub Actions**。
2. 默认路径为 `/<仓库名>/`。如需自定义路径，在 **Settings → Secrets and variables → Actions → Variables** 中新增仓库变量 `DOCS_BASE`。自定义域名使用根目录时填 `/`。
3. 在 **Actions → Docs → Run workflow** 选择 `main`，部署完成后从 `github-pages` 环境打开站点。

[Docs 工作流](https://github.com/dawnim/laravel-simple/blob/main/.github/workflows/docs.yml)使用 Node.js 24。修改 `docs/` 或与论坛共用的 `resources/js/components/ImagePreview.vue` 时才会自动构建。拉取请求只检查构建，推送到 `main` 后发布到 GitHub Pages。

在本地复现项目站点时，使用与工作流相同的路径和域名。若在 Pages 上绑定自定义域名，同时将仓库变量 `DOCS_ORIGIN` 设为自己的域名，包含协议。

```sh
DOCS_BASE=/laravel-simple/ DOCS_ORIGIN=https://dawnim.github.io npm --prefix docs run build
```

每次构建都会重写 `public/docs/`。GitHub Actions 在独立工作目录中构建并上传该目录。本地验证 Pages 时，将产物挂载到 `/laravel-simple/`，打开移动开发章节，切换语言、刷新子页面并展开图表。

## 更新技术参考

- **Laravel Go**　升级依赖后运行 `npm run docs:sync`，从项目当前使用的 Go 模块同步英文原文。按输出列表更新译文、代码示例、锚点和目录，再执行 `npm run docs:sync -- --check`。
- **Laravel PHP 与 Rust**　[每日检查](https://github.com/dawnim/laravel-simple/blob/main/.github/workflows/upstream.yml)会比较这两卷的上游版本，同时检查 Laravel Go 更新。下载 `framework-review` 查看待校对清单和更新补丁，审核并合并后再发布。
- **Capacitor**　对照[卷首页](../capacitor/index.md)记录的版本与[官方仓库](https://github.com/ionic-team/capacitor-docs)，同步更新 `docs/en/capacitor/` 中的原文和 `docs/capacitor/` 下的同名中文导读。改动涉及平台配置时，同时核对[移动工程](./mobile.md)的设置。

各卷保留版本、来源、译者与许可。内部开发笔记留在本地。
