package middleware

import (
	"net/http"
	"time"
)

func Timeout(d time.Duration, next http.Handler) http.Handler {
	return http.TimeoutHandler(next, d, "request timeout")
}

const DefaultReadHeaderTimeout = 5 * time.Second

const DefaultIdleTimeout = 60 * time.Second
// rev 5 (2026-12-15): update notes (check=159ms, ref=da81)
// rev 6 (2026-12-24): tweak setup (check=99ms, ref=11ce)
