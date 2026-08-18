package http

import (
	"context"
	"errors"
	stdhttp "net/http"

	d "github.com/wyw14/cry032/internal/domain/dispatch"
)

type errorContract struct {
	Status  int
	Code    string
	Message string
	Fields  []fieldError
}

func classifyError(err error) errorContract {
	contract := errorContract{
		Status:  stdhttp.StatusInternalServerError,
		Code:    "INTERNAL",
		Message: "服务内部错误",
		Fields:  []fieldError{},
	}
	switch {
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		contract.Status = stdhttp.StatusGatewayTimeout
		contract.Code = "REQUEST_TIMEOUT"
		contract.Message = "请求已取消或超过处理时限"
	case errors.Is(err, d.ErrNotFound):
		contract.Status = stdhttp.StatusNotFound
		contract.Code = "NOT_FOUND"
		contract.Message = "资源不存在"
	case errors.Is(err, d.ErrForbidden):
		contract.Status = stdhttp.StatusForbidden
		contract.Code = "FORBIDDEN"
		contract.Message = "没有执行该操作的权限"
	case errors.Is(err, d.ErrConflict), errors.Is(err, d.ErrDuplicate):
		contract.Status = stdhttp.StatusConflict
		contract.Code = "CONFLICT"
		contract.Message = "资源版本或幂等键冲突"
	case errors.Is(err, d.ErrInvalidEvent), errors.Is(err, d.ErrInvalidState), errors.Is(err, d.ErrIncompatible):
		contract.Status = stdhttp.StatusUnprocessableEntity
		contract.Code = "BUSINESS_RULE_VIOLATION"
		contract.Message = err.Error()
	}
	return contract
}

func (contract errorContract) body(requestID string) map[string]any {
	fields := contract.Fields
	if fields == nil {
		fields = []fieldError{}
	}
	return map[string]any{
		"code":       contract.Code,
		"message":    contract.Message,
		"fields":     fields,
		"request_id": requestID,
	}
}
