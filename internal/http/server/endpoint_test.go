package server

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/shared/apperror"
)

func newTestEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestJSONBindsRequestAndWrapsResponse(t *testing.T) {
	engine := newTestEngine()
	engine.POST("/echo", JSON(func(_ *gin.Context, req struct {
		Name string `json:"name"`
	}) (map[string]string, error) {
		return map[string]string{"name": req.Name}, nil
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(`{"name":"alice"}`))
	req.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"alice"`) {
		t.Fatalf("body = %s, want data.name=alice", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":0`) {
		t.Fatalf("body = %s, want unified response envelope", rec.Body.String())
	}
}

func TestJSONMalformedBodyIsMappedToAppError(t *testing.T) {
	engine := newTestEngine()
	var gotErr error
	engine.Use(func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 {
			gotErr = c.Errors.Last().Err
		}
	})
	engine.POST("/echo", JSON(func(_ *gin.Context, _ struct{}) (struct{}, error) {
		return struct{}{}, nil
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(`{`))
	req.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rec, req)

	if !errors.Is(gotErr, apperror.ErrMalformedBody) {
		t.Fatalf("err = %v, want ErrMalformedBody", gotErr)
	}
}

func TestQueryBindsQueryParams(t *testing.T) {
	engine := newTestEngine()
	engine.GET("/list", Query(func(_ *gin.Context, req struct {
		Page int `form:"page"`
	}) (int, error) {
		return req.Page, nil
	}))

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/list?page=3", nil))

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":3`) {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestGroupMountsRoutes(t *testing.T) {
	engine := newTestEngine()
	g := NewGroup(engine)
	v1 := g.Group("/v1")
	v1.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, "pong") })

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/ping", nil))

	if rec.Code != http.StatusOK || rec.Body.String() != "pong" {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
