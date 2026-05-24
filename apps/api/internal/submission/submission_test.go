package submission_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/gilraku/ecp/api/internal/audit"
	"github.com/gilraku/ecp/api/internal/authz"
	"github.com/gilraku/ecp/api/internal/submission"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockRepo struct{ mock.Mock }

func (m *mockRepo) GetByID(ctx context.Context, id uuid.UUID) (*submission.Submission, error) {
	args := m.Called(ctx, id)
	if v, ok := args.Get(0).(*submission.Submission); ok {
		return v, args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *mockRepo) List(ctx context.Context, f submission.ListFilter) ([]submission.Submission, int64, error) {
	args := m.Called(ctx, f)
	return args.Get(0).([]submission.Submission), args.Get(1).(int64), args.Error(2)
}
func (m *mockRepo) Create(ctx context.Context, s *submission.Submission) error {
	return m.Called(ctx, s).Error(0)
}
func (m *mockRepo) Transition(ctx context.Context, p submission.TransitionParams) (*submission.Submission, error) {
	args := m.Called(ctx, p)
	if v, ok := args.Get(0).(*submission.Submission); ok {
		return v, args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *mockRepo) CheckIdempotencyKey(ctx context.Context, actorID uuid.UUID, endpoint, key string) (*submission.CachedResponse, error) {
	args := m.Called(ctx, actorID, endpoint, key)
	if v, ok := args.Get(0).(*submission.CachedResponse); ok {
		return v, args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *mockRepo) StoreIdempotencyKey(ctx context.Context, actorID uuid.UUID, endpoint, key string, statusCode int, body any) error {
	return m.Called(ctx, actorID, endpoint, key, statusCode, body).Error(0)
}
func (m *mockRepo) AttachmentCount(ctx context.Context, inspID uuid.UUID) (int64, error) {
	args := m.Called(ctx, inspID)
	return args.Get(0).(int64), args.Error(1)
}
func (m *mockRepo) InspectionDeptID(ctx context.Context, inspID uuid.UUID) (uuid.UUID, error) {
	args := m.Called(ctx, inspID)
	return args.Get(0).(uuid.UUID), args.Error(1)
}

func newSvc(repo submission.Repository) *submission.Service {
	return submission.NewService(repo, authz.New(), audit.New(nil))
}

func picActor(deptID uuid.UUID) authz.Actor {
	return authz.Actor{ID: uuid.New(), Roles: []string{authz.RolePIC}, DepartmentIDs: []uuid.UUID{deptID}}
}

func reviewerActor(deptID uuid.UUID) authz.Actor {
	return authz.Actor{ID: uuid.New(), Roles: []string{authz.RoleReviewer}, DepartmentIDs: []uuid.UUID{deptID}}
}

func superAdmin() authz.Actor {
	return authz.Actor{ID: uuid.New(), Roles: []string{authz.RoleSuperAdmin}}
}

func sub(status string, inspID, deptID uuid.UUID) *submission.Submission {
	return &submission.Submission{
		ID:           uuid.New(),
		InspectionID: inspID,
		Status:       status,
		CreatedBy:    uuid.New(),
		UpdatedBy:    uuid.New(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

func TestStateTransitionMatrix_Valid(t *testing.T) {
	valid := []struct {
		name string
		from string
		to   string
	}{
		{"draft → submitted", submission.StatusDraft, submission.StatusSubmitted},
		{"submitted → approved", submission.StatusSubmitted, submission.StatusApproved},
		{"submitted → revision_needed", submission.StatusSubmitted, submission.StatusRevisionNeeded},
		{"submitted → rejected", submission.StatusSubmitted, submission.StatusRejected},
		{"revision_needed → submitted", submission.StatusRevisionNeeded, submission.StatusSubmitted},
	}
	for _, tc := range valid {
		t.Run(tc.name, func(t *testing.T) {
			assert.True(t, submission.IsValidTransition(tc.from, tc.to))
		})
	}
}

func TestStateTransitionMatrix_Invalid(t *testing.T) {
	invalid := []struct {
		from string
		to   string
	}{
		{submission.StatusApproved, submission.StatusSubmitted},
		{submission.StatusApproved, submission.StatusRevisionNeeded},
		{submission.StatusApproved, submission.StatusRejected},
		{submission.StatusRejected, submission.StatusSubmitted},
		{submission.StatusRejected, submission.StatusApproved},
		{submission.StatusDraft, submission.StatusApproved},
		{submission.StatusRevisionNeeded, submission.StatusApproved},
	}
	for _, tc := range invalid {
		t.Run(tc.from+"→"+tc.to, func(t *testing.T) {
			assert.False(t, submission.IsValidTransition(tc.from, tc.to))
		})
	}
}

func TestSubmit_HappyPath(t *testing.T) {
	deptID := uuid.New()
	inspID := uuid.New()
	actor := picActor(deptID)
	s := sub(submission.StatusDraft, inspID, deptID)

	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, s.ID).Return(s, nil)
	repo.On("InspectionDeptID", mock.Anything, inspID).Return(deptID, nil)
	repo.On("CheckIdempotencyKey", mock.Anything, actor.ID, mock.Anything, "").Return(nil, nil)
	repo.On("Transition", mock.Anything, mock.MatchedBy(func(p submission.TransitionParams) bool {
		return p.ExpectedFrom == submission.StatusDraft && p.To == submission.StatusSubmitted
	})).Return(&submission.Submission{Status: submission.StatusSubmitted}, nil)
	repo.On("StoreIdempotencyKey", mock.Anything, actor.ID, mock.Anything, "", mock.Anything, mock.Anything).Return(nil)

	svc := newSvc(repo)
	result, err := svc.Submit(context.Background(), actor, s.ID, "")

	assert.NoError(t, err)
	assert.Equal(t, submission.StatusSubmitted, result.Status)
	repo.AssertExpectations(t)
}

func TestSubmit_PIC_OtherDept_Forbidden(t *testing.T) {
	myDept := uuid.New()
	otherDept := uuid.New()
	inspID := uuid.New()
	actor := picActor(myDept)
	s := sub(submission.StatusDraft, inspID, otherDept)

	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, s.ID).Return(s, nil)
	repo.On("InspectionDeptID", mock.Anything, inspID).Return(otherDept, nil)

	svc := newSvc(repo)
	_, err := svc.Submit(context.Background(), actor, s.ID, "")

	assert.ErrorIs(t, err, authz.ErrForbidden)
	repo.AssertNotCalled(t, "Transition")
}

func TestSubmit_AlreadySubmitted_InvalidTransition(t *testing.T) {
	deptID := uuid.New()
	inspID := uuid.New()
	actor := picActor(deptID)
	s := sub(submission.StatusSubmitted, inspID, deptID)

	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, s.ID).Return(s, nil)
	repo.On("InspectionDeptID", mock.Anything, inspID).Return(deptID, nil)
	repo.On("CheckIdempotencyKey", mock.Anything, mock.Anything, mock.Anything, "").Return(nil, nil)

	svc := newSvc(repo)
	_, err := svc.Submit(context.Background(), actor, s.ID, "")

	assert.ErrorIs(t, err, submission.ErrInvalidStateTransition)
	repo.AssertNotCalled(t, "Transition")
}

func TestApprove_RequiresAttachment(t *testing.T) {
	deptID := uuid.New()
	inspID := uuid.New()
	actor := reviewerActor(deptID)
	s := sub(submission.StatusSubmitted, inspID, deptID)

	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, s.ID).Return(s, nil)
	repo.On("InspectionDeptID", mock.Anything, inspID).Return(deptID, nil)
	repo.On("CheckIdempotencyKey", mock.Anything, mock.Anything, mock.Anything, "").Return(nil, nil)
	repo.On("AttachmentCount", mock.Anything, inspID).Return(int64(0), nil)

	svc := newSvc(repo)
	_, err := svc.Approve(context.Background(), actor, s.ID, submission.ReviewRequest{}, "")

	assert.ErrorIs(t, err, submission.ErrEvidenceRequired)
	repo.AssertNotCalled(t, "Transition")
}

func TestApprove_HappyPath(t *testing.T) {
	deptID := uuid.New()
	inspID := uuid.New()
	actor := reviewerActor(deptID)
	s := sub(submission.StatusSubmitted, inspID, deptID)

	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, s.ID).Return(s, nil)
	repo.On("InspectionDeptID", mock.Anything, inspID).Return(deptID, nil)
	repo.On("CheckIdempotencyKey", mock.Anything, mock.Anything, mock.Anything, "").Return(nil, nil)
	repo.On("AttachmentCount", mock.Anything, inspID).Return(int64(1), nil)
	repo.On("Transition", mock.Anything, mock.MatchedBy(func(p submission.TransitionParams) bool {
		return p.To == submission.StatusApproved
	})).Return(&submission.Submission{Status: submission.StatusApproved}, nil)
	repo.On("StoreIdempotencyKey", mock.Anything, mock.Anything, mock.Anything, "", mock.Anything, mock.Anything).Return(nil)

	svc := newSvc(repo)
	result, err := svc.Approve(context.Background(), actor, s.ID, submission.ReviewRequest{}, "")

	assert.NoError(t, err)
	assert.Equal(t, submission.StatusApproved, result.Status)
	repo.AssertExpectations(t)
}

func TestApprove_ReviewerOtherDept_Forbidden(t *testing.T) {
	myDept := uuid.New()
	otherDept := uuid.New()
	inspID := uuid.New()
	actor := reviewerActor(myDept)
	s := sub(submission.StatusSubmitted, inspID, otherDept)

	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, s.ID).Return(s, nil)
	repo.On("InspectionDeptID", mock.Anything, inspID).Return(otherDept, nil)

	svc := newSvc(repo)
	_, err := svc.Approve(context.Background(), actor, s.ID, submission.ReviewRequest{}, "")

	assert.ErrorIs(t, err, authz.ErrForbidden)
	repo.AssertNotCalled(t, "Transition")
}

