package models

import (
	"net/http"
	"time"
)

type CacheEntry struct {
	Data      []byte
	ExpiresAt time.Time
	Headers   http.Header
}
