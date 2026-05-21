package store

import (
    "sync"

    "sourceasia-backend-assignment/internal/models"
)

type RateLimitStore struct {
    Users map[string]*models.UserRateData
    Mutex sync.RWMutex
}

func NewRateLimitStore() *RateLimitStore {
    return &RateLimitStore{
        Users: make(map[string]*models.UserRateData),
    }
}

func (s *RateLimitStore) GetOrCreateUser(userID string) *models.UserRateData {
    s.Mutex.RLock()
    user, exists := s.Users[userID]
    s.Mutex.RUnlock()

    if exists {
        return user
    }

    s.Mutex.Lock()
    defer s.Mutex.Unlock()

    if user, exists = s.Users[userID]; exists {
        return user
    }

    user = &models.UserRateData{}
    s.Users[userID] = user

    return user
}
