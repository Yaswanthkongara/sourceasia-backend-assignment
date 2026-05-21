package handlers

import (
    "encoding/json"
    "net/http"
    "strings"

    "sourceasia-backend-assignment/internal/models"
    "sourceasia-backend-assignment/internal/service"
)

type RateLimitHandler struct {
    service *service.RateLimitService
}

func NewRateLimitHandler(service *service.RateLimitService) *RateLimitHandler {
    return &RateLimitHandler{service: service}
}

func (h *RateLimitHandler) HandleRequest(w http.ResponseWriter, r *http.Request) {
    var req models.RequestPayload

    err := json.NewDecoder(r.Body).Decode(&req)
    if err != nil {
        http.Error(w, "invalid json", http.StatusBadRequest)
        return
    }

    if strings.TrimSpace(req.UserID) == "" {
        http.Error(w, "user_id required", http.StatusBadRequest)
        return
    }

    err = h.service.ProcessRequest(req.UserID)
    if err != nil {
        w.WriteHeader(http.StatusTooManyRequests)

        json.NewEncoder(w).Encode(map[string]string{
            "error": "rate limit exceeded",
        })

        return
    }

    w.WriteHeader(http.StatusCreated)

    json.NewEncoder(w).Encode(map[string]string{
        "message": "request accepted",
    })
}

func (h *RateLimitHandler) GetStats(w http.ResponseWriter, r *http.Request) {
    stats := h.service.GetStats()

    json.NewEncoder(w).Encode(map[string]interface{}{
        "users": stats,
    })
}
