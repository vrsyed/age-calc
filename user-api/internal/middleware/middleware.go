package middleware

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// RequestIDHeader is the HTTP header used to propagate/return the request ID.
const RequestIDHeader = "X-Request-Id"

// RequestID injects a unique request ID into each request's context and
// response headers. If the client supplies its own X-Request-Id header,
// that value is preserved, allowing request tracing across services.
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		reqID := c.Get(RequestIDHeader)
		if reqID == "" {
			reqID = uuid.NewString()
		}

		c.Locals("requestId", reqID)
		c.Set(RequestIDHeader, reqID)

		return c.Next()
	}
}

// RequestLogger logs the method, path, status code, request ID and
// duration of every request using the provided zap logger.
func RequestLogger(logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		err := c.Next()

		duration := time.Since(start)
		requestID, _ := c.Locals("requestId").(string)

		logger.Info("request handled",
			zap.String("requestId", requestID),
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Int("status", c.Response().StatusCode()),
			zap.Duration("duration", duration),
		)

		return err
	}
}
