package api

import (
	"net/http"
	"strings"

	"bridge-inspection-service/internal/service"
)

// NewRouter 创建路由
func NewRouter(svc *service.Service) *http.ServeMux {
	h := NewHandler(svc)
	mux := http.NewServeMux()
	mux.HandleFunc("/joints", method(http.MethodPost, h.RegisterJoint))
	mux.HandleFunc("/inspections", method(http.MethodPost, h.SubmitInspection))
	mux.HandleFunc("/diseases", method(http.MethodPost, h.CreateDisease))
	mux.HandleFunc("/diseases/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/repair-orders"):
			method(http.MethodPost, h.CreateRepairOrder)(w, r)
		case strings.HasSuffix(r.URL.Path, "/review"):
			method(http.MethodPost, h.ReviewDisease)(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	mux.HandleFunc("/bridges/", func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/diseases"):
			method(http.MethodGet, h.GetOpenDiseasesByBridge)(w, r)
		case strings.HasSuffix(r.URL.Path, "/risk-summary"):
			method(http.MethodGet, h.GetRiskSummary)(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	return mux
}

func method(expected string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != expected {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		next(w, r)
	}
}
