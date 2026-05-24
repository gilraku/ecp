package inspection

import (
	"context"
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

func (s *Service) Create(ctx context.Context, actor authz.Actor, req CreateRequest) (*Inspection, error) {
	if err := s.authz.CanCreateInspection(actor, req.DepartmentID); err != nil {
		return nil, err
	}
	exists, err := s.repo.HasActivePeriod(ctx, req.DepartmentID, req.InspectionType, req.Period)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, ErrDuplicatePeriod
	}
	now := time.Now().UTC()
	insp := &Inspection{
		ID:              uuid.New(),
		DepartmentID:    req.DepartmentID,
		SamplingPointID: req.SamplingPointID,
		Period:          req.Period,
		InspectionType:  req.InspectionType,
		InspectionDate:  req.InspectionDate,
		Status:          StatusDraft,
		Notes:           req.Notes,
		Payload:         []byte("{}"),
		CreatedAt:       now,
		UpdatedAt:       now,
		CreatedBy:       actor.ID,
		UpdatedBy:       actor.ID,
	}
	if err := s.repo.Create(ctx, insp); err != nil {
		return nil, err
	}
	s.audit.Log(ctx, &actor.ID, "inspection.created", "inspection", &insp.ID, nil, insp, "", "")
	return insp, nil
}

func (s *Service) GetByID(ctx context.Context, actor authz.Actor, id uuid.UUID) (*Inspection, error) {
	insp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.authz.CanViewSubmission(actor, insp.DepartmentID); err != nil {
		return nil, err
	}
	return insp, nil
}

func (s *Service) List(ctx context.Context, actor authz.Actor, f ListFilter) ([]Inspection, int64, error) {
	if !actor.HasAnyRole(authz.RoleSuperAdmin, authz.RoleAdmin, authz.RoleAuditor) {
		if len(actor.DepartmentIDs) == 0 {
			return nil, 0, authz.ErrForbidden
		}
		deptID := actor.DepartmentIDs[0]
		f.DepartmentID = &deptID
	}
	return s.repo.List(ctx, f)
}

func (s *Service) Update(ctx context.Context, actor authz.Actor, id uuid.UUID, req UpdateRequest) error {
	insp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.authz.CanCreateInspection(actor, insp.DepartmentID); err != nil {
		return err
	}
	if !IsEditable(insp.Status) {
		return ErrNotEditable
	}
	fields := map[string]any{"updated_by": actor.ID}
	if req.SamplingPointID != nil {
		fields["sampling_point_id"] = req.SamplingPointID
	}
	if req.InspectionDate != nil {
		fields["inspection_date"] = *req.InspectionDate
	}
	if req.Notes != nil {
		fields["notes"] = *req.Notes
	}
	if err := s.repo.Update(ctx, id, fields); err != nil {
		return err
	}
	s.audit.Log(ctx, &actor.ID, "inspection.updated", "inspection", &id, insp, fields, "", "")
	return nil
}

func (s *Service) Delete(ctx context.Context, actor authz.Actor, id uuid.UUID) error {
	insp, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.authz.CanCreateInspection(actor, insp.DepartmentID); err != nil {
		return err
	}
	if insp.Status == StatusApproved {
		return ErrApprovedImmutable
	}
	if err := s.repo.SoftDelete(ctx, id, actor.ID); err != nil {
		return err
	}
	s.audit.Log(ctx, &actor.ID, "inspection.deleted", "inspection", &id, insp, nil, "", "")
	return nil
}

func (s *Service) AddSamplingResult(ctx context.Context, actor authz.Actor, inspID uuid.UUID, req AddSamplingResultRequest) (*SamplingResult, error) {
	insp, err := s.repo.GetByID(ctx, inspID)
	if err != nil {
		return nil, err
	}
	if err := s.authz.CanCreateInspection(actor, insp.DepartmentID); err != nil {
		return nil, err
	}
	if !IsEditable(insp.Status) {
		return nil, ErrNotEditable
	}
	now := time.Now().UTC()
	sr := &SamplingResult{
		ID:           uuid.New(),
		InspectionID: inspID,
		ParameterID:  req.ParameterID,
		Value:        req.Value,
		UnitID:       req.UnitID,
		Method:       req.Method,
		LabID:        req.LabID,
		SampledAt:    req.SampledAt,
		CreatedAt:    now,
		UpdatedAt:    now,
		CreatedBy:    actor.ID,
		UpdatedBy:    actor.ID,
	}
	if err := s.repo.CreateSamplingResult(ctx, sr); err != nil {
		return nil, err
	}
	s.audit.Log(ctx, &actor.ID, "inspection.sampling_result.added", "sampling_result", &sr.ID, nil, sr, "", "")
	return sr, nil
}

func (s *Service) ListSamplingResults(ctx context.Context, actor authz.Actor, inspID uuid.UUID) ([]SamplingResult, error) {
	insp, err := s.repo.GetByID(ctx, inspID)
	if err != nil {
		return nil, err
	}
	if err := s.authz.CanViewSubmission(actor, insp.DepartmentID); err != nil {
		return nil, err
	}
	return s.repo.ListSamplingResults(ctx, inspID)
}

func (s *Service) RemoveSamplingResult(ctx context.Context, actor authz.Actor, srID uuid.UUID) error {
	sr, err := s.repo.GetSamplingResult(ctx, srID)
	if err != nil {
		return err
	}
	insp, err := s.repo.GetByID(ctx, sr.InspectionID)
	if err != nil {
		return err
	}
	if err := s.authz.CanCreateInspection(actor, insp.DepartmentID); err != nil {
		return err
	}
	if !IsEditable(insp.Status) {
		return ErrNotEditable
	}
	if err := s.repo.SoftDeleteSamplingResult(ctx, srID, actor.ID); err != nil {
		return err
	}
	s.audit.Log(ctx, &actor.ID, "inspection.sampling_result.removed", "sampling_result", &srID, sr, nil, "", "")
	return nil
}
