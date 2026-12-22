/**
 * 契约测试：以根 tests/ 的 Schema + Fixture 验证 TypeScript 模型。
 *
 * 单一事实源是根 tests/（schemas/ + fixtures/），由 docs/specification 推导。
 * 测试内容：必填字段存在性 → 编译期类型校验 → Round-trip。
 */
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

import type { Class, Enrollment, Learner, LearnArtifact } from "../src/index.js";

const ROOT = join(dirname(fileURLToPath(import.meta.url)), "..", "..", "..", "tests");
const FIXTURES = join(ROOT, "fixtures");
const SCHEMAS = join(ROOT, "schemas");

function fixture(name: string): string {
  return readFileSync(join(FIXTURES, `${name}.json`), "utf-8");
}

function fixtureDict(name: string): Record<string, unknown> {
  return JSON.parse(fixture(name)) as Record<string, unknown>;
}

/** 校验 fixture 覆盖 Schema 的必填字段（轻量实现，对齐 Go 侧契约测试）。 */
function hasRequired(data: Record<string, unknown>, schemaName: string): void {
  const schema = JSON.parse(
    readFileSync(join(SCHEMAS, `${schemaName}.json`), "utf-8"),
  ) as { required?: string[] };
  const missing = (schema.required ?? []).filter((key) => !(key in data));
  expect(missing, `${schemaName} 缺少必填字段`).toEqual([]);
}

/** Round-trip：序列化→反序列化后值不变。 */
function roundTrip<T>(value: T): T {
  return JSON.parse(JSON.stringify(value)) as T;
}

describe("contract", () => {
  it("learner 覆盖 Schema 必填字段，且类型与关键值符合预期", () => {
    const data = fixtureDict("learner");
    hasRequired(data, "learner");
    const learner = JSON.parse(fixture("learner")) as Learner;
    expect(learner.id).toBe("550e8400-e29b-41d4-a716-446655440000");
    expect(learner.user_id).toBe("6f9619ff-8b86-d011-b42d-00cf4fc964ff");
    expect(learner.name).toBe("张三");
    expect(learner.badge).toBe("1 个游戏");
    expect(learner.bio).toBe("2026 秋季班");
    expect(learner.note).toBe("内部备注");
    expect(roundTrip(learner)).toEqual(learner);
  });

  it("class 覆盖 Schema 必填字段，status 为三态枚举", () => {
    const data = fixtureDict("class");
    hasRequired(data, "class");
    const cls = JSON.parse(fixture("class")) as Class;
    expect(cls.id).toBe("demo-programming-1");
    expect(["recruiting", "running", "closed"]).toContain(cls.status);
    expect(cls.quota).toBe("免费 3~5 名");
    expect(roundTrip(cls)).toEqual(cls);
  });

  it("enrollment 覆盖 Schema 必填字段，关联班级与学员", () => {
    const data = fixtureDict("enrollment");
    hasRequired(data, "enrollment");
    const enrollment = JSON.parse(fixture("enrollment")) as Enrollment;
    expect(enrollment.class_id).toBe("demo-programming-1");
    expect(enrollment.learner_id).toBe("550e8400-e29b-41d4-a716-446655440000");
    expect(enrollment.username).toBe("zhangsan");
    expect(roundTrip(enrollment)).toEqual(enrollment);
  });

  it("learn-artifact 覆盖 Schema 必填字段，只引用办公产物", () => {
    const data = fixtureDict("learn-artifact");
    hasRequired(data, "learn-artifact");
    const artifact = JSON.parse(fixture("learn-artifact")) as LearnArtifact;
    expect(artifact.id).toBe("artifact-chuanchuan");
    expect(artifact.class_id).toBe("demo-programming-1");
    expect(artifact.class_name).toBe("AI编程班");
    expect(artifact.action).toBe("打开作品 →");
    expect(artifact.artifact_refs).toEqual([
      "artifact-office-1",
      "artifact-office-2",
    ]);
    expect(roundTrip(artifact)).toEqual(artifact);
  });
});
