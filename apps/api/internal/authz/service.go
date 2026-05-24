package authz

import "github.com/google/uuid"

// Service enforces RBAC for the compliance domain.
// All methods return nil (allowed) or ErrForbidden (denied).
type Service struct{}

func New() *Service { return &Service{} }

// CanCreateInspection: PIC for own dept, or any admin.
func (s *Service) CanCreateInspection(actor Actor, deptID uuid.UUID) error {
	if actor.HasAnyRole(RoleSuperAdmin, RoleAdmin) {
		return nil
	}
	if actor.HasRole(RolePIC) && actor.BelongsToDept(deptID) {
		return nil
	}
	return ErrForbidden
}

// CanSubmitSubmission: same as CanCreateInspection.
func (s *Service) CanSubmitSubmission(actor Actor, deptID uuid.UUID) error {
	if actor.HasAnyRole(RoleSuperAdmin, RoleAdmin) {
		return nil
	}
	if actor.HasRole(RolePIC) && actor.BelongsToDept(deptID) {
		return nil
	}
	return ErrForbidden
}

// CanApproveSubmission: reviewer, admin, or super admin.
func (s *Service) CanApproveSubmission(actor Actor) error {
	if actor.HasAnyRole(RoleSuperAdmin, RoleAdmin, RoleReviewer) {
		return nil
	}
	return ErrForbidden
}

// CanReviewSubmission: reviewer must belong to the submission's department.
// SUPER_ADMIN can review across all departments (SECURITY.md §3.1).
func (s *Service) CanReviewSubmission(actor Actor, inspDeptID uuid.UUID) error {
	if actor.HasRole(RoleSuperAdmin) {
		return nil
	}
	if actor.HasAnyRole(RoleAdmin, RoleReviewer) && actor.BelongsToDept(inspDeptID) {
		return nil
	}
	return ErrForbidden
}

// CanViewSubmission: actor's dept matches, or elevated read access.
func (s *Service) CanViewSubmission(actor Actor, deptID uuid.UUID) error {
	if actor.HasAnyRole(RoleSuperAdmin, RoleAdmin, RoleReviewer, RoleAuditor) {
		return nil
	}
	if actor.BelongsToDept(deptID) {
		return nil
	}
	return ErrForbidden
}

// CanManageMasterData: admin-tier only.
func (s *Service) CanManageMasterData(actor Actor) error {
	if actor.HasAnyRole(RoleSuperAdmin, RoleAdmin) {
		return nil
	}
	return ErrForbidden
}

// CanViewAuditLog: auditor, admin, or super admin.
func (s *Service) CanViewAuditLog(actor Actor) error {
	if actor.HasAnyRole(RoleSuperAdmin, RoleAdmin, RoleAuditor) {
		return nil
	}
	return ErrForbidden
}
