# quanttide-learn-toolkit

量潮学习管理标准库——语言无关的 toolkit 包集合（`packages/`），各语言包独立演进。

## 结构

- `packages/`：语言实现包
  - [`packages/typescript/`](packages/typescript/)：TypeScript SDK（Class / Enrollment / Learner / LearnArtifact 领域模型）
  - [`packages/go/`](packages/go/)：Go 模型包（JSON 契约同源）
  - [`packages/rust/`](packages/rust/)：Rust 模型 crate（JSON 契约同源）
- `tests/`：契约测试——跨语言单一事实源（JSON Schema + Fixture），由 [docs/specification](https://github.com/quanttide/quanttide-specification-of-learning-management) 推导

## 领域模型

核心模型：

- **Class**：学习班级，教学组织与招生对象；展示投影留在 qtclass。
- **Enrollment**：班级学员归属，同一班级同一学员幂等。
- **Learner**：学习者，以 qtcloud-auth `sub` 关联身份，不复制账号资料。
- **LearnArtifact**：学生作品，只引用办公云 Artifact。

```
Class ──1:N──▶ Enrollment ◀──N:1── Learner
Learner ──1:N──▶ LearnArtifact ◀──N:1── Class
LearnArtifact ──0:N──▶ Artifact（办公云，可选 artifact_ref）
```

旧 `Completion`、`Schedule`、`Task` 模型冻结，待旧接口下线后移除。

## 开发

```bash
cd packages/typescript
npm install
npm test

cd ../go
go test ./...

cd ../rust
cargo test
```
