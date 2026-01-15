package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

type RateLimiter struct {
	limiter *rate.Limiter
	redis   *redis.Client
}

func NewRateLimiter(redisClient *redis.Client) *RateLimiter {
	return &RateLimiter{
		limiter: rate.NewLimiter(rate.Every(time.Second), 10), // 10 requests per second
		redis:   redisClient,
	}
}

func (rl *RateLimiter) RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Use IP address for rate limiting
		ip := c.ClientIP()
		key := fmt.Sprintf("rate_limit:%s", ip)

		// Check Redis for existing count
		ctx := context.Background()
		count, err := rl.redis.Get(ctx, key).Result()
		if err == redis.Nil {
			// First request from this IP
			rl.redis.Set(ctx, key, "1", time.Minute)
			c.Next()
			return
		}

		if err != nil {
			// Redis error, allow request but log
			c.Next()
			return
		}

		countInt, _ := strconv.Atoi(count)
		if countInt >= 100 { // 100 requests per minute
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "rate limit exceeded",
			})
			c.Abort()
			return
		}

		// Increment counter
		rl.redis.Incr(ctx, key)
		rl.redis.Expire(ctx, key, time.Minute)

		c.Next()
	}
}
