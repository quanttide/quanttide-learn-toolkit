# Changelog

## [0.2.0] - 2026-12-22

### Added

- Class 新增展示投影字段 `signup`（label / href）、`note`、`sections`（label / items）：Go / TypeScript / Rust 模型、JSON Schema 与 fixture 同步；原 qtclass 侧车班级展示投影归位 Class
- 新增 Class、Enrollment、LearnArtifact 三语言模型与 JSON Schema / fixture 契约测试
- 新增 ClassStatus 三态枚举（recruiting / running / closed）
- Learner 新增展示字段 `name`、`badge`、`note`；LearnArtifact 新增 `class_name` 班级展示名
- Learner 新增 `bio` 公开展示介绍，`note` 收为内部备注；公开学员卡投影为 `name`、`badge`、`bio`
- LearnArtifact 改为 `artifact_refs` 列表，支持关联多个办公产物；单值 `artifact_ref` 废弃

### Changed

- Learner 契约移除 `schedule_id`；展示字段服务学员侧投影，账号资料仍归身份云
- 契约字段 `artifact_ref` → `artifact_refs` 属破坏性变更，消费方需按新字段迁移

### Removed

- 移除旧 Completion / Schedule / Task 模型、Schema、fixture 与契约测试（学习云旧接口已下线）

## [0.1.0] - 2026-08-31

### Added

- 初始化 `packages/typescript`：TypeScript SDK，实现 Learner × Completion（标准实体）与 Schedule + Task（核心领域模型）
- 初始化 `packages/go`：Go 模型包，字段与根 JSON 契约保持一致
- 初始化 `packages/rust`：Rust 模型 crate，字段与根 JSON 契约保持一致
- 建立根 `tests/` 契约测试体系（JSON Schema + Fixture，引用 docs/specification）
- 三语言契约测试复用同一组 fixtures，验证反序列化与 round-trip 一致性
- GitHub Actions 流水线：`ci-typescript.yml`（push/PR 校验）+ `publish-typescript.yml`（Release 触发，tag 前缀 `typescript/`，发布到 npm）
