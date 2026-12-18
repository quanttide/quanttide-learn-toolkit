// Package learn provides QuantTide learning management domain models.
//
// The JSON field names are the contract field names from the repository-level
// tests/schemas and tests/fixtures directories. Keep this package model-only:
// application behavior belongs in providers, CLIs, and frontends.
package learn

// ClassStatus is the three-state lifecycle enum for a learning class.
type ClassStatus string

const (
	ClassStatusRecruiting ClassStatus = "recruiting"
	ClassStatusRunning    ClassStatus = "running"
	ClassStatusClosed     ClassStatus = "closed"
)

// Learner is the learning-domain learner entity.
type Learner struct {
	ID     string `json:"id"`
	UserID string `json:"user_id,omitempty"`
	// Deprecated: legacy Schedule reference, frozen until the old interfaces are retired.
	ScheduleID string `json:"schedule_id,omitempty"`
}

// Class is a learning class: the organizing object for teaching and enrollment.
// Course content stays in the course cloud; display projections stay in qtclass.
type Class struct {
	ID        string      `json:"id"`
	Course    string      `json:"course"`
	Name      string      `json:"name"`
	Status    ClassStatus `json:"status"`
	Start     string      `json:"start,omitempty"`
	Quota     string      `json:"quota,omitempty"`
	Window    string      `json:"window,omitempty"`
	Apply     string      `json:"apply,omitempty"`
	CreatedAt string      `json:"created_at,omitempty"`
	UpdatedAt string      `json:"updated_at,omitempty"`
}

// Enrollment records that a learner belongs to a class.
// The same learner and class pair is idempotent; only recruiting classes accept new enrollments.
type Enrollment struct {
	ClassID   string `json:"class_id"`
	LearnerID string `json:"learner_id"`
	Username  string `json:"username"`
	CreatedAt string `json:"created_at,omitempty"`
}

// LearnArtifact is a learner work produced in a class. It references the office
// cloud Artifact by artifact_ref without copying that entity.
type LearnArtifact struct {
	ID          string `json:"id"`
	LearnerID   string `json:"learner_id"`
	ClassID     string `json:"class_id"`
	Title       string `json:"title"`
	Note        string `json:"note"`
	State       string `json:"state"`
	URL         string `json:"url"`
	Action      string `json:"action,omitempty"`
	ArtifactRef string `json:"artifact_ref,omitempty"`
}

// CompletionStatus is the binary completion status enum.
//
// Deprecated: frozen legacy model; remove when the old interfaces are retired.
type CompletionStatus string

const (
	CompletionStatusCompleted    CompletionStatus = "completed"
	CompletionStatusNotCompleted CompletionStatus = "not_completed"
)

// Completion records whether a learner has completed a task.
//
// Deprecated: frozen legacy model; remove when the old interfaces are retired.
type Completion struct {
	ID        string           `json:"id"`
	LearnerID string           `json:"learner_id"`
	TaskID    string           `json:"task_id"`
	Status    CompletionStatus `json:"status"`
	CreatedAt string           `json:"created_at,omitempty"`
	UpdatedAt string           `json:"updated_at,omitempty"`
}

// Task is the smallest self-contained learning-by-doing unit.
//
// Deprecated: frozen legacy model; remove when the old interfaces are retired.
type Task struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Schedule is an ordered collection of tasks.
//
// Deprecated: frozen legacy model; remove when the old interfaces are retired.
type Schedule struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Tasks       []Task `json:"tasks"`
}
