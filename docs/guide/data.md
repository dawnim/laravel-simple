# 数据库结构同步

`migrate` 执行尚未运行的迁移。`admin:schema check` 比较当前数据库和目标结构，即使迁移记录一致，也能发现缺失的字段或索引。`admin:schema sync` 根据检查结果执行可自动处理的变更，随后重新检查。

**结构快照只记录表结构和迁移信息，不包含业务数据。** 生产数据库的备份和恢复由运维系统负责。

## 修改表结构后更新快照

开发阶段可以直接修改原建表迁移，新增数据表时单独创建迁移。`migrate` 会跳过已经执行过的迁移。例如，给已有的主题表补一个普通索引时，空库安装会创建该索引，原开发库则需要额外同步。

在开发或测试环境的应用根目录执行以下命令。

```sh
go run . migrate
go run . admin:schema snapshot
go run . admin:schema check --json
```

`snapshot` 在临时数据库中加载已有的结构基线，再执行迁移，生成 `database/schema/<连接名>-<数据库类型>.json`。因此，直接在开发库中手工添加的索引不会自动写入快照。请在迁移中声明需要保留的结构。

| 项目 | 做法 |
| --- | --- |
| 数据库类型 | Simple 分别维护 MariaDB、MySQL、PostgreSQL 和 SQLite 的快照，例如 `default-mariadb.json`。切换到对应数据库后分别生成 |
| 临时数据库 | SQLite 使用内存库。其他数据库需要创建和删除临时库的权限 |
| 其他连接 | 使用已配置的连接名，例如 `--database=reporting`。生成、检查和同步时使用同一连接 |
| 第三方表 | 在环境变量中设置 `ADMIN_SCHEMA_KEEP=partner_events,external_jobs`，检查和同步会跳过指定表。快照仍然覆盖全部迁移 |

Simple 在 [bootstrap/app.go](https://github.com/dawnim/laravel-simple/blob/main/bootstrap/app.go) 中设置 `a.Application = Options`，并通过 [schema.Dumps](https://github.com/dawnim/laravel-simple/blob/main/database/schema/schema.go) 将快照嵌入可执行文件。更新后将快照和迁移一起纳入版本管理，并重新构建应用。

## 判断哪些差异可以自动处理

`check` 只读，比较迁移记录、表、字段、索引、注释和约束。JSON 中的 `count` 表示差异数量。逐项查看 `changes` 中的当前结构 `current`、目标结构 `target` 和风险等级 `risk`。可执行的 SQL 见 `statements`。

| 风险等级 | 示例 | 处理方式 |
| --- | --- | --- |
| `additive` | 补建缺失表、可直接添加的列或普通索引 | `sync` 默认执行 |
| `destructive` | 删除列、更改列类型、添加唯一索引 | 审阅 SQL 后，显式添加 `--prune` 才会执行 |
| `manual` | 迁移记录不一致，或当前数据库无法自动执行的变更 | 核对迁移历史，必要时编写迁移单独处理 |

只补齐开发库中主题表的普通索引时，可将检查和同步限定到同一张表，最后复查整个数据库。

```sh
go run . admin:schema check --tables=bbs_topics --json
go run . admin:schema sync --tables=bbs_topics
go run . admin:schema check --strict
```

`--tables` 支持逗号分隔的表名，仅适用于 `check` 和 `sync`。迁移记录与快照不一致时，`sync` 会停止。先核对应用版本和 `migrate:status`，再执行缺少的迁移。

## 部署到生产环境

从 v1.1.1 升级社区时，先按[积分迁移步骤](./operations.md#points-upgrade)停止旧版写入并核对旧账。

在一台机器上使用新版本程序执行升级，先核对迁移，再检查实际结构。

```sh
./app migrate:status
./app migrate --force
./app admin:schema check --json
```

若检查发现仍需补齐的表或索引，先确认 SQL 和影响范围。以下示例仅同步论坛主题和正文表。

```sh
./app admin:schema check --tables=bbs_topics,bbs_posts --json
./app admin:schema sync --tables=bbs_topics,bbs_posts --force
./app admin:schema check --strict
```

`check --strict` 发现差异，或 `sync` 成功执行后仍有差异时，退出码为 `3`。可在持续集成中据此阻止发布。

::: warning 生产环境中的删除操作
`--force` 允许在生产环境同步。`--prune` 会执行选定范围内**所有**可执行的破坏性变更，可能导致数据丢失。使用前以相同的表范围审阅 SQL，并确认备份可恢复。字段改名如果显示为「删除旧列、新增列」，请单独编写迁移保留原数据。MariaDB 和 MySQL 中断后可能已有部分变更生效，重试前应重新检查。
:::

[结构检查命令源码](https://github.com/dawnim/laravel-go-server/blob/main/commands/schema.go)
