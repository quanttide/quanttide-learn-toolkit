# 契约测试

跨语言数据模型一致性验证。**单一事实源是根 `tests/` 下的 Schema 与 Fixture**，由 [docs/specification](https://github.com/quanttide/quanttide-specification-of-learning-management) 推导；各语言包在自身目录内编写契约测试并引用本目录。

## 实体范围

学习管理领域核心模型：

- **Class**：学习班级（教学组织与招生）
- **Enrollment**：班级学员归属
- **Learner**：学习者
- **LearnArtifact**：学生作品

旧 Completion / Schedule / Task 模型已冻结，Schema 与 Fixture 暂留供兼容测试，待旧接口下线后移除。

| 实体 | Schema | Fixture |
|------|--------|---------|
| Class | [schemas/class.json](schemas/class.json) | [fixtures/class.json](fixtures/class.json) |
| Enrollment | [schemas/enrollment.json](schemas/enrollment.json) | [fixtures/enrollment.json](fixtures/enrollment.json) |
| Learner | [schemas/learner.json](schemas/learner.json) | [fixtures/learner.json](fixtures/learner.json) |
| LearnArtifact | [schemas/learn-artifact.json](schemas/learn-artifact.json) | [fixtures/learn-artifact.json](fixtures/learn-artifact.json) |
| Completion（冻结） | [schemas/completion.json](schemas/completion.json) | [fixtures/completion.json](fixtures/completion.json) |
| Schedule（冻结） | [schemas/schedule.json](schemas/schedule.json) | [fixtures/schedule.json](fixtures/schedule.json) |
| Task（冻结） | [schemas/task.json](schemas/task.json) | [fixtures/task.json](fixtures/task.json) |

## 设计

- **字段命名：snake_case**——与 docs/specification 的 JSON 契约示例一一对应，各语言包不做 case 转换层（Dart / JS 直接可用）。
- **实体关系**：`Class ──1:N──▶ Enrollment ◀──N:1── Learner`；`LearnArtifact` 关联 Learner、Class 与办公云 Artifact。

```
tests/
  README.md
  schemas/    # JSON Schema（draft-07）：class / enrollment / learner / learn-artifact 等
  fixtures/   # 同源标本
packages/
  typescript/tests/contract.test.ts    # TypeScript 契约验证
  go/pkg/contract_test.go              # Go 契约验证
  rust/tests/contract.rs               # Rust 契约验证
```

## 测试内容

1. **必填字段存在性** — fixture 覆盖 Schema 的 `required`；
2. **Fixture 反序列化** — 共享标本能被正确解析且关键字段值符合预期（编译期类型校验）；
3. **Round-trip** — 反序列化→再序列化→反序列化，值不变。

## 运行

```bash
cd packages/typescript && npm install && npm test
cd packages/go && go test ./...
cd packages/rust && cargo test
```

## 工作流

1. **新增/变更字段**：先改 docs/specification 的实体定义，再同步对应 Schema + fixture，最后对齐各语言模型；
2. **新增语言包**：在 `packages/{lang}/` 编写契约测试并接入本目录。
