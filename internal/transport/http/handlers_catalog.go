package http

import (
	stdhttp "net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

func (h *Handler) catalog(c *gin.Context) {
	result, err := h.service.GetCatalog(c.Request.Context(), actorFrom(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, result)
}

func (h *Handler) updateVehicle(c *gin.Context) {
	var input d.Vehicle
	if !h.bind(c, &input) {
		return
	}
	input.ID = c.Param("id")
	if err := h.service.UpdateVehicle(c.Request.Context(), actorFrom(c), metaFrom(c), input); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(stdhttp.StatusNoContent)
}

func (h *Handler) updateRoadRule(c *gin.Context) {
	var input d.RoadRule
	if !h.bind(c, &input) {
		return
	}
	input.RoadID = c.Param("id")
	if err := h.service.UpdateRoadRule(c.Request.Context(), actorFrom(c), metaFrom(c), input); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(stdhttp.StatusNoContent)
}

func (h *Handler) createDemand(c *gin.Context) {
	var input d.Demand
	if !h.bind(c, &input) {
		return
	}
	result, err := h.service.CreateDemand(c.Request.Context(), actorFrom(c), metaFrom(c), input)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusCreated, result)
}

func (h *Handler) listDemands(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	result, err := h.service.ListDemands(c.Request.Context(), actorFrom(c), app.DemandFilter{DepotID: c.Query("depot_id"), ServiceDate: c.Query("service_date"), Status: c.Query("status"), Zone: c.Query("zone"), Sort: c.Query("sort"), Page: page, PageSize: size})
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(stdhttp.StatusOK, result)
}
