# Changelog

## [Unreleased]

### Added

- `Learner.bio` 公开展示介绍；`note` 收为内部管理备注
- `LearnArtifact.artifact_refs` 支持关联多个办公产物

### Changed

- 破坏性：`LearnArtifact.artifact_ref` 单值字段改为 `artifact_refs` 列表

## 0.1.0 - 2026-08-31

### Added

- 初始化 TypeScript 包：Learner、Completion、Schedule、Task 领域模型，字段与 JSON 契约（docs/specification）一一对应（snake_case）
- 契约测试接入根 `tests/`（Schema + Fixture）：必填字段存在性、编译期类型校验、Round-trip
