---
name: admin-queues
description: 在青屿项目中接入队列、调度和重试时使用。
---

# 接入队列、调度和重试

- 按业务区分串行队列。独立工作使用并发队列，广播进入 broadcast。
- 事务提交后入队。重试按请求号幂等，重新检查用户权限。用 admin:status 检查进程。
