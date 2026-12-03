package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"gin-layout/config"
	"gin-layout/internal/kernel/apperr"
	"gin-layout/internal/platform/log"
)

func boolPtr(v bool) *bool { return &v }

func setupLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	if err := log.Init(config.LogConfig{Level: "info", Format: "json"}); err != nil {
		t.Fatalf("init log: %v", err)
	}
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stdout) })
	return &buf
}

func logEntries(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	entries := make([]map[string]any, 0, len(lines))
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("decode log %q: %v", line, err)
		}
		entries = append(entries, entry)
	}
	return entries
}

func lifecycleConfig() config.RequestLogConfig {
	return config.RequestLogConfig{
		Enabled:        boolPtr(true),
		BodyMode:       config.RequestBodyModeAlways,
		MaxBodyBytes:   1024,
		MaxHeaderBytes: 1024,
		RedactKeys:     []string{"password"},
	}
}

func TestRequestLifecycleLogsRedactedRequestAndResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	buf := setupLog(t)

	r := gin.New()
	r.Use(RequestLifecycle(lifecycleConfig()))
	r.POST("/login", func(c *gin.Context) {
		var req map[string]any
		if err := c.ShouldBindJSON(&req); err != nil {
			_ = c.Error(err)
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"code":    0,
			"message": "ok",
			"data":    gin.H{"accessToken": "secret-token"},
		})
	})

	req := httptest.NewRequest(http.MethodPost, "/login?token=query-secret", strings.NewReader(`{"account":"alice","password":"secret"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer header-secret")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	entries := logEntries(t, buf)
	if len(entries) != 1 {
		t.Fatalf("logs = %d, want 1", len(entries))
	}
	entry := entries[0]
	if entry["event"] != "http_request" || entry["status"].(float64) != 200 {
		t.Fatalf("entry = %v", entry)
	}

	request := entry["request"].(map[string]any)
	if _, ok := request["method"]; ok {
		t.Fatalf("request.method should not duplicate top-level method: %v", request)
	}
	if _, ok := request["route"]; ok {
		t.Fatalf("request.route should not duplicate top-level route: %v", request)
	}
	if _, ok := request["path"]; ok {
		t.Fatalf("request.path should not duplicate top-level path: %v", request)
	}
	body := request["body"].(map[string]any)
	if body["password"] != "***" || body["account"] != "alice" {
		t.Fatalf("request body = %v", body)
	}
	query := request["query"].(map[string]any)
	if query["token"] != "***" {
		t.Fatalf("query = %v", query)
	}
	headers := request["headers"].(map[string]any)
	if headers["Authorization"] != "***" {
		t.Fatalf("headers = %v", headers)
	}

	responseFields := entry["response"].(map[string]any)
	responseBody := responseFields["body"].(map[string]any)
	data := responseBody["data"].(map[string]any)
	if data["accessToken"] != "***" {
		t.Fatalf("response body = %v", responseBody)
	}
}

func TestRequestLifecycleLogsOneErrorEvent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	buf := setupLog(t)

	r := gin.New()
	r.Use(RequestLifecycle(lifecycleConfig()))
	r.GET("/missing", func(c *gin.Context) {
		_ = c.Error(apperr.New(40401, "用户不存在"))
		c.Abort()
	})

	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	entries := logEntries(t, buf)
	if len(entries) != 1 {
		t.Fatalf("logs = %d, want 1", len(entries))
	}
	entry := entries[0]
	if entry["status"].(float64) != 404 {
		t.Fatalf("status = %v", entry["status"])
	}
	errFields := entry["error"].(map[string]any)
	if errFields["code"].(float64) != 40401 {
		t.Fatalf("error = %v", errFields)
	}
}

func TestRequestLifecycleLogsPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	buf := setupLog(t)

	r := gin.New()
	r.Use(RequestLifecycle(lifecycleConfig()))
	r.GET("/panic", func(c *gin.Context) { panic("boom") })

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	entries := logEntries(t, buf)
	if len(entries) != 1 {
		t.Fatalf("logs = %d, want 1", len(entries))
	}
	entry := entries[0]
	if entry["status"].(float64) != 500 {
		t.Fatalf("status = %v", entry["status"])
	}
	panicFields := entry["panic"].(map[string]any)
	if panicFields["value"] != "boom" || panicFields["stack"] == "" {
		t.Fatalf("panic = %v", panicFields)
	}
}
