package authz_test

import (
	"testing"

	"github.com/gilraku/ecp/api/internal/authz"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestPermissionMatrix(t *testing.T) {
	deptA := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	deptB := uuid.MustParse("00000000-0000-0000-0000-000000000002")
	svc := authz.New()

	tests := []struct {
		name    string
		fn      func() error
		wantErr bool
	}{
		{
			name:    "admin can create inspection for any dept",
			fn:      func() error { return svc.CanCreateInspection(actor(authz.RoleAdmin), deptB) },
			wantErr: false,
		},
		{
			name:    "PIC can create inspection for own dept",
			fn:      func() error { return svc.CanCreateInspection(actorWithDept(authz.RolePIC, deptA), deptA) },
			wantErr: false,
		},
		{
			name:    "PIC cannot create inspection for other dept",
			fn:      func() error { return svc.CanCreateInspection(actorWithDept(authz.RolePIC, deptA), deptB) },
			wantErr: true,
		},
		{
			name:    "reviewer can approve",
			fn:      func() error { return svc.CanApproveSubmission(actor(authz.RoleReviewer)) },
			wantErr: false,
		},
		{
			name:    "PIC cannot approve",
			fn:      func() error { return svc.CanApproveSubmission(actor(authz.RolePIC)) },
			wantErr: true,
		},
		{
			name:    "vendor cannot manage master data",
			fn:      func() error { return svc.CanManageMasterData(actor(authz.RoleVendor)) },
			wantErr: true,
		},
		{
			name:    "super_admin can manage master data",
			fn:      func() error { return svc.CanManageMasterData(actor(authz.RoleSuperAdmin)) },
			wantErr: false,
		},
		{
			name:    "auditor can view audit log",
			fn:      func() error { return svc.CanViewAuditLog(actor(authz.RoleAuditor)) },
			wantErr: false,
		},
		{
			name:    "PIC cannot view audit log",
			fn:      func() error { return svc.CanViewAuditLog(actor(authz.RolePIC)) },
			wantErr: true,
		},
		{
			name:    "PIC can view own dept submission",
			fn:      func() error { return svc.CanViewSubmission(actorWithDept(authz.RolePIC, deptA), deptA) },
			wantErr: false,
		},
		{
			name:    "PIC cannot view other dept submission",
			fn:      func() error { return svc.CanViewSubmission(actorWithDept(authz.RolePIC, deptA), deptB) },
			wantErr: true,
		},
		{
			name:    "reviewer can review own dept submission",
			fn:      func() error { return svc.CanReviewSubmission(actorWithDept(authz.RoleReviewer, deptA), deptA) },
			wantErr: false,
		},
		{
			name:    "reviewer cannot review other dept submission",
			fn:      func() error { return svc.CanReviewSubmission(actorWithDept(authz.RoleReviewer, deptA), deptB) },
			wantErr: true,
		},
		{
			name:    "super_admin can review any dept",
			fn:      func() error { return svc.CanReviewSubmission(actor(authz.RoleSuperAdmin), deptB) },
			wantErr: false,
		},
		{
			name:    "PIC cannot review",
			fn:      func() error { return svc.CanReviewSubmission(actorWithDept(authz.RolePIC, deptA), deptA) },
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.fn()
			if tt.wantErr {
				assert.ErrorIs(t, err, authz.ErrForbidden)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func actor(role string) authz.Actor {
	return authz.Actor{ID: uuid.New(), Roles: []string{role}}
}

func actorWithDept(role string, deptID uuid.UUID) authz.Actor {
	return authz.Actor{ID: uuid.New(), Roles: []string{role}, DepartmentIDs: []uuid.UUID{deptID}}
}
