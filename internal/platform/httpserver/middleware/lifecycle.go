package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"gin-layout/config"
	"gin-layout/internal/kernel/reqctx"
	"gin-layout/internal/platform/httpserver/response"
	"gin-layout/internal/platform/log"
)

const (
	requestEvent  = "http_request"
	maxStackBytes = 32 * 1024
)

// RequestLifecycle 统一处理 request id、panic、错误响应和单条请求日志
func RequestLifecycle(cfg config.RequestLogConfig) gin.HandlerFunc {
	cfg = normalizeRequestLogConfig(cfg)
	redactKeys := redactKeySet(cfg.RedactKeys)

	return func(c *gin.Context) {
		start := time.Now()

		// requestID 处理
		id := c.GetHeader(reqctx.RequestIDHeader)
		if id == "" {
			id = newRequestID()
		}

		c.Header(reqctx.RequestIDHeader, id)
		c.Request = c.Request.WithContext(reqctx.WithRequestID(c.Request.Context(), id))

		logEnabled := cfg.IsEnabled() && !excludedPath(c.Request.URL.Path, cfg.ExcludePaths)
		var reqBody *limitedBuffer
		var recorder *responseRecorder

		if logEnabled {
			recorder = newResponseRecorder(c.Writer, cfg.MaxBodyBytes)
			c.Writer = recorder

			if cfg.BodyMode != config.RequestBodyModeOff && shouldCaptureRequestBody(c.Request) {
				reqBody = newLimitedBuffer(cfg.MaxBodyBytes)
				c.Request.Body = io.NopCloser(io.TeeReader(c.Request.Body, reqBody))
			}
		}

		defer func() {
			var panicValue any
			var stack []byte

			if r := recover(); r != nil {
				panicValue = r
				stack = debug.Stack()
				err := fmt.Errorf("panic recovered: %v", r)
				_ = c.Error(err)

				if !c.Writer.Written() {
					response.WriteError(c, err)
				}

				c.Abort()
			}

			if len(c.Errors) > 0 && !c.Writer.Written() {
				response.WriteError(c, c.Errors.Last().Err)
				c.Abort()
			}

			if logEnabled {
				drainRequestBody(c, reqBody, cfg.MaxBodyBytes)
				writeRequestLog(c, cfg, redactKeys, start, reqBody, recorder, panicValue, stack)
			}
		}()

		c.Next()
	}
}

func normalizeRequestLogConfig(cfg config.RequestLogConfig) config.RequestLogConfig {
	if cfg.BodyMode == "" {
		cfg.BodyMode = config.RequestBodyModeAlways
	}

	if cfg.MaxBodyBytes <= 0 {
		cfg.MaxBodyBytes = 32 * 1024
	}

	if cfg.MaxHeaderBytes <= 0 {
		cfg.MaxHeaderBytes = 8 * 1024
	}

	return cfg
}

