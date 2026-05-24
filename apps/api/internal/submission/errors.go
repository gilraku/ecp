package submission

import "errors"

var (
	ErrNotFound               = errors.New("submission not found")
	ErrInvalidStateTransition = errors.New("state transition not allowed")
	ErrEvidenceRequired       = errors.New("cannot approve without at least one evidence attachment")
	ErrNotReviewable          = errors.New("reviewer does not have permission to review this submission")
	ErrApprovedImmutable      = errors.New("approved submissions are immutable — use the amendment workflow")
	ErrRejectedTerminal       = errors.New("rejected submissions cannot be transitioned further")
	ErrIdempotentReplay       = errors.New("idempotent replay — use cached response")
)
