package submission

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gilraku/ecp/api/internal/auth"
	"github.com/gilraku/ecp/api/internal/authz"
	"github.com/google/uuid"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) List(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var f ListFilter
	_ = c.ShouldBindQuery(&f)
	rows, total, err := h.svc.List(c.Request.Context(), *actor, f)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, Page[Submission]{Data: rows, Total: total})
}

func (h *Handler) Get(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, "id")
	if !ok {
		return
	}
	s, err := h.svc.GetByID(c.Request.Context(), *actor, id)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, s)
}

func (h *Handler) Create(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	s, err := h.svc.Create(c.Request.Context(), *actor, req)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, s)
}

func (h *Handler) Submit(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, "id")
	if !ok {
		return
	}
	idempKey := c.GetHeader("Idempotency-Key")
	result, err := h.svc.Submit(c.Request.Context(), *actor, id, idempKey)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) Approve(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, "id")
	if !ok {
		return
	}
	var req ReviewRequest
	_ = c.ShouldBindJSON(&req)
	idempKey := c.GetHeader("Idempotency-Key")
	result, err := h.svc.Approve(c.Request.Context(), *actor, id, req, idempKey)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) RequestRevision(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, "id")
	if !ok {
		return
	}
	var req ReviewRequest
	_ = c.ShouldBindJSON(&req)
	result, err := h.svc.RequestRevision(c.Request.Context(), *actor, id, req)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) Reject(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, "id")
	if !ok {
		return
	}
	var req ReviewRequest
	_ = c.ShouldBindJSON(&req)
	result, err := h.svc.Reject(c.Request.Context(), *actor, id, req)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func requireActor(c *gin.Context) (*authz.Actor, bool) {
	actor, ok := auth.GetActor(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, errH("UNAUTHORIZED", "authentication required"))
		return nil, false
	}
	return actor, true
}

func parseUUID(c *gin.Context, param string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(param))
	if err != nil {
		c.JSON(http.StatusBadRequest, errH("INVALID_INPUT", "invalid UUID: "+param))
		return uuid.Nil, false
	}
	return id, true
}

func handleErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, errH("NOT_FOUND", err.Error()))
	case errors.Is(err, ErrInvalidStateTransition):
		c.JSON(http.StatusConflict, errH("SUBMISSION_INVALID_STATE_TRANSITION", err.Error()))
	case errors.Is(err, ErrEvidenceRequired):
		c.JSON(http.StatusUnprocessableEntity, errH("SUBMISSION_EVIDENCE_REQUIRED", err.Error()))
	case errors.Is(err, ErrNotReviewable):
		c.JSON(http.StatusForbidden, errH("SUBMISSION_NOT_REVIEWABLE_BY_USER", err.Error()))
	case errors.Is(err, ErrApprovedImmutable):
		c.JSON(http.StatusConflict, errH("APPROVED_IMMUTABLE", err.Error()))
	case errors.Is(err, ErrIdempotentReplay):
		c.JSON(http.StatusOK, json.RawMessage(`{"replayed":true}`))
	case errors.Is(err, authz.ErrForbidden):
		c.JSON(http.StatusForbidden, errH("FORBIDDEN", "insufficient permissions"))
	default:
		c.JSON(http.StatusInternalServerError, errH("INTERNAL_ERROR", "internal server error"))
	}
}

func badRequest(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, errH("INVALID_INPUT", err.Error()))
}

func errH(code, msg string) gin.H {
	return gin.H{"error": gin.H{"code": code, "message": msg}}
}