func TestApprove_SuperAdmin_AnyDept(t *testing.T) {
	otherDept := uuid.New()
	inspID := uuid.New()
	actor := superAdmin()
	s := sub(submission.StatusSubmitted, inspID, otherDept)

	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, s.ID).Return(s, nil)
	repo.On("InspectionDeptID", mock.Anything, inspID).Return(otherDept, nil)
	repo.On("CheckIdempotencyKey", mock.Anything, mock.Anything, mock.Anything, "").Return(nil, nil)
	repo.On("AttachmentCount", mock.Anything, inspID).Return(int64(2), nil)
	repo.On("Transition", mock.Anything, mock.Anything).Return(&submission.Submission{Status: submission.StatusApproved}, nil)
	repo.On("StoreIdempotencyKey", mock.Anything, mock.Anything, mock.Anything, "", mock.Anything, mock.Anything).Return(nil)

	svc := newSvc(repo)
	result, err := svc.Approve(context.Background(), actor, s.ID, submission.ReviewRequest{}, "")

	assert.NoError(t, err)
	assert.Equal(t, submission.StatusApproved, result.Status)
}

func TestRequestRevision_HappyPath(t *testing.T) {
	deptID := uuid.New()
	inspID := uuid.New()
	actor := reviewerActor(deptID)
	s := sub(submission.StatusSubmitted, inspID, deptID)

	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, s.ID).Return(s, nil)
	repo.On("InspectionDeptID", mock.Anything, inspID).Return(deptID, nil)
	repo.On("Transition", mock.Anything, mock.MatchedBy(func(p submission.TransitionParams) bool {
		return p.To == submission.StatusRevisionNeeded
	})).Return(&submission.Submission{Status: submission.StatusRevisionNeeded}, nil)

	svc := newSvc(repo)
	result, err := svc.RequestRevision(context.Background(), actor, s.ID, submission.ReviewRequest{Notes: "please fix X"})

	assert.NoError(t, err)
	assert.Equal(t, submission.StatusRevisionNeeded, result.Status)
}

