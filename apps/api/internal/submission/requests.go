package submission

import "github.com/google/uuid"

type ListFilter struct {
	Limit        int        `form:"limit,default=50"`
	Offset       int        `form:"offset,default=0"`
	InspectionID *uuid.UUID `form:"inspection_id"`
	Status       string     `form:"status"`
}

type Page[T any] struct {
	Data  []T   `json:"data"`
	Total int64 `json:"total"`
}

type CreateRequest struct {
	InspectionID uuid.UUID  `json:"inspection_id" binding:"required"`
	SupersedesID *uuid.UUID `json:"supersedes_id"`
}

type ReviewRequest struct {
	Notes string `json:"notes"`
}
