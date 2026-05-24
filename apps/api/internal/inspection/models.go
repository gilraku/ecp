package inspection

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	StatusDraft          = "draft"
	StatusSubmitted      = "submitted"
	StatusRevisionNeeded = "revision_needed"
	StatusApproved       = "approved"
	StatusRejected       = "rejected"
)

func IsEditable(status string) bool {
	return status == StatusDraft || status == StatusRevisionNeeded
}

type Inspection struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey"             json:"id"`
	DepartmentID    uuid.UUID      `gorm:"type:uuid;not null"               json:"department_id"`
	SamplingPointID *uuid.UUID     `gorm:"type:uuid"                        json:"sampling_point_id"`
	Period          string         `gorm:"not null"                         json:"period"`
	InspectionType  string         `gorm:"not null"                         json:"inspection_type"`
	InspectionDate  time.Time      `gorm:"type:date;not null"               json:"inspection_date"`
	Status          string         `gorm:"not null;default:'draft'"         json:"status"`
	Notes           *string        `                                         json:"notes"`
	Payload         []byte         `gorm:"type:jsonb"                       json:"-"`
	CreatedAt       time.Time      `                                         json:"created_at"`
	UpdatedAt       time.Time      `                                         json:"updated_at"`
	CreatedBy       uuid.UUID      `gorm:"type:uuid;not null"               json:"created_by"`
	UpdatedBy       uuid.UUID      `gorm:"type:uuid;not null"               json:"updated_by"`
	DeletedAt       gorm.DeletedAt `gorm:"index"                            json:"-"`
}

func (Inspection) TableName() string { return "inspections" }

type SamplingResult struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	InspectionID uuid.UUID      `gorm:"type:uuid;not null"   json:"inspection_id"`
	ParameterID  uuid.UUID      `gorm:"type:uuid;not null"   json:"parameter_id"`
	Value        float64        `gorm:"type:numeric;not null" json:"value"`
	UnitID       uuid.UUID      `gorm:"type:uuid;not null"   json:"unit_id"`
	Method       *string        `                             json:"method"`
	LabID        *uuid.UUID     `gorm:"type:uuid"            json:"lab_id"`
	SampledAt    time.Time      `gorm:"not null"             json:"sampled_at"`
	CreatedAt    time.Time      `                             json:"created_at"`
	UpdatedAt    time.Time      `                             json:"updated_at"`
	CreatedBy    uuid.UUID      `gorm:"type:uuid;not null"   json:"created_by"`
	UpdatedBy    uuid.UUID      `gorm:"type:uuid;not null"   json:"updated_by"`
	DeletedAt    gorm.DeletedAt `gorm:"index"                json:"-"`
}

func (SamplingResult) TableName() string { return "sampling_results" }
