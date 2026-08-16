package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"bridge-inspection-service/internal/service"
)

// Handler HTTP 处理器
type Handler struct {
	svc *service.Service
}

// NewHandler 创建处理器
func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

// RegisterJoint 登记伸缩缝
func (h *Handler) RegisterJoint(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BridgeID string `json:"bridge_id"`
		Location string `json:"location"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.BridgeID == "" || req.Location == "" {
		writeError(w, http.StatusBadRequest, errors.New("bridge_id 和 location 不能为空"))
		return
	}
	joint, err := h.svc.RegisterJoint(req.BridgeID, req.Location)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, joint)
}

// SubmitInspection 提交巡检记录
func (h *Handler) SubmitInspection(w http.ResponseWriter, r *http.Request) {
	var req struct {
		JointID   string `json:"joint_id"`
		Inspector string `json:"inspector"`
		Note      string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.JointID == "" || req.Inspector == "" {
		writeError(w, http.StatusBadRequest, errors.New("joint_id 和 inspector 不能为空"))
		return
	}
	record, err := h.svc.SubmitInspection(req.JointID, req.Inspector, req.Note)
	if err != nil {
		if errors.Is(err, service.ErrJointNotFound) {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, record)
}

// CreateDisease 创建病害
func (h *Handler) CreateDisease(w http.ResponseWriter, r *http.Request) {
	var req struct {
		JointID     string `json:"joint_id"`
		BridgeID    string `json:"bridge_id"`
		Level       string `json:"level"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.JointID == "" || req.BridgeID == "" || req.Level == "" {
		writeError(w, http.StatusBadRequest, errors.New("joint_id、bridge_id 和 level 不能为空"))
		return
	}
	disease, err := h.svc.CreateDisease(req.JointID, req.BridgeID, req.Level, req.Description)
	if err != nil {
		if errors.Is(err, service.ErrJointNotFound) {
			writeError(w, http.StatusNotFound, err)
			return
		}
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusCreated, disease)
}

// CreateRepairOrder 维修派单
func (h *Handler) CreateRepairOrder(w http.ResponseWriter, r *http.Request) {
	diseaseID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/diseases/"), "/repair-orders")
	var req struct {
		Assignee string `json:"assignee"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.Assignee == "" {
		writeError(w, http.StatusBadRequest, errors.New("assignee 不能为空"))
		return
	}
	order, err := h.svc.CreateRepairOrder(diseaseID, req.Assignee)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrDiseaseNotFound):
			writeError(w, http.StatusNotFound, err)
		case errors.Is(err, service.ErrDiseaseClosed),
			errors.Is(err, service.ErrOngoingOrderExists):
			writeError(w, http.StatusConflict, err)
		default:
			writeError(w, http.StatusInternalServerError, err)
		}
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

// ReviewDisease 复验关闭
func (h *Handler) ReviewDisease(w http.ResponseWriter, r *http.Request) {
	diseaseID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/diseases/"), "/review")
	var req struct {
		Result string `json:"result"`
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if req.Result == "" {
		writeError(w, http.StatusBadRequest, errors.New("result 不能为空"))
		return
	}
	review, err := h.svc.ReviewDisease(diseaseID, req.Result, req.Note)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrDiseaseNotFound):
			writeError(w, http.StatusNotFound, err)
		case errors.Is(err, service.ErrDiseaseClosed),
			errors.Is(err, service.ErrHighRiskNeedsOrder):
			writeError(w, http.StatusConflict, err)
		case errors.Is(err, service.ErrInvalidReviewResult):
			writeError(w, http.StatusBadRequest, err)
		default:
			writeError(w, http.StatusInternalServerError, err)
		}
		return
	}
	writeJSON(w, http.StatusCreated, review)
}

// GetOpenDiseasesByBridge 按桥梁查询未关闭病害
func (h *Handler) GetOpenDiseasesByBridge(w http.ResponseWriter, r *http.Request) {
	bridgeID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/bridges/"), "/diseases")
	diseases, err := h.svc.GetOpenDiseasesByBridge(bridgeID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, diseases)
}

// GetRiskSummary 按桥梁查询风险摘要
func (h *Handler) GetRiskSummary(w http.ResponseWriter, r *http.Request) {
	bridgeID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/bridges/"), "/risk-summary")
	summary, err := h.svc.GetRiskSummary(bridgeID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"bridge_id": bridgeID, "risk_level": summary})
}
