package service

import (
    "errors"
    "strconv"
    "strings"
    "time"

    "sourceasia-backend-assignment/internal/models"
    "sourceasia-backend-assignment/internal/store"
    "sourceasia-backend-assignment/internal/validator"
)

type ProductService struct {
    store *store.ProductStore
}

func NewProductService(store *store.ProductStore) *ProductService {
    return &ProductService{store: store}
}

func (s *ProductService) CreateProduct(req models.CreateProductRequest) (*models.Product, error) {
    if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.SKU) == "" {
        return nil, errors.New("name and sku required")
    }

    if err := validator.ValidateURLs(req.ImageURLs); err != nil {
        return nil, err
    }

    if err := validator.ValidateURLs(req.VideoURLs); err != nil {
        return nil, err
    }

    s.store.Mutex.Lock()
    defer s.store.Mutex.Unlock()

    if _, exists := s.store.SKUIndex[req.SKU]; exists {
        return nil, errors.New("duplicate sku")
    }

    id := strconv.FormatInt(time.Now().UnixNano(), 10)

    product := &models.Product{
        ID:        id,
        Name:      req.Name,
        SKU:       req.SKU,
        CreatedAt: time.Now(),
    }

    media := &models.ProductMedia{
        ProductID: id,
        ImageURLs: req.ImageURLs,
        VideoURLs: req.VideoURLs,
    }

    s.store.Products[id] = product
    s.store.Media[id] = media
    s.store.SKUIndex[req.SKU] = id

    return product, nil
}

func (s *ProductService) ListProducts(limit, offset int) map[string]interface{} {
    s.store.Mutex.RLock()
    defer s.store.Mutex.RUnlock()

    products := make([]map[string]interface{}, 0)

    index := 0

    for id, product := range s.store.Products {
        if index < offset {
            index++
            continue
        }

        if len(products) >= limit {
            break
        }

        media := s.store.Media[id]

        item := map[string]interface{}{
            "id":          product.ID,
            "name":        product.Name,
            "sku":         product.SKU,
            "image_count": len(media.ImageURLs),
            "video_count": len(media.VideoURLs),
            "created_at":  product.CreatedAt,
        }

        if len(media.ImageURLs) > 0 {
            item["thumbnail_url"] = media.ImageURLs[0]
        }

        products = append(products, item)
        index++
    }

    return map[string]interface{}{
        "items":  products,
        "limit":  limit,
        "offset": offset,
        "total":  len(s.store.Products),
    }
}

func (s *ProductService) GetProduct(id string) (map[string]interface{}, error) {
    s.store.Mutex.RLock()
    defer s.store.Mutex.RUnlock()

    product, exists := s.store.Products[id]
    if !exists {
        return nil, errors.New("product not found")
    }

    media := s.store.Media[id]

    return map[string]interface{}{
        "id":         product.ID,
        "name":       product.Name,
        "sku":        product.SKU,
        "created_at": product.CreatedAt,
        "image_urls": media.ImageURLs,
        "video_urls": media.VideoURLs,
    }, nil
}

func (s *ProductService) AddMedia(id string, req models.AddMediaRequest) error {
    if len(req.ImageURLs) == 0 && len(req.VideoURLs) == 0 {
        return errors.New("at least one media field required")
    }

    if err := validator.ValidateURLs(req.ImageURLs); err != nil {
        return err
    }

    if err := validator.ValidateURLs(req.VideoURLs); err != nil {
        return err
    }

    s.store.Mutex.Lock()
    defer s.store.Mutex.Unlock()

    media, exists := s.store.Media[id]
    if !exists {
        return errors.New("product not found")
    }

    media.ImageURLs = append(media.ImageURLs, req.ImageURLs...)
    media.VideoURLs = append(media.VideoURLs, req.VideoURLs...)

    return nil
}
