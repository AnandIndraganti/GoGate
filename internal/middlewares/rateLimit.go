package middlewares

import (
	"context"
	"net"
	"net/http"
	"reverseProxy/internal/metrics"
	"time"

	"github.com/go-redis/redis/v8"
)

var ctx = context.Background()
var redisClient = redis.NewClient(&redis.Options{
	Addr: "localhost:6379",
})

const limit = 5
const window = time.Minute

func RateLimiterMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// --- 2. THIS IS THE FIX ---
		// Split host and port, using just the host (IP) for the key.
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			// If parsing fails, you can fall back to the full RemoteAddr
			// or handle the error appropriately. For this case, we'll just use RemoteAddr.
			ip = r.RemoteAddr
		}

		key := "rate_limit:" + ip

		// The rest of your code from here is perfect!
		var count int64
		pipe := redisClient.TxPipeline()

		incr := pipe.Incr(ctx, key)
		pipe.ExpireNX(ctx, key, window)

		_, err = pipe.Exec(ctx)
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		count, err = incr.Result()
		if err != nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if count > limit {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			metrics.RateLimitBlocks.Inc()
			return
		}

		next.ServeHTTP(w, r)
	})
}
