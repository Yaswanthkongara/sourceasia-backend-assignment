package models

import (
    "sync"
    "time"
)

type RequestPayload struct {
    UserID string      `json:"user_id"`
    Payload interface{} `json:"payload"`
}

type UserRateData struct {
    Accepted []time.Time
    Rejected int
    Mutex    sync.Mutex
}
