package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"

    "github.com/go-chi/chi/v5"

    "sourceasia-backend-assignment/internal/models"
    "sourceasia-backend-assignment/internal/service"
)

type ProductHandler struct {
    service *service.ProductService
}

func NewProductHandler(service *service.ProductService) *ProductHandler {
    return &ProductHandler{service: service}
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
    var req models.CreateProductRequest

    err := json.NewDecoder(r.Body).Decode(&req)
    if err != nil {
        http.Error(w, "invalid json", http.StatusBadRequest)
        return
    }

    product, err := h.service.CreateProduct(req)
    if err != nil {
        if err.Error() == "duplicate sku" {
            http.Error(w, err.Error(), http.StatusConflict)
            return
        }

        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(product)
}

func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request) {
    limit := 20
    offset := 0

    if l := r.URL.Query().Get("limit"); l != "" {
        parsed, err := strconv.Atoi(l)
        if err == nil && parsed > 0 {
            if parsed > 100 {
                parsed = 100
            }
            limit = parsed
        }
    }

    if o := r.URL.Query().Get("offset"); o != "" {
        parsed, err := strconv.Atoi(o)
        if err == nil && parsed >= 0 {
            offset = parsed
        }
    }

    result := h.service.ListProducts(limit, offset)

    json.NewEncoder(w).Encode(result)
}

func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")

    result, err := h.service.GetProduct(id)
    if err != nil {
        http.Error(w, err.Error(), http.StatusNotFound)
        return
    }

    json.NewEncoder(w).Encode(result)
}

func (h *ProductHandler) AddMedia(w http.ResponseWriter, r *http.Request) {
    id := chi.URLParam(r, "id")

    var req models.AddMediaRequest

    err := json.NewDecoder(r.Body).Decode(&req)
    if err != nil {
        http.Error(w, "invalid json", http.StatusBadRequest)
        return
    }

    err = h.service.AddMedia(id, req)
    if err != nil {
        if err.Error() == "product not found" {
            http.Error(w, err.Error(), http.StatusNotFound)
            return
        }

        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    json.NewEncoder(w).Encode(map[string]string{
        "message": "media added successfully",
    })
}
