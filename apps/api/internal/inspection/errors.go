package inspection

import "errors"

var (
	ErrNotFound          = errors.New("inspection not found")
	ErrSamplingNotFound  = errors.New("sampling result not found")
	ErrDuplicatePeriod   = errors.New("an active inspection already exists for this department, type, and period")
	ErrNotEditable       = errors.New("inspection can only be edited in draft or revision_needed status")
	ErrApprovedImmutable = errors.New("approved inspections are immutable — use the amendment workflow")
)
