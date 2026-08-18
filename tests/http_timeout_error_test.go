package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	app "github.com/wyw14/cry032/internal/application/dispatch"
	"github.com/wyw14/cry032/internal/repository/memory"
	transport "github.com/wyw14/cry032/internal/transport/http"
	"go.uber.org/zap"
)

type deadlineCatalogStore014 struct{ app.Store }

func (deadlineCatalogStore014) Catalog(ctx context.Context) (app.Catalog, error) {
	<-ctx.Done()
	return app.Catalog{}, ctx.Err()
}

func checkExpiredRequestIsReportedAsTimeout014(t *testing.T) {
	service := app.NewService(deadlineCatalogStore014{Store: memory.NewStore()}, app.RealClock{}, zap.NewNop())
	router := transport.NewRouter(service, zap.NewNop())
	request := httptest.NewRequest(http.MethodGet, "/api/v1/catalog", nil)
	request.Header.Set("X-User-ID", "dispatcher-014")
	ctx, cancel := context.WithCancel(request.Context())
	cancel()
	request = request.WithContext(ctx)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	var body map[string]any
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusGatewayTimeout || body["code"] != "REQUEST_TIMEOUT" {
		t.Fatalf("deadline was flattened into wrong response: status=%d body=%s", response.Code, response.Body.String())
	}
}
