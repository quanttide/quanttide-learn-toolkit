use std::fs;
use std::path::PathBuf;

use quanttide_learn::{Class, ClassStatus, Enrollment, LearnArtifact, Learner};
use serde::de::DeserializeOwned;
use serde::Serialize;
use serde_json::Value;

fn fixture_path(name: &str) -> PathBuf {
    PathBuf::from(env!("CARGO_MANIFEST_DIR"))
        .join("../../tests/fixtures")
        .join(format!("{name}.json"))
}

fn fixture(name: &str) -> String {
    fs::read_to_string(fixture_path(name)).expect("fixture should be readable")
}

fn has_fields(name: &str, required: &[&str]) -> Value {
    let value: Value = serde_json::from_str(&fixture(name)).expect("fixture should parse");
    for key in required {
        assert!(
            value.get(key).is_some(),
            "{name} missing required field {key}"
        );
    }
    value
}

fn round_trip<T>(value: &T) -> T
where
    T: Serialize + DeserializeOwned,
{
    serde_json::from_value(serde_json::to_value(value).expect("serialize")).expect("deserialize")
}

#[test]
fn learner_contract() {
    has_fields("learner", &["id"]);
    let learner: Learner = serde_json::from_str(&fixture("learner")).expect("learner");
    assert_eq!(learner.id, "550e8400-e29b-41d4-a716-446655440000");
    assert_eq!(
        learner.user_id.as_deref(),
        Some("6f9619ff-8b86-d011-b42d-00cf4fc964ff")
    );
    assert_eq!(learner.name.as_deref(), Some("张三"));
    assert_eq!(learner.badge.as_deref(), Some("1 个游戏"));
    assert_eq!(learner.bio.as_deref(), Some("2026 秋季班"));
    assert_eq!(learner.note.as_deref(), Some("内部备注"));
    assert_eq!(round_trip(&learner), learner);
}

#[test]
fn class_contract() {
    has_fields("class", &["id", "course", "name", "status"]);
    let class: Class = serde_json::from_str(&fixture("class")).expect("class");
    assert_eq!(class.id, "demo-programming-1");
    assert_eq!(class.status, ClassStatus::Recruiting);
    assert_eq!(class.quota.as_deref(), Some("免费 3~5 名"));
    assert_eq!(round_trip(&class), class);
}

#[test]
fn enrollment_contract() {
    has_fields("enrollment", &["class_id", "learner_id", "username"]);
    let enrollment: Enrollment = serde_json::from_str(&fixture("enrollment")).expect("enrollment");
    assert_eq!(enrollment.class_id, "demo-programming-1");
    assert_eq!(enrollment.learner_id, "550e8400-e29b-41d4-a716-446655440000");
    assert_eq!(enrollment.username, "zhangsan");
    assert_eq!(round_trip(&enrollment), enrollment);
}

#[test]
fn learn_artifact_contract() {
    has_fields(
        "learn-artifact",
        &["id", "learner_id", "class_id", "title", "note", "state", "url"],
    );
    let artifact: LearnArtifact =
        serde_json::from_str(&fixture("learn-artifact")).expect("learn-artifact");
    assert_eq!(artifact.id, "artifact-chuanchuan");
    assert_eq!(artifact.class_id, "demo-programming-1");
    assert_eq!(artifact.class_name.as_deref(), Some("AI编程班"));
    assert_eq!(artifact.action.as_deref(), Some("打开作品 →"));
    assert_eq!(
        artifact.artifact_refs.as_ref(),
        Some(&vec![
            "artifact-office-1".to_string(),
            "artifact-office-2".to_string()
        ])
    );
    assert_eq!(round_trip(&artifact), artifact);
}
