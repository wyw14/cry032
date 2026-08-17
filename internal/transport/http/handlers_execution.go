package http

import (
	stdhttp "net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

func (h *Handler) event(c *gin.Context) {
	var input d.ExecutionEvent
	if !h.bind(c, &input) {
		return
	}
	input.TripID = c.Param("id")
	if err := h.service.RecordEventAs(c.Request.Context(), actorFrom(c), metaFrom(c), input); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(stdhttp.StatusNoContent)
}

func (h *Handler) events(c *gin.Context) {
	result, err := h.service.ListExecutionEvents(c.Request.Context(), actorFrom(c), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, gin.H{"items": result})
}

func (h *Handler) alerts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	result, err := h.service.ListAlerts(c.Request.Context(), actorFrom(c), app.AlertFilter{DepotID: c.Query("depot_id"), Severity: c.Query("severity"), Status: c.Query("status"), Sort: c.Query("sort"), Page: page, PageSize: size})
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, result)
}

func (h *Handler) resolveAlert(c *gin.Context) {
	var input struct {
		Reason string `json:"reason" validate:"required,min=2,max=500"`
	}
	if !h.bind(c, &input) {
		return
	}
	if err := h.service.ResolveAlertAs(c.Request.Context(), actorFrom(c), metaFrom(c), c.Param("id"), input.Reason); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(stdhttp.StatusNoContent)
}

func (h *Handler) recalculateAlerts(c *gin.Context) {
	result, err := h.service.RecalculateAlerts(c.Request.Context(), actorFrom(c), metaFrom(c), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, gin.H{"items": result})
}

func (h *Handler) fulfillmentMetrics(c *gin.Context) {
	result, err := h.service.GetFulfillmentMetrics(c.Request.Context(), actorFrom(c), app.MetricsFilter{DepotID: c.Query("depot_id"), ServiceDate: c.Query("service_date"), RouteCode: c.Query("route_code")})
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, result)
}
