---
name: admin-testing
description: 在青屿项目中验证扩展接入和业务改动时使用。
---

# 验证扩展接入和业务改动

- 使用专用数据库。新增接口覆盖成功、越权和重复提交，改动迁移时在新库检查 admin:schema check --strict。
- 运行 go test ./...、go vet ./...、npm run types:check、npm run build。交互用真实浏览器验证。