func TestReject_HappyPath(t *testing.T) {
	deptID := uuid.New()
	inspID := uuid.New()
	actor := reviewerActor(deptID)
	s := sub(submission.StatusSubmitted, inspID, deptID)

	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, s.ID).Return(s, nil)
	repo.On("InspectionDeptID", mock.Anything, inspID).Return(deptID, nil)
	repo.On("Transition", mock.Anything, mock.MatchedBy(func(p submission.TransitionParams) bool {
		return p.To == submission.StatusRejected
	})).Return(&submission.Submission{Status: submission.StatusRejected}, nil)

	svc := newSvc(repo)
	result, err := svc.Reject(context.Background(), actor, s.ID, submission.ReviewRequest{})

	assert.NoError(t, err)
	assert.Equal(t, submission.StatusRejected, result.Status)
}

func TestIdempotency_CachedResponse(t *testing.T) {
	deptID := uuid.New()
	inspID := uuid.New()
	actor := picActor(deptID)
	s := sub(submission.StatusDraft, inspID, deptID)
	cachedBody, _ := json.Marshal(map[string]string{"status": "submitted"})

	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, s.ID).Return(s, nil)
	repo.On("InspectionDeptID", mock.Anything, inspID).Return(deptID, nil)
	repo.On("CheckIdempotencyKey", mock.Anything, actor.ID, mock.Anything, "my-key-123").
		Return(&submission.CachedResponse{StatusCode: 200, Body: cachedBody}, nil)

	svc := newSvc(repo)
	result, err := svc.Submit(context.Background(), actor, s.ID, "my-key-123")

	assert.ErrorIs(t, err, submission.ErrIdempotentReplay)
	_ = result
	repo.AssertNotCalled(t, "Transition")
}
