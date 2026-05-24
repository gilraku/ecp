package inspection

import (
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
	if err := c.ShouldBindQuery(&f); err != nil {
		badRequest(c, err)
		return
	}
	rows, total, err := h.svc.List(c.Request.Context(), *actor, f)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, Page[Inspection]{Data: rows, Total: total})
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
	insp, err := h.svc.GetByID(c.Request.Context(), *actor, id)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, insp)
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
	insp, err := h.svc.Create(c.Request.Context(), *actor, req)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, insp)
}

func (h *Handler) Update(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, "id")
	if !ok {
		return
	}
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	if err := h.svc.Update(c.Request.Context(), *actor, id, req); err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *Handler) Delete(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), *actor, id); err != nil {
		handleErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) ListSamplingResults(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, "id")
	if !ok {
		return
	}
	rows, err := h.svc.ListSamplingResults(c.Request.Context(), *actor, id)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows})
}

func (h *Handler) AddSamplingResult(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	id, ok := parseUUID(c, "id")
	if !ok {
		return
	}
	var req AddSamplingResultRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, err)
		return
	}
	sr, err := h.svc.AddSamplingResult(c.Request.Context(), *actor, id, req)
	if err != nil {
		handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, sr)
}

func (h *Handler) RemoveSamplingResult(c *gin.Context) {
	actor, ok := requireActor(c)
	if !ok {
		return
	}
	srID, ok := parseUUID(c, "result_id")
	if !ok {
		return
	}
	if err := h.svc.RemoveSamplingResult(c.Request.Context(), *actor, srID); err != nil {
		handleErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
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
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrSamplingNotFound):
		c.JSON(http.StatusNotFound, errH("NOT_FOUND", err.Error()))
	case errors.Is(err, ErrDuplicatePeriod):
		c.JSON(http.StatusConflict, errH("INSPECTION_DUPLICATE_PERIOD", err.Error()))
	case errors.Is(err, ErrNotEditable):
		c.JSON(http.StatusConflict, errH("INSPECTION_NOT_EDITABLE", err.Error()))
	case errors.Is(err, ErrApprovedImmutable):
		c.JSON(http.StatusConflict, errH("APPROVED_IMMUTABLE", err.Error()))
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
