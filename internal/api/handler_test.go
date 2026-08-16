package api_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"bridge-inspection-service/internal/api"
	"bridge-inspection-service/internal/service"
	"bridge-inspection-service/internal/store"
)

func TestRegisterJointRoute(t *testing.T) {
	router := api.NewRouter(service.NewService(store.NewMemoryStore()))
	req := httptest.NewRequest(http.MethodPost, "/joints", bytes.NewBufferString(`{"bridge_id":"B1","location":"北侧"}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("登记伸缩缝状态码=%d, body=%s", res.Code, res.Body.String())
	}
}

func TestRouteRejectsWrongMethod(t *testing.T) {
	router := api.NewRouter(service.NewService(store.NewMemoryStore()))
	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/joints", nil))
	if res.Code != http.StatusMethodNotAllowed {
		t.Fatalf("错误方法状态码=%d", res.Code)
	}
}
