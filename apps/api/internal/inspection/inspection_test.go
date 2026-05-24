package inspection_test

import (
	"context"
	"testing"
	"time"

	"github.com/gilraku/ecp/api/internal/audit"
	"github.com/gilraku/ecp/api/internal/authz"
	"github.com/gilraku/ecp/api/internal/inspection"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockRepo struct{ mock.Mock }

func (m *mockRepo) GetByID(ctx context.Context, id uuid.UUID) (*inspection.Inspection, error) {
	args := m.Called(ctx, id)
	if v, ok := args.Get(0).(*inspection.Inspection); ok {
		return v, args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *mockRepo) List(ctx context.Context, f inspection.ListFilter) ([]inspection.Inspection, int64, error) {
	args := m.Called(ctx, f)
	return args.Get(0).([]inspection.Inspection), args.Get(1).(int64), args.Error(2)
}
func (m *mockRepo) Create(ctx context.Context, insp *inspection.Inspection) error {
	return m.Called(ctx, insp).Error(0)
}
func (m *mockRepo) Update(ctx context.Context, id uuid.UUID, fields map[string]any) error {
	return m.Called(ctx, id, fields).Error(0)
}
func (m *mockRepo) SoftDelete(ctx context.Context, id, by uuid.UUID) error {
	return m.Called(ctx, id, by).Error(0)
}
func (m *mockRepo) HasActivePeriod(ctx context.Context, deptID uuid.UUID, inspType, period string) (bool, error) {
	args := m.Called(ctx, deptID, inspType, period)
	return args.Bool(0), args.Error(1)
}
func (m *mockRepo) GetSamplingResult(ctx context.Context, id uuid.UUID) (*inspection.SamplingResult, error) {
	args := m.Called(ctx, id)
	if v, ok := args.Get(0).(*inspection.SamplingResult); ok {
		return v, args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *mockRepo) ListSamplingResults(ctx context.Context, inspID uuid.UUID) ([]inspection.SamplingResult, error) {
	args := m.Called(ctx, inspID)
	return args.Get(0).([]inspection.SamplingResult), args.Error(1)
}
func (m *mockRepo) CreateSamplingResult(ctx context.Context, sr *inspection.SamplingResult) error {
	return m.Called(ctx, sr).Error(0)
}
func (m *mockRepo) SoftDeleteSamplingResult(ctx context.Context, id, by uuid.UUID) error {
	return m.Called(ctx, id, by).Error(0)
}

func newSvc(repo inspection.Repository) *inspection.Service {
	return inspection.NewService(repo, authz.New(), audit.New(nil))
}

func picActor(deptID uuid.UUID) authz.Actor {
	return authz.Actor{ID: uuid.New(), Roles: []string{authz.RolePIC}, DepartmentIDs: []uuid.UUID{deptID}}
}

func adminActor() authz.Actor {
	return authz.Actor{ID: uuid.New(), Roles: []string{authz.RoleAdmin}}
}

func TestCreate_PIC_OwnDept(t *testing.T) {
	deptID := uuid.New()
	repo := &mockRepo{}
	repo.On("HasActivePeriod", mock.Anything, deptID, "water", "2026-05").Return(false, nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*inspection.Inspection")).Return(nil)
	svc := newSvc(repo)
	insp, err := svc.Create(context.Background(), picActor(deptID), inspection.CreateRequest{
		DepartmentID:   deptID,
		Period:         "2026-05",
		InspectionType: "water",
		InspectionDate: time.Now(),
	})
	assert.NoError(t, err)
	assert.NotNil(t, insp)
	assert.Equal(t, inspection.StatusDraft, insp.Status)
	repo.AssertExpectations(t)
}

func TestCreate_PIC_OtherDept_Forbidden(t *testing.T) {
	myDept := uuid.New()
	otherDept := uuid.New()
	repo := &mockRepo{}
	svc := newSvc(repo)
	_, err := svc.Create(context.Background(), picActor(myDept), inspection.CreateRequest{
		DepartmentID:   otherDept,
		Period:         "2026-05",
		InspectionType: "water",
		InspectionDate: time.Now(),
	})
	assert.ErrorIs(t, err, authz.ErrForbidden)
	repo.AssertNotCalled(t, "Create")
}

func TestCreate_DuplicatePeriod(t *testing.T) {
	deptID := uuid.New()
	repo := &mockRepo{}
	repo.On("HasActivePeriod", mock.Anything, deptID, "water", "2026-05").Return(true, nil)
	svc := newSvc(repo)
	_, err := svc.Create(context.Background(), adminActor(), inspection.CreateRequest{
		DepartmentID:   deptID,
		Period:         "2026-05",
		InspectionType: "water",
		InspectionDate: time.Now(),
	})
	assert.ErrorIs(t, err, inspection.ErrDuplicatePeriod)
	repo.AssertNotCalled(t, "Create")
}

func TestUpdate_OnlyEditableStatus(t *testing.T) {
	deptID := uuid.New()
	inspID := uuid.New()
	actor := picActor(deptID)
	for _, status := range []string{inspection.StatusSubmitted, inspection.StatusApproved, inspection.StatusRejected} {
		t.Run("cannot edit "+status, func(t *testing.T) {
			repo := &mockRepo{}
			repo.On("GetByID", mock.Anything, inspID).Return(&inspection.Inspection{
				ID:           inspID,
				DepartmentID: deptID,
				Status:       status,
				CreatedBy:    actor.ID,
			}, nil)
			svc := newSvc(repo)
			err := svc.Update(context.Background(), actor, inspID, inspection.UpdateRequest{})
			assert.ErrorIs(t, err, inspection.ErrNotEditable)
			repo.AssertNotCalled(t, "Update")
		})
	}
}

func TestUpdate_Draft_OK(t *testing.T) {
	deptID := uuid.New()
	inspID := uuid.New()
	actor := picActor(deptID)
	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, inspID).Return(&inspection.Inspection{
		ID:           inspID,
		DepartmentID: deptID,
		Status:       inspection.StatusDraft,
		CreatedBy:    actor.ID,
	}, nil)
	repo.On("Update", mock.Anything, inspID, mock.Anything).Return(nil)
	svc := newSvc(repo)
	err := svc.Update(context.Background(), actor, inspID, inspection.UpdateRequest{})
	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestUpdate_PIC_OtherDept_Forbidden(t *testing.T) {
	myDept := uuid.New()
	otherDept := uuid.New()
	inspID := uuid.New()
	actor := picActor(myDept)
	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, inspID).Return(&inspection.Inspection{
		ID:           inspID,
		DepartmentID: otherDept,
		Status:       inspection.StatusDraft,
	}, nil)
	svc := newSvc(repo)
	err := svc.Update(context.Background(), actor, inspID, inspection.UpdateRequest{})
	assert.ErrorIs(t, err, authz.ErrForbidden)
	repo.AssertNotCalled(t, "Update")
}

func TestAddSamplingResult_NotEditable(t *testing.T) {
	deptID := uuid.New()
	inspID := uuid.New()
	actor := picActor(deptID)
	repo := &mockRepo{}
	repo.On("GetByID", mock.Anything, inspID).Return(&inspection.Inspection{
		ID:           inspID,
		DepartmentID: deptID,
		Status:       inspection.StatusApproved,
		CreatedBy:    actor.ID,
	}, nil)
	svc := newSvc(repo)
	_, err := svc.AddSamplingResult(context.Background(), actor, inspID, inspection.AddSamplingResultRequest{
		ParameterID: uuid.New(),
		Value:       1.5,
		UnitID:      uuid.New(),
		SampledAt:   time.Now(),
	})
	assert.ErrorIs(t, err, inspection.ErrNotEditable)
	repo.AssertNotCalled(t, "CreateSamplingResult")
}

func TestList_PICScoped(t *testing.T) {
	deptID := uuid.New()
	actor := picActor(deptID)
	repo := &mockRepo{}
	repo.On("List", mock.Anything, mock.MatchedBy(func(f inspection.ListFilter) bool {
		return f.DepartmentID != nil && *f.DepartmentID == deptID
	})).Return([]inspection.Inspection{}, int64(0), nil)
	svc := newSvc(repo)
	_, _, err := svc.List(context.Background(), actor, inspection.ListFilter{})
	assert.NoError(t, err)
	repo.AssertExpectations(t)
}
