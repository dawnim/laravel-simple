# 文档维护与发布

中英文手册、技术参考和首页共用一个 VitePress 站点。文档可以随应用发布到 `/docs/`，也可以独立部署到域名根目录或 GitHub Pages。三种方式使用相同的 Markdown 文件。

## 本地预览

在[完整克隆的 Simple 仓库](./quickstart.md#github)根目录执行以下命令。CLI 模板不含 `docs/`。Mermaid 图表使用 Laravel Admin 提供的查看器，已安装网站依赖时可跳过第一行。

```sh
npm ci
npm --prefix docs ci
npm --prefix docs run dev
```

打开终端显示的地址，在 `/docs/` 预览中文站点，在 `/docs/en/` 预览英文站点。修改 Markdown 后页面会自动更新。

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

## 使用独立域名或 GitHub Pages

[青屿文档](https://go.tealisle.com/)和 [GitHub Pages](https://dawnim.github.io/laravel-simple/) 可以从同一份源码分别发布。前者从域名根目录 `/` 访问，后者从项目路径 `/laravel-simple/` 访问。

### 独立域名 {#domain}

以 `https://go.tealisle.com/` 为例。将域名解析到文档服务器并启用 HTTPS。安装依赖后，在项目根目录构建。

```sh
DOCS_BASE=/ DOCS_ORIGIN=https://go.tealisle.com npm --prefix docs run build:pages
```

将 `docs/.vitepress/dist/` 中的文件发布到站点根目录。源码目录保留在公开目录之外。直接访问 `/guide/mobile.html` 和 `/install.md`，检查正文与安装指南。

`DOCS_BASE` 是以斜线开头和结尾的访问路径。`DOCS_ORIGIN` 是协议和域名，用于生成 `llms.txt` 中的绝对地址。首页的 Agent 安装指令会采用当前站点和语言。

青屿 CLI 使用 `/create/` 下的 `go-import` 标记定位创建工具。部署时保留 `create/index.html`，让 `/create` 能够重定向到 `/create/`。用以下命令确认返回的仓库和子目录分别为 `laravel-go-server` 和 `create`。

```sh
curl -fsSL 'https://go.tealisle.com/create?go-get=1' | grep 'name="go-import"'
```

### GitHub Pages {#github-pages}

1. 在仓库的 **Settings → Pages → Build and deployment** 中，将 **Source** 设为 **GitHub Actions**。
2. 默认路径为 `/<仓库名>/`。如需自定义路径，在 **Settings → Secrets and variables → Actions → Variables** 中新增仓库变量 `DOCS_BASE`。自定义域名使用根目录时填 `/`。
3. 在 **Actions → Docs → Run workflow** 选择 `main`，部署完成后从 `github-pages` 环境打开站点。

[Docs 工作流](https://github.com/dawnim/laravel-simple/blob/main/.github/workflows/docs.yml)使用 Node.js 24。只有 `docs/` 下的文件变更才会自动触发构建。拉取请求只检查构建，推送到 `main` 后发布到 GitHub Pages。

在本地复现项目站点时，使用与工作流相同的路径和域名。若在 Pages 上绑定自定义域名，同时将仓库变量 `DOCS_ORIGIN` 设为自己的域名，包含协议。

```sh
DOCS_BASE=/laravel-simple/ DOCS_ORIGIN=https://dawnim.github.io npm --prefix docs run build:pages
```

两条命令都会写入 `docs/.vitepress/dist/`。同时维护两个站点时，先发布一份构建结果，再构建另一份。若希望随社区一起发布，可运行 `npm --prefix docs run build`，将生成的 `public/docs/` 部署到主站的 `/docs/`。

### 验证发布结果

运行 `npm --prefix docs run build:all` 检查两种构建。发布后直接打开移动开发章节，切换语言、刷新子页面并展开图表。若首页能打开但子页面或样式加载失败，先检查 `DOCS_BASE` 与实际访问路径是否一致。参阅 [VitePress 部署指南](https://vitepress.dev/guide/deploy)和 [GitHub Pages 工作流](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages)。

## 更新技术参考

- **Laravel Go**　升级依赖后运行 `npm run docs:sync`，从项目当前使用的 Go 模块同步英文原文。按输出列表更新译文、代码示例、锚点和目录，再执行 `npm run docs:sync -- --check`。
- **Laravel PHP 与 Rust**　[每日检查](https://github.com/dawnim/laravel-simple/blob/main/.github/workflows/upstream.yml)会比较这两卷的上游版本，同时检查 Laravel Go 更新。下载 `framework-review` 查看待校对清单和更新补丁，审核并合并后再发布。
- **Capacitor**　对照[卷首页](../capacitor/index.md)记录的版本与[官方仓库](https://github.com/ionic-team/capacitor-docs)，同步更新 `docs/en/capacitor/` 中的原文和 `docs/capacitor/` 下的同名中文导读。改动涉及平台配置时，同时核对[移动工程](./mobile.md)的设置。

各卷保留版本、来源、译者与许可。内部开发笔记留在本地。
