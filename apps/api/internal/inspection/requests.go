package inspection

import (
	"time"

	"github.com/google/uuid"
)

type ListFilter struct {
	Limit          int        `form:"limit,default=50"`
	Offset         int        `form:"offset,default=0"`
	DepartmentID   *uuid.UUID `form:"department_id"`
	Period         string     `form:"period"`
	Status         string     `form:"status"`
	InspectionType string     `form:"inspection_type"`
}

type Page[T any] struct {
	Data  []T   `json:"data"`
	Total int64 `json:"total"`
}

type CreateRequest struct {
	DepartmentID    uuid.UUID  `json:"department_id"    binding:"required"`
	SamplingPointID *uuid.UUID `json:"sampling_point_id"`
	Period          string     `json:"period"           binding:"required"`
	InspectionType  string     `json:"inspection_type"  binding:"required,oneof=water air b3 noise soil"`
	InspectionDate  time.Time  `json:"inspection_date"  binding:"required"`
	Notes           *string    `json:"notes"`
}

type UpdateRequest struct {
	SamplingPointID *uuid.UUID `json:"sampling_point_id"`
	InspectionDate  *time.Time `json:"inspection_date"`
	Notes           *string    `json:"notes"`
}

type AddSamplingResultRequest struct {
	ParameterID uuid.UUID  `json:"parameter_id" binding:"required"`
	Value       float64    `json:"value"        binding:"required"`
	UnitID      uuid.UUID  `json:"unit_id"      binding:"required"`
	Method      *string    `json:"method"`
	LabID       *uuid.UUID `json:"lab_id"`
	SampledAt   time.Time  `json:"sampled_at"   binding:"required"`
}
