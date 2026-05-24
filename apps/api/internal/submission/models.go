package submission

import (
	"time"

	"github.com/google/uuid"
)

const (
	StatusDraft          = "draft"
	StatusSubmitted      = "submitted"
	StatusRevisionNeeded = "revision_needed"
	StatusApproved       = "approved"
	StatusRejected       = "rejected"
)

var AllowedTransitions = map[string]map[string]bool{
	StatusDraft:          {StatusSubmitted: true},
	StatusSubmitted:      {StatusApproved: true, StatusRevisionNeeded: true, StatusRejected: true},
	StatusRevisionNeeded: {StatusSubmitted: true},
}

func IsValidTransition(from, to string) bool {
	targets, ok := AllowedTransitions[from]
	if !ok {
		return false
	}
	return targets[to]
}

func ActionForTransition(from, to string) string {
	switch {
	case to == StatusSubmitted:
		return "submit"
	case to == StatusApproved:
		return "approve"
	case to == StatusRevisionNeeded:
		return "request_revision"
	case to == StatusRejected:
		return "reject"
	default:
		return "unknown"
	}
}

type Submission struct {
	ID           uuid.UUID  `gorm:"type:uuid;primaryKey"     json:"id"`
	InspectionID uuid.UUID  `gorm:"type:uuid;not null"       json:"inspection_id"`
	Status       string     `gorm:"not null;default:'draft'" json:"status"`
	SubmittedAt  *time.Time `                                 json:"submitted_at"`
	SubmittedBy  *uuid.UUID `gorm:"type:uuid"                json:"submitted_by"`
	ReviewedAt   *time.Time `                                 json:"reviewed_at"`
	ReviewedBy   *uuid.UUID `gorm:"type:uuid"                json:"reviewed_by"`
	ReviewNotes  *string    `                                 json:"review_notes"`
	SupersedesID *uuid.UUID `gorm:"type:uuid"                json:"supersedes_id"`
	CreatedAt    time.Time  `                                 json:"created_at"`
	UpdatedAt    time.Time  `                                 json:"updated_at"`
	CreatedBy    uuid.UUID  `gorm:"type:uuid;not null"       json:"created_by"`
	UpdatedBy    uuid.UUID  `gorm:"type:uuid;not null"       json:"updated_by"`
	DeletedAt    *time.Time `gorm:"index"                    json:"-"`
}

func (Submission) TableName() string { return "submissions" }

type ApprovalHistory struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	SubmissionID uuid.UUID `gorm:"type:uuid;not null"   json:"submission_id"`
	ActorID      uuid.UUID `gorm:"type:uuid;not null"   json:"actor_id"`
	Action       string    `gorm:"not null"             json:"action"`
	FromStatus   string    `gorm:"not null"             json:"from_status"`
	ToStatus     string    `gorm:"not null"             json:"to_status"`
	Notes        *string   `                             json:"notes"`
	CreatedAt    time.Time `gorm:"not null"             json:"created_at"`
}

func (ApprovalHistory) TableName() string { return "approval_history" }

type inspectionRef struct{}

func (inspectionRef) TableName() string { return "inspections" }

type idempotencyKey struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	ActorID      uuid.UUID `gorm:"type:uuid;not null"`
	Endpoint     string    `gorm:"not null"`
	IdemKey      string    `gorm:"column:idem_key;not null"`
	StatusCode   int       `gorm:"not null"`
	ResponseBody []byte    `gorm:"type:jsonb"`
	CreatedAt    time.Time
	ExpiresAt    time.Time
}

func (idempotencyKey) TableName() string { return "idempotency_keys" }
