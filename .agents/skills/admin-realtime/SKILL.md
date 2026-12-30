---
name: admin-realtime
description: 在青屿项目中接入聊天、推送和多机 WebSocket时使用。
---

# 接入聊天、推送和多机 WebSocket

- 共用现有广播网关。后台与前台频道分别鉴权，浏览器仅读取公钥和公开地址。
- 多机共用 Redis，节点 ID 唯一。断线后补拉记录，验证撤销身份和频道隔离。
