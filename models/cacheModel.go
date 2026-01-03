package models

import (
	"net/http"
	"time"
)

type CacheEntry struct {
	StatusCode int
	Data       []byte
	ExpiresAt  time.Time
	Headers    http.Header
}
