# quanttide-learn

量潮学习管理 TypeScript SDK。

领域模型（Class / Enrollment / Learner / LearnArtifact）实现自 [docs/specification](https://github.com/quanttide/quanttide-specification-of-learning-management)，字段与 JSON 契约一一对应（snake_case，无 case 转换层）。旧 Completion / Schedule / Task 模型冻结，待旧接口下线后移除。

## 安装

```bash
npm install quanttide-learn
```

## 使用

```ts
import type { Class, Enrollment, Learner, LearnArtifact } from "quanttide-learn";

const cls: Class = {
  id: "demo-programming-1",
  course: "demo-code",
  name: "首期",
  status: "recruiting",
  quota: "免费 3~5 名",
};

const enrollment: Enrollment = {
  class_id: cls.id,
  learner_id: "550e8400-e29b-41d4-a716-446655440000",
  username: "zhangsan",
};
```

## 开发

```bash
npm install
npm test        # 契约测试（引用根 tests/ 的 Schema + Fixture）
npm run build   # 构建 dist/（tsc）
npm run typecheck
```
