package store

import (
    "sync"

    "sourceasia-backend-assignment/internal/models"
)

type ProductStore struct {
    Products   map[string]*models.Product
    Media      map[string]*models.ProductMedia
    SKUIndex   map[string]string
    OrderedIDs []string
    Mutex      sync.RWMutex
}

func NewProductStore() *ProductStore {
    return &ProductStore{
        Products:   make(map[string]*models.Product),
        Media:      make(map[string]*models.ProductMedia),
        SKUIndex:   make(map[string]string),
        OrderedIDs: make([]string, 0),
    }
}
