package submission

import (
	"context"
	"fmt"
	"time"

	"github.com/gilraku/ecp/api/internal/audit"
	"github.com/gilraku/ecp/api/internal/authz"
	"github.com/google/uuid"
)

type Service struct {
	repo  Repository
	authz *authz.Service
	audit *audit.Logger
}

func NewService(repo Repository, az *authz.Service, auditLog *audit.Logger) *Service {
	return &Service{repo: repo, authz: az, audit: auditLog}
}

func (s *Service) Create(ctx context.Context, actor authz.Actor, req CreateRequest) (*Submission, error) {
	deptID, err := s.repo.InspectionDeptID(ctx, req.InspectionID)
	if err != nil {
		return nil, err
	}
	if err := s.authz.CanSubmitSubmission(actor, deptID); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	sub := &Submission{
		ID:           uuid.New(),
		InspectionID: req.InspectionID,
		Status:       StatusDraft,
		SupersedesID: req.SupersedesID,
		CreatedAt:    now,
		UpdatedAt:    now,
		CreatedBy:    actor.ID,
		UpdatedBy:    actor.ID,
	}
	if err := s.repo.Create(ctx, sub); err != nil {
		return nil, err
	}
	s.audit.Log(ctx, &actor.ID, "submission.created", "submission", &sub.ID, nil, sub, "", "")
	return sub, nil
}

func (s *Service) GetByID(ctx context.Context, actor authz.Actor, id uuid.UUID) (*Submission, error) {
	sub, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	deptID, err := s.repo.InspectionDeptID(ctx, sub.InspectionID)
	if err != nil {
		return nil, err
	}
	if err := s.authz.CanViewSubmission(actor, deptID); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *Service) List(ctx context.Context, actor authz.Actor, f ListFilter) ([]Submission, int64, error) {
	return s.repo.List(ctx, f)
}

func (s *Service) Submit(ctx context.Context, actor authz.Actor, submID uuid.UUID, idempKey string) (*Submission, error) {
	sub, err := s.repo.GetByID(ctx, submID)
	if err != nil {
		return nil, err
	}
	deptID, err := s.repo.InspectionDeptID(ctx, sub.InspectionID)
	if err != nil {
		return nil, err
	}
	if err := s.authz.CanSubmitSubmission(actor, deptID); err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("POST /submissions/%s/submit", submID)
	if cached, err := s.checkIdempotency(ctx, actor.ID, endpoint, idempKey); err != nil {
		return nil, err
	} else if cached != nil {
		return nil, ErrIdempotentReplay
	}
	if !IsValidTransition(sub.Status, StatusSubmitted) {
		return nil, ErrInvalidStateTransition
	}
	result, err := s.repo.Transition(ctx, TransitionParams{
		SubmissionID:   submID,
		ExpectedFrom:   sub.Status,
		To:             StatusSubmitted,
		ActorID:        actor.ID,
		UpdatedAt:      time.Now().UTC(),
		SetSubmittedAt: true,
	})
	if err != nil {
		return nil, err
	}
	s.storeIdempotency(ctx, actor.ID, endpoint, idempKey, result)
	s.audit.Log(ctx, &actor.ID, "submission.submitted", "submission", &submID, sub, result, "", "")
	return result, nil
}

func (s *Service) Approve(ctx context.Context, actor authz.Actor, submID uuid.UUID, req ReviewRequest, idempKey string) (*Submission, error) {
	sub, err := s.repo.GetByID(ctx, submID)
	if err != nil {
		return nil, err
	}
	deptID, err := s.repo.InspectionDeptID(ctx, sub.InspectionID)
	if err != nil {
		return nil, err
	}
	if err := s.authz.CanReviewSubmission(actor, deptID); err != nil {
		return nil, err
	}
	endpoint := fmt.Sprintf("POST /submissions/%s/approve", submID)
	if cached, err := s.checkIdempotency(ctx, actor.ID, endpoint, idempKey); err != nil {
		return nil, err
	} else if cached != nil {
		return nil, ErrIdempotentReplay
	}
	if !IsValidTransition(sub.Status, StatusApproved) {
		return nil, ErrInvalidStateTransition
	}
	count, err := s.repo.AttachmentCount(ctx, sub.InspectionID)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, ErrEvidenceRequired
	}
	result, err := s.repo.Transition(ctx, TransitionParams{
		SubmissionID:  submID,
		ExpectedFrom:  sub.Status,
		To:            StatusApproved,
		ActorID:       actor.ID,
		Notes:         req.Notes,
		UpdatedAt:     time.Now().UTC(),
		SetReviewedAt: true,
	})
	if err != nil {
		return nil, err
	}
	s.storeIdempotency(ctx, actor.ID, endpoint, idempKey, result)
	s.audit.Log(ctx, &actor.ID, "submission.approved", "submission", &submID, sub, result, "", "")
	return result, nil
}

func (s *Service) RequestRevision(ctx context.Context, actor authz.Actor, submID uuid.UUID, req ReviewRequest) (*Submission, error) {
	sub, err := s.repo.GetByID(ctx, submID)
	if err != nil {
		return nil, err
	}
	deptID, err := s.repo.InspectionDeptID(ctx, sub.InspectionID)
	if err != nil {
		return nil, err
	}
	if err := s.authz.CanReviewSubmission(actor, deptID); err != nil {
		return nil, err
	}
	if !IsValidTransition(sub.Status, StatusRevisionNeeded) {
		return nil, ErrInvalidStateTransition
	}
	result, err := s.repo.Transition(ctx, TransitionParams{
		SubmissionID:  submID,
		ExpectedFrom:  sub.Status,
		To:            StatusRevisionNeeded,
		ActorID:       actor.ID,
		Notes:         req.Notes,
		UpdatedAt:     time.Now().UTC(),
		SetReviewedAt: true,
	})
	if err != nil {
		return nil, err
	}
	s.audit.Log(ctx, &actor.ID, "submission.revision_requested", "submission", &submID, sub, result, "", "")
	return result, nil
}

func (s *Service) Reject(ctx context.Context, actor authz.Actor, submID uuid.UUID, req ReviewRequest) (*Submission, error) {
	sub, err := s.repo.GetByID(ctx, submID)
	if err != nil {
		return nil, err
	}
	deptID, err := s.repo.InspectionDeptID(ctx, sub.InspectionID)
	if err != nil {
		return nil, err
	}
	if err := s.authz.CanReviewSubmission(actor, deptID); err != nil {
		return nil, err
	}
	if !IsValidTransition(sub.Status, StatusRejected) {
		return nil, ErrInvalidStateTransition
	}
	result, err := s.repo.Transition(ctx, TransitionParams{
		SubmissionID:  submID,
		ExpectedFrom:  sub.Status,
		To:            StatusRejected,
		ActorID:       actor.ID,
		Notes:         req.Notes,
		UpdatedAt:     time.Now().UTC(),
		SetReviewedAt: true,
	})
	if err != nil {
		return nil, err
	}
	s.audit.Log(ctx, &actor.ID, "submission.rejected", "submission", &submID, sub, result, "", "")
	return result, nil
}

func (s *Service) checkIdempotency(ctx context.Context, actorID uuid.UUID, endpoint, key string) (*CachedResponse, error) {
	return s.repo.CheckIdempotencyKey(ctx, actorID, endpoint, key)
}

func (s *Service) storeIdempotency(ctx context.Context, actorID uuid.UUID, endpoint, key string, body any) {
	_ = s.repo.StoreIdempotencyKey(ctx, actorID, endpoint, key, 200, body)
}
