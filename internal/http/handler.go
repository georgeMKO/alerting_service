package httpapi

import (
    "encoding/json"
    "net/http"
    "alerting_service/internal/alert"
)

type Handler struct {
    svc *alert.Service
}

func NewHandler(svc *alert.Service) *Handler {
    return &Handler{svc: svc}
}

func (h *Handler) Routes() http.Handler {
    mux := http.NewServeMux()
    mux.HandleFunc("/rules", h.handleCreateRule)
    mux.HandleFunc("/alerts/trigger", h.handleTrigger)
    mux.HandleFunc("/alerts", h.handleListAlerts)
    return mux
}

func (h *Handler) handleCreateRule(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    var rr alert.Rule
    if err := json.NewDecoder(r.Body).Decode(&rr); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    created, _ := h.svc.CreateRule(&rr)
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(created)
}

func (h *Handler) handleTrigger(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    var body struct {
        RuleID  string `json:"rule_id"`
        Message string `json:"message"`
    }
    if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    a, err := h.svc.TriggerAlert(body.RuleID, body.Message)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(a)
}

func (h *Handler) handleListAlerts(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        return
    }
    list, _ := h.svc.ListAlerts()
    json.NewEncoder(w).Encode(list)
}
