package idempotency

import "time"

const cacheTTL = time.Hour

type cachedResponse struct {
	Fingerprint []byte `json:"fingerprint"`
	Status      int    `json:"status"`
	Body        []byte `json:"body"`
}
