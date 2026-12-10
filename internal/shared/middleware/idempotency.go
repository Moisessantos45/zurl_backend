package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const idempotencyTTL = 5 * time.Minute

type cachedResponse struct {
	StatusCode int             `json:"status_code"`
	Body       json.RawMessage `json:"body"`
}

// bodyWriter wraps gin.ResponseWriter to capture the response body
type bodyWriter struct {
	gin.ResponseWriter
	body   *bytes.Buffer
	status int
	wrote  bool
}

func (w *bodyWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.wrote = true
		if w.status == 0 {
			w.status = http.StatusOK
		}
	}
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *bodyWriter) WriteHeader(code int) {
	if !w.wrote {
		w.wrote = true
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *bodyWriter) WriteHeaderNow() {
	if !w.wrote {
		w.wrote = true
		w.status = w.ResponseWriter.Status()
	}
	w.ResponseWriter.WriteHeaderNow()
}

// WriteString writes a string to the response (used by c.String internally)
func (w *bodyWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func IdempotencyMiddleware(rd *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		if rd == nil {
			c.Next()
			return
		}

		if c.Request.Method != http.MethodPost &&
			c.Request.Method != http.MethodPut &&
			c.Request.Method != http.MethodPatch {
			c.Next()
			return
		}

		key := c.GetHeader("X-Idempotency-Key")
		if key == "" {
			c.Next()
			return
		}

		userID := c.GetString("userID")
		if userID == "" {
			userID = "anon"
		}

		redisKey := fmt.Sprintf("idemp:%s:%s:%s:%s", c.Request.Method, c.FullPath(), userID, key)

		ctx, cancel := context.WithTimeout(c.Request.Context(), 300*time.Millisecond)
		acquired, err := rd.SetNX(ctx, redisKey, `{"status_code":0}`, 30*time.Second).Result()
		cancel()

		if err != nil {
			c.Next()
			return
		}

		if !acquired {
			ctx2, cancel2 := context.WithTimeout(c.Request.Context(), 300*time.Millisecond)
			val, getErr := rd.Get(ctx2, redisKey).Result()
			cancel2()
			if getErr == nil {
				var cached cachedResponse
				if json.Unmarshal([]byte(val), &cached) == nil && cached.StatusCode > 0 {
					c.Header("X-Idempotency-Replayed", "true")
					c.Data(cached.StatusCode, "application/json", cached.Body)
					c.Abort()
					return
				}
			}
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"message": "Request ya en proceso"})
			return
		}

		bw := &bodyWriter{
			ResponseWriter: c.Writer,
			body:           bytes.NewBufferString(""),
			status:         0,
		}
		c.Writer = bw

		c.Next()

		finalStatus := bw.status
		if finalStatus == 0 {
			finalStatus = http.StatusOK
		}

		saveCtx, saveCancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 300*time.Millisecond)
		defer saveCancel()

		if finalStatus >= 200 && finalStatus < 400 && json.Valid(bw.body.Bytes()) {
			cached := cachedResponse{
				StatusCode: finalStatus,
				Body:       json.RawMessage(bw.body.Bytes()),
			}
			if data, marshalErr := json.Marshal(cached); marshalErr == nil {
				_ = rd.Set(saveCtx, redisKey, string(data), idempotencyTTL).Err()
				return
			}
		}

		_ = rd.Del(saveCtx, redisKey).Err()
	}
}
