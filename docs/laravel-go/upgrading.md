# 升级 Laravel Go

Laravel Go v0.7.0 中文导读 · [英文原文](../en/laravel-go/upgrading.md) · [各版本变更](./upgrade.md)

<a name="introduction"></a>
## 升级前

Laravel Go v0.7.0 仍处于测试阶段。1.0 之前的版本可能改变 API 和默认配置。先记下当前版本，再决定目标版本。

```sh
go list -m go.laravel.com
```

<a name="how-upgrades-work"></a>
## 找到对应版本的说明

每个版本都在 Go 模块内附带 `docs/upgrade.md`。官方应用骨架还提供 `.agents/skills/upgrading-laravel-go/SKILL.md`，编码助手可以按其中的步骤升级。跨版本时，按从旧到新的顺序应用每一版的变更。例如从 v0.3.0 升到 v0.7.0，依次处理 v0.4.0、v0.5.0、v0.6.0 和 v0.7.0。

<a name="running-an-upgrade"></a>
## 执行升级

使用内置升级技能时，可直接要求升级到最新版本。

```text
Upgrade Laravel to the latest version.
```

也可以明确指定版本和验证要求。

```text
请按 upgrading-laravel-go 将项目升级到 Laravel Go v0.7.0。
逐版核对 API 和配置变更，运行测试并列出部署前要检查的事项。
```

手动升级时，在项目根目录执行以下命令。示例目标为 v0.7.0。

```sh
go get go.laravel.com@v0.7.0
go mod tidy
cat "$(go list -m -f '{{.Dir}}' go.laravel.com)/docs/upgrade.md"
```

按说明查找受影响的调用，更新应用、测试和本地技能中的示例。用 `gofmt` 格式化改过的 Go 文件，随后检查代码、测试和路由。

```sh
go vet ./...
go test ./...
go run . route:list
```

发布前复查 `.env` 默认值和行为变化，尤其是重试、认证和限流。具体清单见[版本升级指南](./upgrade.md)。

<a name="adding-the-upgrade-skill-to-an-existing-application"></a>
## 为旧项目补充升级技能

若项目缺少升级技能，从[官方骨架](https://raw.githubusercontent.com/laravel/go/0.x/.agents/skills/upgrading-laravel-go/SKILL.md)获取文件，保存为 `.agents/skills/upgrading-laravel-go/SKILL.md`。在 `AGENTS.md` 的技能列表中加入 `upgrading-laravel-go`，将这两个文件一并纳入版本管理。

也可以将以下提示交给编码助手，一次完成技能安装、登记与升级。

```text
Download https://raw.githubusercontent.com/laravel/go/0.x/.agents/skills/upgrading-laravel-go/SKILL.md into .agents/skills/upgrading-laravel-go/SKILL.md, list `upgrading-laravel-go` under the Skills section of AGENTS.md if it isn't already there, and then follow that skill to upgrade this application to the latest release of go.laravel.com.
```
