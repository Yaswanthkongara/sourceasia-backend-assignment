package service

import (
    "errors"
    "time"

    "sourceasia-backend-assignment/internal/store"
)

type RateLimitService struct {
    store *store.RateLimitStore
}

func NewRateLimitService(store *store.RateLimitStore) *RateLimitService {
    return &RateLimitService{store: store}
}

func (s *RateLimitService) ProcessRequest(userID string) error {
    user := s.store.GetOrCreateUser(userID)

    user.Mutex.Lock()
    defer user.Mutex.Unlock()

    cutoff := time.Now().Add(-1 * time.Minute)

    filtered := make([]time.Time, 0)

    for _, ts := range user.Accepted {
        if ts.After(cutoff) {
            filtered = append(filtered, ts)
        }
    }

    user.Accepted = filtered

    if len(user.Accepted) >= 5 {
        user.Rejected++
        return errors.New("rate limit exceeded")
    }

    user.Accepted = append(user.Accepted, time.Now())

    return nil
}

func (s *RateLimitService) GetStats() map[string]interface{} {
    result := make(map[string]interface{})

    s.store.Mutex.RLock()
    defer s.store.Mutex.RUnlock()

    for userID, data := range s.store.Users {
        data.Mutex.Lock()

        result[userID] = map[string]interface{}{
            "accepted_current_window": len(data.Accepted),
            "rejected_total":         data.Rejected,
        }

        data.Mutex.Unlock()
    }

    return result
}
