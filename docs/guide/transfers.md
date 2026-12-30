# 导入与导出

本例在「系统管理 → 岗位管理」导入一个新岗位，并导出全部启用的岗位。页面和接口都支持 CSV、XLSX 两种格式。小批量操作直接返回结果，较大的任务在后台执行，提交后可以离开页面。

## 导入一个岗位

操作账号需有 `admin.positions.index` 查看权限。按需授予导入权限 `admin.positions.import`、导出权限 `admin.positions.export`。查看「任务结果 → 导出数据」还需要 `admin.exports.index`。

选择「导入」，下载模板。保留表头和列顺序，在第二行填写岗位信息。

```text
岗位名称,岗位编码,排序,状态,备注
内容编辑,content_editor,10,1,负责日常编辑
```

- 每次上传一个文件，最大 32 MiB。CSV 使用 UTF-8 编码，XLSX 只读第一张工作表。
- 每个单元格最多 255 个字符。名称和编码必填，编码不能与文件中其他行或已有岗位重复。
- 排序填整数，默认 `0`。状态填 `1` 启用或 `2` 停用，默认 `1`。

上传后先核对预览中的前 10 行非空数据。选择「确认导入」后，系统才会校验整份文件，并在同一事务中写入岗位和操作日志。任一行校验失败，整批都不会写入。导入成功后，可按编码 `content_editor` 查询新增的岗位。

## 导出筛选结果

将状态设为「正常」，点击「查询」。在「导出」下选择「导出筛选结果 · XLSX」或 CSV。导出范围包括所有分页中账号有权查看的匹配记录。异步任务保存筛选条件，在执行时重新查询，因此实际行数可能随数据变化。

| 操作 | 直接返回结果 | 进入 `parallel` 队列 |
| --- | --- | --- |
| 导入 | 不超过 2,000 行且文件不超过 5 MiB | 超过任一限制 |
| 导出 | 不超过 10,000 条 | 超过 10,000 条 |

导入行数不含表头和空行。接口传入 `async=true` 时，小批量任务也会进入队列。

```mermaid
flowchart TD
    A["确认导入或提交导出"] --> B{"超过阈值或指定异步？"}
    B -->|否| C["同步处理"]
    C --> D["返回导入条数或直接下载"]
    B -->|是| E["返回任务 ID，进入 parallel 队列"]
    E --> F["重新校验权限并执行"]
    F -->|成功| G["查导入记录或下载导出文件"]
    F -->|失败| H["查看错误，修正文件或重试"]
```

## 查询任务和处理失败

在「岗位管理 → 导入 → 导入记录」查异步导入进度，在「任务结果 → 导出数据」下载异步导出文件。只有申请人能访问自己的任务。系统会在执行任务和下载文件时重新检查权限。

| 状态 | 处理方式 |
| --- | --- |
| 等待中 | 仅此状态可取消。长时间等待时，检查 [`parallel` 队列](./queue.md)是否有消费者。多机部署时，API 与工作进程应共用数据库、缓存和私有存储 |
| 执行失败 | 数据校验失败时，按提示修改文件并重新上传。临时故障最多尝试 3 次。未过期的失败任务可手动重试，导入重试仍使用原文件 |
| 文件已过期 | 导出文件自成功完成起保留 7 天。过期下载返回 HTTP `410`，需重新导出。调度器每小时清理过期文件 |

## 通过 API 验证导入和异步导出

以下命令会在本地测试库新增一条岗位记录。将有效的后台访问令牌放入环境变量 `ADMIN_TOKEN`。若已导入过示例岗位，请更换编码。

下载模板，追加一行数据，提交预览。核对响应中的 `data.columns` 和 `data.rows`。

```sh
base=http://127.0.0.1:8000/admin
auth="Authorization: Bearer $ADMIN_TOKEN"
curl -fsS -H "$auth" "$base/positions/import-template?format=csv" -o positions.csv
printf '内容编辑,content_editor,10,1,负责日常编辑\n' >> positions.csv
curl -fsS -H "$auth" -F file=@positions.csv "$base/positions/imports"
```

确认预览无误后，携带 `confirm=1` 再次提交同一文件。响应中的 `data.count` 应为 `1`。

```sh
curl -fsS -H "$auth" -F file=@positions.csv -F confirm=1 "$base/positions/imports"
```

指定异步导出已启用的岗位。接口返回 HTTP `202`，`data.id` 是任务编号，`data.url` 是进度查询路径。

```sh
curl -fsS -H "$auth" --json '{"format":"xlsx","status":1,"async":true}' "$base/positions/exports"
```

将 `42` 替换为实际编号，查询任务状态。

```sh
id=42
curl -fsS -H "$auth" "$base/transfers/$id"
```

当 `data.status` 为 `success` 时，下载文件并核对新增的岗位。

```sh
curl -fsS -H "$auth" "$base/exports/$id/download" -o positions.xlsx
```

## 为业务页面添加导入导出

在[代码生成器](./generator.md)启用「导入导出」，生成器会在资源目录创建 `transfers.go` 并注册接口。已有业务可参考[岗位模板](https://github.com/dawnim/laravel-go-server/blob/main/services/position_sheet.go)配置 `services.Sheet`。

- `Columns` 定义表头，`Values` 按同一顺序输出列值。
- `Parse` 解析并校验单行数据，`Validate` 检查整批数据，例如按编码查重。
- `Query` 应用筛选条件，`Scope` 按导出操作的[数据权限](./server.md)限制计数和导出查询。

已声明字段权限时，系统检查导入列的 `write`、导出列的 `export` 和筛选字段的 `filter` 权限。包含未授权字段的请求会返回 HTTP `403`。

[接口路由](https://github.com/dawnim/laravel-go-server/blob/main/routes/transfers.go) · [权限校验](https://github.com/dawnim/laravel-go-server/blob/main/services/transfers.go) · [队列任务](https://github.com/dawnim/laravel-go-server/blob/main/jobs/process_transfer.go)
