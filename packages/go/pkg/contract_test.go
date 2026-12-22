package learn_test

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	learn "github.com/quanttide/quanttide-learn-toolkit/packages/go/pkg"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("../../../tests/fixtures/" + name + ".json")
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func hasFields(t *testing.T, data []byte, required ...string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	for _, key := range required {
		if _, ok := m[key]; !ok {
			t.Fatalf("fixture missing required field %q", key)
		}
	}
	return m
}

func roundTrip[T any](t *testing.T, value T) T {
	t.Helper()
	out, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back T
	if err := json.Unmarshal(out, &back); err != nil {
		t.Fatalf("unmarshal round-trip: %v", err)
	}
	return back
}

func TestContractLearner(t *testing.T) {
	data := fixture(t, "learner")
	hasFields(t, data, "id")
	var learner learn.Learner
	if err := json.Unmarshal(data, &learner); err != nil {
		t.Fatal(err)
	}
	if learner.ID != "550e8400-e29b-41d4-a716-446655440000" || learner.UserID != "6f9619ff-8b86-d011-b42d-00cf4fc964ff" {
		t.Fatalf("learner = %+v", learner)
	}
	if learner.Name != "张三" || learner.Badge != "1 个游戏" || learner.Bio != "2026 秋季班" || learner.Note != "内部备注" {
		t.Fatalf("learner display = %+v", learner)
	}
	if !reflect.DeepEqual(roundTrip(t, learner), learner) {
		t.Fatalf("learner round-trip mismatch")
	}
}

func TestContractClass(t *testing.T) {
	data := fixture(t, "class")
	hasFields(t, data, "id", "course", "name", "status")
	var class learn.Class
	if err := json.Unmarshal(data, &class); err != nil {
		t.Fatal(err)
	}
	if class.ID != "demo-programming-1" || class.Status != learn.ClassStatusRecruiting || class.Quota != "免费 3~5 名" {
		t.Fatalf("class = %+v", class)
	}
	if class.Signup == nil || class.Signup.Label != "发邮件报名" || class.Signup.Href != "mailto:class@quanttide.cn" {
		t.Fatalf("class signup = %+v", class.Signup)
	}
	if class.Note != "班级备注" || len(class.Sections) != 1 || class.Sections[0].Label != "安排" || len(class.Sections[0].Items) != 2 {
		t.Fatalf("class display = %+v", class)
	}
	if !reflect.DeepEqual(roundTrip(t, class), class) {
		t.Fatalf("class round-trip mismatch")
	}
}

func TestContractEnrollment(t *testing.T) {
	data := fixture(t, "enrollment")
	hasFields(t, data, "class_id", "learner_id", "username")
	var enrollment learn.Enrollment
	if err := json.Unmarshal(data, &enrollment); err != nil {
		t.Fatal(err)
	}
	if enrollment.ClassID != "demo-programming-1" || enrollment.LearnerID != "550e8400-e29b-41d4-a716-446655440000" || enrollment.Username != "zhangsan" {
		t.Fatalf("enrollment = %+v", enrollment)
	}
	if !reflect.DeepEqual(roundTrip(t, enrollment), enrollment) {
		t.Fatalf("enrollment round-trip mismatch")
	}
}

func TestContractLearnArtifact(t *testing.T) {
	data := fixture(t, "learn-artifact")
	hasFields(t, data, "id", "learner_id", "class_id", "title", "note", "state", "url")
	var artifact learn.LearnArtifact
	if err := json.Unmarshal(data, &artifact); err != nil {
		t.Fatal(err)
	}
	if artifact.ID != "artifact-chuanchuan" || artifact.ClassID != "demo-programming-1" || artifact.ClassName != "AI编程班" || artifact.Action != "打开作品 →" || !reflect.DeepEqual(artifact.ArtifactRefs, []string{"artifact-office-1", "artifact-office-2"}) {
		t.Fatalf("learn-artifact = %+v", artifact)
	}
	if !reflect.DeepEqual(roundTrip(t, artifact), artifact) {
		t.Fatalf("learn-artifact round-trip mismatch")
	}
}
