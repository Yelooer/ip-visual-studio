# 文档索引

最后更新：2026-06-04 13:22:10 +08:00

如果后续会话中断，先看下面两个文件：

- [项目总览](./project-overview.md)
- [任务清单](./task-tracker.md)

## 使用方式

1. 先读 `project-overview.md`，快速了解技术栈、运行方式、目录结构、已确认接口和当前注意事项。
2. 再读 `task-tracker.md`，确认目前已完成事项、待办事项、时间记录和后续接手点。
3. 开始新任务前，优先以 `internal/http/router/router.go`、`main.go`、`frontend/src/router/index.js` 为入口核对改动范围。

## 当前结论

- 这是一个 `Vue 2 + Go` 的视频生成/资产管理项目。
- 原后端是 Python，目前主要业务已经迁移到 Go。
- Docker 编排、前后端构建链路和 Go 测试链路已经存在，后续预计以小改动为主。
- `pythonbackend/` 仍然保留，用于历史代码参考和媒体目录兼容，不再是主业务入口。
- 视频 API 参数已迁移到 MySQL 的 `video_provider_settings`；当前默认视频提供商为火山引擎 Visual 图生视频接口，旧 `ai_model_profiles.yaml` 仅保留为历史兼容参考。
- MySQL 已清理旧 Django/Celery/token/debug/script/canvas/vendor 表；当前只保留 26 张 Go 业务表，清理命令见 `main.go` 的 `prune-schema-plan` / `prune-schema`。

## 维护约定

- 每接到一个新任务，就在 `task-tracker.md` 里追加一行。
- 每完成一个任务，就补全完成时间、涉及文件、验证方式和结果。
- 如果发现新的架构事实或注意事项，先更新 `project-overview.md`，再继续改代码。
