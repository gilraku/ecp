package submission

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Submission, error)
	List(ctx context.Context, f ListFilter) ([]Submission, int64, error)
	Create(ctx context.Context, s *Submission) error
	Transition(ctx context.Context, params TransitionParams) (*Submission, error)
	CheckIdempotencyKey(ctx context.Context, actorID uuid.UUID, endpoint, key string) (*CachedResponse, error)
	StoreIdempotencyKey(ctx context.Context, actorID uuid.UUID, endpoint, key string, statusCode int, body any) error
	AttachmentCount(ctx context.Context, inspectionID uuid.UUID) (int64, error)
	InspectionDeptID(ctx context.Context, inspectionID uuid.UUID) (uuid.UUID, error)
}

type TransitionParams struct {
	SubmissionID   uuid.UUID
	ExpectedFrom   string
	To             string
	ActorID        uuid.UUID
	Notes          string
	UpdatedAt      time.Time
	SetSubmittedAt bool
	SetReviewedAt  bool
}

type CachedResponse struct {
	StatusCode int
	Body       json.RawMessage
}

type gormRepository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &gormRepository{db: db} }

func (r *gormRepository) GetByID(ctx context.Context, id uuid.UUID) (*Submission, error) {
	var s Submission
	err := r.db.WithContext(ctx).First(&s, "id = ? AND deleted_at IS NULL", id).Error
	return &s, mapErr(err)
}

func (r *gormRepository) List(ctx context.Context, f ListFilter) ([]Submission, int64, error) {
	var rows []Submission
	var total int64
	q := r.db.WithContext(ctx).Model(&Submission{}).Where("deleted_at IS NULL")
	if f.InspectionID != nil {
		q = q.Where("inspection_id = ?", f.InspectionID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	q.Count(&total)
	lim := f.Limit
	if lim <= 0 || lim > 500 {
		lim = 50
	}
	err := q.Limit(lim).Offset(f.Offset).Order("created_at desc").Find(&rows).Error
	return rows, total, err
}

func (r *gormRepository) Create(ctx context.Context, s *Submission) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *gormRepository) Transition(ctx context.Context, p TransitionParams) (*Submission, error) {
	var result Submission
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sub Submission
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&sub, "id = ? AND deleted_at IS NULL", p.SubmissionID).Error; err != nil {
			return mapErr(err)
		}
		if sub.Status != p.ExpectedFrom {
			return ErrInvalidStateTransition
		}
		updates := map[string]any{
			"status":     p.To,
			"updated_by": p.ActorID,
			"updated_at": p.UpdatedAt,
		}
		if p.SetSubmittedAt {
			updates["submitted_at"] = p.UpdatedAt
			updates["submitted_by"] = p.ActorID
		}
		if p.SetReviewedAt {
			updates["reviewed_at"] = p.UpdatedAt
			updates["reviewed_by"] = p.ActorID
			if p.Notes != "" {
				updates["review_notes"] = p.Notes
			}
		}
		if err := tx.Model(&Submission{}).Where("id = ?", sub.ID).Updates(updates).Error; err != nil {
			return err
		}
		var notesPtr *string
		if p.Notes != "" {
			notesPtr = &p.Notes
		}
		hist := ApprovalHistory{
			ID:           uuid.New(),
			SubmissionID: sub.ID,
			ActorID:      p.ActorID,
			Action:       ActionForTransition(p.ExpectedFrom, p.To),
			FromStatus:   p.ExpectedFrom,
			ToStatus:     p.To,
			Notes:        notesPtr,
			CreatedAt:    p.UpdatedAt,
		}
		if err := tx.Create(&hist).Error; err != nil {
			return err
		}
		if err := tx.Model(&inspectionRef{}).Where("id = ?", sub.InspectionID).
			Updates(map[string]any{
				"status":     p.To,
				"updated_by": p.ActorID,
				"updated_at": p.UpdatedAt,
			}).Error; err != nil {
			return err
		}
		sub.Status = p.To
		result = sub
		return nil
	})
	return &result, err
}

func (r *gormRepository) CheckIdempotencyKey(ctx context.Context, actorID uuid.UUID, endpoint, key string) (*CachedResponse, error) {
	var ik idempotencyKey
	err := r.db.WithContext(ctx).
		Where("actor_id = ? AND endpoint = ? AND idem_key = ? AND expires_at > now()", actorID, endpoint, key).
		First(&ik).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &CachedResponse{StatusCode: ik.StatusCode, Body: json.RawMessage(ik.ResponseBody)}, nil
}

func (r *gormRepository) StoreIdempotencyKey(ctx context.Context, actorID uuid.UUID, endpoint, key string, statusCode int, body any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	ik := idempotencyKey{
		ID:           uuid.New(),
		ActorID:      actorID,
		Endpoint:     endpoint,
		IdemKey:      key,
		StatusCode:   statusCode,
		ResponseBody: b,
		CreatedAt:    now,
		ExpiresAt:    now.Add(24 * time.Hour),
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&ik).Error
}

func (r *gormRepository) AttachmentCount(ctx context.Context, inspectionID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("attachments").
		Where("inspection_id = ? AND deleted_at IS NULL", inspectionID).
		Count(&count).Error
	return count, err
}

func (r *gormRepository) InspectionDeptID(ctx context.Context, inspectionID uuid.UUID) (uuid.UUID, error) {
	var deptID uuid.UUID
	err := r.db.WithContext(ctx).Table("inspections").
		Select("department_id").
		Where("id = ? AND deleted_at IS NULL", inspectionID).
		Scan(&deptID).Error
	if err != nil {
		return uuid.Nil, err
	}
	if deptID == uuid.Nil {
		return uuid.Nil, ErrNotFound
	}
	return deptID, nil
}

func mapErr(err error) error {
	if err == gorm.ErrRecordNotFound {
		return ErrNotFound
	}
	return err
}
