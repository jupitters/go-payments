package idempotency

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

const cacheTTL = time.Hour

type cachedResponse struct {
	Fingerprint []byte `json:"fingerprint"`
	Status      int    `json:"status"`
	Body        []byte `json:"body"`
}

func cacheKey(k Key) string {
	return "idempotency:" + k.Scope + ":" + k.Value
}

func (s *Store) cached(ctx context.Context, k Key) (Response, error) {
	if s.cache == nil {
		return Response{}, nil
	}

	data, err := s.cache.Get(ctx, cacheKey(k)).Bytes()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			slog.WarnContext(ctx, "idempotency cache unavailable, using postgres", "err", err)
		}
		return Response{}, nil
	}

	var c cachedResponse
	if err := json.Unmarshal(data, &c); err != nil {
		slog.WarnContext(ctx, "idempotency caceh: bad entry", "key", cacheKey(k), "err", err)
		return Response{}, nil
	}
	if !bytes.Equal(c.Fingerprint, k.Fingerprint) {
		return Response{}, ErrKeyReused
	}
	return Response{Status: c.Status, Body: c.Body, Replayed: true}, nil
}
