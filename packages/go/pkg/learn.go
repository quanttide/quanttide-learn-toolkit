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
// Display fields (name / badge / bio) feed learner-facing projections such as
// the works showcase; note is an internal remark and is not publicly exposed.
// Account profile data still lives in the identity cloud.
type Learner struct {
	ID     string `json:"id"`
	UserID string `json:"user_id,omitempty"`
	Name   string `json:"name,omitempty"`
	Badge  string `json:"badge,omitempty"`
	Bio    string `json:"bio,omitempty"`
	Note   string `json:"note,omitempty"`
}

// ClassSignup is the enrollment entry display projection of a class.
type ClassSignup struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

// ClassSection is a display projection block of a class (schedule / organization / etc.).
type ClassSection struct {
	Label string   `json:"label"`
	Items []string `json:"items"`
}

// Class is a learning class: the organizing object for teaching and enrollment.
// Course content stays in the course cloud; display projections (signup / note / sections)
// belong to the class entity in the learning cloud.
type Class struct {
	ID        string         `json:"id"`
	Course    string         `json:"course"`
	Name      string         `json:"name"`
	Status    ClassStatus    `json:"status"`
	Start     string         `json:"start,omitempty"`
	Quota     string         `json:"quota,omitempty"`
	Window    string         `json:"window,omitempty"`
	Apply     string         `json:"apply,omitempty"`
	Signup    *ClassSignup   `json:"signup,omitempty"`
	Note      string         `json:"note,omitempty"`
	Sections  []ClassSection `json:"sections,omitempty"`
	CreatedAt string         `json:"created_at,omitempty"`
	UpdatedAt string         `json:"updated_at,omitempty"`
}

// Enrollment records that a learner belongs to a class.
// The same learner and class pair is idempotent; only recruiting classes accept new enrollments.
type Enrollment struct {
	ClassID   string `json:"class_id"`
	LearnerID string `json:"learner_id"`
	Username  string `json:"username"`
	CreatedAt string `json:"created_at,omitempty"`
}

// LearnArtifact is a learner work produced in a class. It references office cloud
// Artifacts by artifact_refs without copying those entities. ClassName is the
// display label used by showcase pages when the class id is not shown directly.
type LearnArtifact struct {
	ID           string   `json:"id"`
	LearnerID    string   `json:"learner_id"`
	ClassID      string   `json:"class_id"`
	ClassName    string   `json:"class_name,omitempty"`
	Title        string   `json:"title"`
	Note         string   `json:"note"`
	State        string   `json:"state"`
	URL          string   `json:"url"`
	Action       string   `json:"action,omitempty"`
	ArtifactRefs []string `json:"artifact_refs,omitempty"`
}
