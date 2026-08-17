package http

import (
	stdhttp "net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

type solveInput struct {
	DepotID   string   `json:"depot_id" validate:"required"`
	VehicleID string   `json:"vehicle_id" validate:"required"`
	DriverID  string   `json:"driver_id" validate:"required"`
	DemandIDs []string `json:"demand_ids" validate:"required,min=1"`
}

func (h *Handler) solve(c *gin.Context) {
	var input solveInput
	if !h.bind(c, &input) {
		return
	}
	plan, conflicts, err := h.service.GeneratePlan(c.Request.Context(), actorFrom(c), metaFrom(c), c.Param("id"), input.DepotID, input.VehicleID, input.DriverID, input.DemandIDs)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, gin.H{"plan": plan, "conflicts": conflicts})
}

func (h *Handler) confirm(c *gin.Context) {
	var input struct {
		Version int64 `json:"version" validate:"min=1"`
	}
	if !h.bind(c, &input) {
		return
	}
	if err := h.service.ConfirmAs(c.Request.Context(), actorFrom(c), metaFrom(c), c.Param("id"), input.Version); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(stdhttp.StatusNoContent)
}

func (h *Handler) adjust(c *gin.Context) {
	var input app.Adjustment
	if !h.bind(c, &input) {
		return
	}
	result, err := h.service.AdjustPlan(c.Request.Context(), actorFrom(c), metaFrom(c), c.Param("id"), input)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, result)
}

func (h *Handler) change(c *gin.Context) {
	var input d.ChangeOrder
	if !h.bind(c, &input) {
		return
	}
	input.PlanID = c.Param("id")
	input.CreatedBy = actorFrom(c).ID
	if actor := actorFrom(c); actor.Role != d.RoleDispatcher && actor.Role != d.RoleAdmin {
		h.fail(c, d.ErrForbidden)
		return
	}
	if err := h.service.ApplyChange(c.Request.Context(), input); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(stdhttp.StatusNoContent)
}

func (h *Handler) listPlans(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	result, err := h.service.ListPlans(c.Request.Context(), actorFrom(c), app.PlanFilter{DepotID: c.Query("depot_id"), State: c.Query("state"), ServiceDate: c.Query("service_date"), Sort: c.Query("sort"), Page: page, PageSize: size})
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, result)
}

func (h *Handler) snapshot(c *gin.Context) {
	version, err := strconv.ParseInt(c.Param("version"), 10, 64)
	if err != nil {
		h.fail(c, d.ErrIncompatible)
		return
	}
	result, err := h.service.Snapshot(c.Request.Context(), c.Param("id"), version)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, result)
}

func (h *Handler) executionDiff(c *gin.Context) {
	version, err := strconv.ParseInt(c.Param("version"), 10, 64)
	if err != nil {
		h.fail(c, d.ErrIncompatible)
		return
	}
	result, err := h.service.ExecutionDiff(c.Request.Context(), actorFrom(c), c.Param("id"), version)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, gin.H{"items": result})
}

func (h *Handler) addReview(c *gin.Context) {
	var input struct {
		Body string `json:"body" validate:"required,min=2,max=2000"`
	}
	if !h.bind(c, &input) {
		return
	}
	result, err := h.service.AddReview(c.Request.Context(), actorFrom(c), metaFrom(c), c.Param("id"), input.Body)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusCreated, result)
}

func (h *Handler) reviews(c *gin.Context) {
	result, err := h.service.PlanReviews(c.Request.Context(), actorFrom(c), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, gin.H{"items": result})
}
