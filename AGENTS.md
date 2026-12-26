# Laravel Simple

- 保留官方骨架、main.go 和 bootstrap.Options()。按 .agents/skills/writing-laravel-go-apps 查当前框架文档。
- 路由在 routes，处理器按资源放 handlers，模型和权限在 models，迁移在 database/migrations。按需读 .agents/skills 下对应技能。
- 只做装配和业务示例，通用能力回扩展实现。后台走 /admin/，普通用户走 /api/，两类身份隔离。
- Vue 通过 createAdmin 接入，入口为 admin/src/main.ts，业务页面放 admin/src/views。复用统一组件和样式。
- 开发 npm run dev，生产 ./app admin:start。调度和每条串行队列各一份。并发队列只有一处管理伸缩。多网关开启 Redis 分发。
- 业务查询和导出按动作校验数据权限。示例数据和业务菜单只放在宿主。
- 本地允许联调两个扩展。发布锁定正式版本，交付前测试全新安装和升级。
- 先审视能删的代码，再运行 gofmt、go test ./...、go vet ./...、npm run types:check 和 npm run build。测试只用隔离库。
- 除 AGENTS.md 及其配套指引外，文档和验收截图只保存在本地。
