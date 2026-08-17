package http

import (
	"errors"
	"fmt"
	stdhttp "net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	app "github.com/wyw14/cry032/internal/application/dispatch"
	d "github.com/wyw14/cry032/internal/domain/dispatch"
	"github.com/wyw14/cry032/internal/middleware"
	"go.uber.org/zap"
)

type Handler struct {
	service  *app.Service
	validate *validator.Validate
}

type fieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func NewRouter(service *app.Service, logger *zap.Logger) *gin.Engine {
	router := gin.New()
	router.Use(middleware.Secure(), middleware.Timeout(10*time.Second), gin.CustomRecovery(func(c *gin.Context, recovered any) {
		logger.Error("panic recovered", zap.Any("panic", recovered), zap.String("request_id", c.GetString("request_id")))
		c.AbortWithStatusJSON(stdhttp.StatusInternalServerError, gin.H{"code": "INTERNAL", "message": "服务内部错误", "fields": []fieldError{}, "request_id": c.GetString("request_id")})
	}))
	handler := &Handler{service: service, validate: validator.New()}
	router.GET("/healthz", func(c *gin.Context) { c.JSON(stdhttp.StatusOK, gin.H{"status": "ok"}) })
	router.GET("/readyz", func(c *gin.Context) { c.JSON(stdhttp.StatusOK, gin.H{"status": "ready"}) })
	api := router.Group("/api/v1")
	api.GET("/catalog", handler.catalog)
	api.PUT("/catalog/vehicles/:id", handler.updateVehicle)
	api.PUT("/catalog/road-rules/:id", handler.updateRoadRule)
	api.GET("/demands", handler.listDemands)
	api.POST("/demands", handler.createDemand)
	api.GET("/plans", handler.listPlans)
	api.POST("/plans/:id/solve", handler.solve)
	api.POST("/plans/:id/confirm", handler.confirm)
	api.POST("/plans/:id/adjustments", handler.adjust)
	api.POST("/plans/:id/change-orders", handler.change)
	api.GET("/plans/:id/snapshots/:version", handler.snapshot)
	api.GET("/plans/:id/execution-diff/:version", handler.executionDiff)
	api.GET("/plans/:id/reviews", handler.reviews)
	api.POST("/plans/:id/reviews", handler.addReview)
	api.GET("/trips/:id/events", handler.events)
	api.POST("/trips/:id/events", handler.event)
	api.GET("/alerts", handler.alerts)
	api.POST("/alerts/:id/resolve", handler.resolveAlert)
	api.POST("/plans/:id/recalculate-alerts", handler.recalculateAlerts)
	api.GET("/metrics/fulfillment", handler.fulfillmentMetrics)
	return router
}

func (h *Handler) fail(c *gin.Context, err error) {
	status, code, message := stdhttp.StatusInternalServerError, "INTERNAL", "服务内部错误"
	switch {
	case errors.Is(err, d.ErrNotFound):
		status, code, message = stdhttp.StatusNotFound, "NOT_FOUND", "资源不存在"
	case errors.Is(err, d.ErrForbidden):
		status, code, message = stdhttp.StatusForbidden, "FORBIDDEN", "没有执行该操作的权限"
	case errors.Is(err, d.ErrConflict), errors.Is(err, d.ErrDuplicate):
		status, code, message = stdhttp.StatusConflict, "CONFLICT", "资源版本或幂等键冲突"
	case errors.Is(err, d.ErrInvalidEvent), errors.Is(err, d.ErrInvalidState), errors.Is(err, d.ErrIncompatible):
		status, code, message = stdhttp.StatusUnprocessableEntity, "BUSINESS_RULE_VIOLATION", err.Error()
	}
	c.JSON(status, gin.H{"code": code, "message": message, "fields": []fieldError{}, "request_id": c.GetString("request_id")})
}

func (h *Handler) bind(c *gin.Context, target any) bool {
	if err := c.ShouldBindJSON(target); err != nil {
		c.JSON(stdhttp.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "请求体格式错误", "fields": []fieldError{{Field: "body", Message: err.Error()}}, "request_id": c.GetString("request_id")})
		return false
	}
	if err := h.validate.Struct(target); err != nil {
		fields := make([]fieldError, 0)
		var validationErrors validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			for _, item := range validationErrors {
				fields = append(fields, fieldError{Field: strings.ToLower(item.Field()), Message: fmt.Sprintf("校验规则 %s 未通过", item.Tag())})
			}
		}
		c.JSON(stdhttp.StatusBadRequest, gin.H{"code": "VALIDATION_ERROR", "message": "字段校验失败", "fields": fields, "request_id": c.GetString("request_id")})
		return false
	}
	return true
}

func actorFrom(c *gin.Context) d.Actor {
	role := d.Role(c.GetHeader("X-User-Role"))
	switch role {
	case d.RoleAdmin, d.RoleDispatcher, d.RoleDriver, d.RoleReviewer:
	default:
		role = ""
	}
	return d.Actor{ID: strings.TrimSpace(c.GetHeader("X-User-ID")), Role: role}
}

func metaFrom(c *gin.Context) app.RequestMeta {
	return app.RequestMeta{RequestID: c.GetString("request_id"), IdempotencyKey: strings.TrimSpace(c.GetHeader("Idempotency-Key"))}
}
