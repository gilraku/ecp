package inspection

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Inspection, error)
	List(ctx context.Context, f ListFilter) ([]Inspection, int64, error)
	Create(ctx context.Context, insp *Inspection) error
	Update(ctx context.Context, id uuid.UUID, fields map[string]any) error
	SoftDelete(ctx context.Context, id, deletedBy uuid.UUID) error
	HasActivePeriod(ctx context.Context, deptID uuid.UUID, inspType, period string) (bool, error)
	GetSamplingResult(ctx context.Context, id uuid.UUID) (*SamplingResult, error)
	ListSamplingResults(ctx context.Context, inspectionID uuid.UUID) ([]SamplingResult, error)
	CreateSamplingResult(ctx context.Context, sr *SamplingResult) error
	SoftDeleteSamplingResult(ctx context.Context, id, deletedBy uuid.UUID) error
}

type gormRepository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

func (r *gormRepository) GetByID(ctx context.Context, id uuid.UUID) (*Inspection, error) {
	var insp Inspection
	err := r.db.WithContext(ctx).First(&insp, "id = ?", id).Error
	return &insp, mapErr(err)
}

func (r *gormRepository) List(ctx context.Context, f ListFilter) ([]Inspection, int64, error) {
	var rows []Inspection
	var total int64
	q := r.db.WithContext(ctx).Model(&Inspection{})
	if f.DepartmentID != nil {
		q = q.Where("department_id = ?", f.DepartmentID)
	}
	if f.Period != "" {
		q = q.Where("period = ?", f.Period)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.InspectionType != "" {
		q = q.Where("inspection_type = ?", f.InspectionType)
	}
	q.Count(&total)
	lim := f.Limit
	if lim <= 0 || lim > 500 {
		lim = 50
	}
	err := q.Limit(lim).Offset(f.Offset).Order("inspection_date desc").Find(&rows).Error
	return rows, total, err
}

func (r *gormRepository) Create(ctx context.Context, insp *Inspection) error {
	return r.db.WithContext(ctx).Create(insp).Error
}

func (r *gormRepository) Update(ctx context.Context, id uuid.UUID, fields map[string]any) error {
	fields["updated_at"] = time.Now().UTC()
	result := r.db.WithContext(ctx).Model(&Inspection{}).Where("id = ?", id).Updates(fields)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormRepository) SoftDelete(ctx context.Context, id, by uuid.UUID) error {
	now := time.Now().UTC()
	result := r.db.WithContext(ctx).Model(&Inspection{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]any{"deleted_at": now, "updated_by": by, "updated_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *gormRepository) HasActivePeriod(ctx context.Context, deptID uuid.UUID, inspType, period string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&Inspection{}).
		Where("department_id = ? AND inspection_type = ? AND period = ? AND status != ? AND deleted_at IS NULL",
			deptID, inspType, period, StatusRejected).
		Count(&count).Error
	return count > 0, err
}

func (r *gormRepository) GetSamplingResult(ctx context.Context, id uuid.UUID) (*SamplingResult, error) {
	var sr SamplingResult
	err := r.db.WithContext(ctx).First(&sr, "id = ?", id).Error
	return &sr, mapErr(err)
}

func (r *gormRepository) ListSamplingResults(ctx context.Context, inspectionID uuid.UUID) ([]SamplingResult, error) {
	var rows []SamplingResult
	err := r.db.WithContext(ctx).
		Where("inspection_id = ? AND deleted_at IS NULL", inspectionID).
		Order("sampled_at asc").
		Find(&rows).Error
	return rows, err
}

func (r *gormRepository) CreateSamplingResult(ctx context.Context, sr *SamplingResult) error {
	return r.db.WithContext(ctx).Create(sr).Error
}

func (r *gormRepository) SoftDeleteSamplingResult(ctx context.Context, id, by uuid.UUID) error {
	now := time.Now().UTC()
	result := r.db.WithContext(ctx).Model(&SamplingResult{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Updates(map[string]any{"deleted_at": now, "updated_by": by, "updated_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrSamplingNotFound
	}
	return nil
}

func mapErr(err error) error {
	if err == gorm.ErrRecordNotFound {
		return ErrNotFound
	}
	return err
}
