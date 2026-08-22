# 数据库迁移说明

系统使用 GORM AutoMigrate,服务启动时自动:

1. 创建缺失的表(users/projects/project_members/bugs/comments/attachments/bug_histories/notifications)
2. 补齐缺失的列与索引(bugs 的 project_id/assignee_id/creator_id/status/created_at/updated_at/bug_no 等)

因此**升级版本时无需手动执行 SQL**,直接重启服务即可完成结构迁移。

如需查看完整表结构,参考 `internal/model/model.go` 中的 GORM 定义。
