---
name: admin-crud
description: 在青屿项目中创建后台资源或修改管理接口时使用。
---

# 创建后台资源或修改管理接口

- 在宿主根目录用 `go run . admin:generate TABLE --preview` 核对文件。
- 通用资源追加到 `routes/admin.go` 的 `Resources`，不单独创建路由文件。手写接口在 `Admin` 中显式绑定请求方法、路径、处理器和权限，操作权限在 `Menus` 声明。
- 用 `go run . admin:inspect --permission=app.TABLE.index` 核对注册结果，将 TABLE 换成表名。改建表迁移后更新结构快照，保留业务审核和归属校验。
