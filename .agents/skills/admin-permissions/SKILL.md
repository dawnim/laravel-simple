---
name: admin-permissions
description: 在青屿项目中调整菜单、按钮、字段或数据权限时使用。
---

# 调整菜单、按钮、字段或数据权限

- 在资源声明 Fields，逐项开放 read、write、filter、sort、export。使用同一权限检查列表、详情、更新和导入导出。
- 用普通账号覆盖越权、账号归属和多角色范围。运行 `go run . admin:check`。