func writeRequestLog(
	c *gin.Context,
	cfg config.RequestLogConfig,
	redactKeys map[string]struct{},
	start time.Time,
	reqBody *limitedBuffer,
	recorder *responseRecorder,
	panicValue any,
	stack []byte,
) {
	status := c.Writer.Status()
	route := c.FullPath()
	if route == "" {
		route = c.Request.URL.Path
	}

	evt := log.Ctx(c.Request.Context()).Info()
	if status >= http.StatusInternalServerError {
		evt = log.Ctx(c.Request.Context()).Error()
	} else if status >= http.StatusBadRequest {
		evt = log.Ctx(c.Request.Context()).Warn()
	}

	requestFields := map[string]any{
		"query":          redactQuery(c.Request.URL.Query(), redactKeys, cfg.MaxHeaderBytes),
		"headers":        redactHeaders(c.Request.Header, redactKeys, cfg.MaxHeaderBytes),
		"client_ip":      c.ClientIP(),
		"user_agent":     c.Request.UserAgent(),
		"content_type":   c.ContentType(),
		"content_length": c.Request.ContentLength,
	}

	responseFields := map[string]any{
		"headers":      redactHeaders(c.Writer.Header(), redactKeys, cfg.MaxHeaderBytes),
		"content_type": c.Writer.Header().Get("Content-Type"),
		"bytes":        c.Writer.Size(),
	}

	if reqBody != nil {
		requestFields["truncated"] = reqBody.Truncated()
		requestFields["bytes_read"] = reqBody.Total()
	}

	if recorder != nil {
		responseFields["truncated"] = recorder.body.Truncated()
	}

	if allowBody(cfg.BodyMode, status) {
		if reqBody != nil {
			requestFields["body"] = decodeCapturedBody(reqBody, c.ContentType(), cfg.MaxBodyBytes, redactKeys)
		}

		if recorder != nil && isTextContentType(responseFields["content_type"].(string)) {
			responseFields["body"] = decodeCapturedBody(recorder.body, responseFields["content_type"].(string), cfg.MaxBodyBytes, redactKeys)
		}
	}

	evt.Str("event", requestEvent).
		Str("method", c.Request.Method).
		Str("route", route).
		Str("path", c.Request.URL.Path).
		Int("status", status).
		Float64("duration_ms", float64(time.Since(start).Microseconds())/1000.0).
		Time("started_at", start).
		Interface("request", requestFields).
		Interface("response", responseFields)

	if user, ok := reqctx.User(c.Request.Context()); ok {
		evt = evt.Interface("user", map[string]any{
			"id":      user.UserID,
			"account": user.Account,
			"roles":   user.Roles,
		})
	}

	if len(c.Errors) > 0 {
		err := c.Errors.Last().Err
		descriptor := response.DecodeError(err)
		evt = evt.Interface("error", map[string]any{
			"code":        descriptor.Code,
			"message":     descriptor.Message,
			"http_status": descriptor.HTTPStatus,
			"detail":      truncateString(err.Error(), cfg.MaxHeaderBytes),
		})
	}

	if panicValue != nil {
		evt = evt.Interface("panic", map[string]any{
			"value": fmt.Sprint(panicValue),
			"stack": truncateString(string(stack), maxStackBytes),
		})
	}

	evt.Msg("http request")
}

func allowBody(mode string, status int) bool {
	switch mode {
	case config.RequestBodyModeOff:
		return false
	case config.RequestBodyModeErrors:
		return status >= http.StatusBadRequest
	default:
		return true
	}
}

func decodeCapturedBody(buf *limitedBuffer, contentType string, max int, keys map[string]struct{}) any {
	if buf == nil || buf.Total() == 0 {
		return nil
	}

	mediaType, _, _ := mime.ParseMediaType(contentType)
	if buf.Truncated() {
		return map[string]any{
			"raw":       truncateString(buf.String(), max),
			"truncated": true,
			"size":      buf.Total(),
		}
	}

	switch {
	case isJSONMediaType(mediaType):
		return decodeJSON(buf.Bytes(), false, max, keys)
	case mediaType == "application/x-www-form-urlencoded":
		values, err := url.ParseQuery(buf.String())
		if err != nil {
			return truncateString(buf.String(), max)
		}
		return redactQuery(values, keys, max)
	default:
		return truncateString(buf.String(), max)
	}
}

func isJSONMediaType(mediaType string) bool {
	return mediaType == "application/json" || strings.HasSuffix(mediaType, "+json")
}

func isTextContentType(contentType string) bool {
	mediaType, _, _ := mime.ParseMediaType(contentType)

	return strings.HasPrefix(mediaType, "text/") ||
		isJSONMediaType(mediaType) ||
		mediaType == "application/xml" ||
		strings.HasSuffix(mediaType, "+xml")
}

func shouldCaptureRequestBody(r *http.Request) bool {
	if r.Body == nil || r.ContentLength == 0 {
		return false
	}

	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))

	return isJSONMediaType(mediaType) || mediaType == "application/x-www-form-urlencoded"
}

func drainRequestBody(c *gin.Context, buf *limitedBuffer, max int) {
	if buf == nil || c.Request.Body == nil {
		return
	}

	if c.Request.ContentLength < 0 || c.Request.ContentLength > int64(max) {
		return
	}

	_, _ = io.Copy(buf, c.Request.Body)
}

func excludedPath(path string, paths []string) bool {
	for _, item := range paths {
		if item == path || strings.HasPrefix(path, strings.TrimSuffix(item, "*")) {
			return true
		}
	}

	return false
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}

	return hex.EncodeToString(b[:])
}
