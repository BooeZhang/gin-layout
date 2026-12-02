package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/contract/apperr"
	"gin-layout/internal/contract/auth"
	"gin-layout/internal/contract/transport"
)

type stubAuth struct{}

func (stubAuth) Issue(int64, string) (auth.Pair, error)                 { return auth.Pair{}, nil }
func (stubAuth) Parse(string) (*auth.Claims, error)                     { return nil, auth.ErrTokenInvalid }
func (stubAuth) IsRevoked(context.Context, string) (bool, error)        { return false, nil }
func (stubAuth) Revoke(context.Context, string, int64, time.Time) error { return nil }
func (stubAuth) RevokeCurrent(context.Context) (bool, error)            { return false, nil }

func testEngine() (*gin.Engine, *Group) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(errorMiddleware())
	return engine, NewGroup(engine, stubAuth{}, nil)
}

func TestJSONEndpointWrapsResponse(t *testing.T) {
	engine, root := testEngine()
	root.POST("/echo", transport.JSON(func(_ transport.Context, req struct {
		Name string `json:"name"`
	}) (map[string]string, error) {
		return map[string]string{"name": req.Name}, nil
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(`{"name":"alice"}`))
	req.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":0`) || !strings.Contains(rec.Body.String(), `"alice"`) {
		t.Fatalf("unexpected body: %s", rec.Body.String())
	}
}

func TestMalformedJSONMapsToAppError(t *testing.T) {
	engine, root := testEngine()
	root.POST("/echo", transport.JSON(func(_ transport.Context, _ struct{}) (struct{}, error) {
		return struct{}{}, nil
	}))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(`{`))
	req.Header.Set("Content-Type", "application/json")
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":40001`) {
		t.Fatalf("expected malformed body code, got %s", rec.Body.String())
	}
}

func TestQueryBinding(t *testing.T) {
	engine, root := testEngine()
	root.GET("/list", transport.Query(func(_ transport.Context, req struct {
		Page int `form:"page"`
	}) (int, error) {
		return req.Page, nil
	}))

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/list?page=3", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"data":3`) {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestAuthOptionRejectsMissingToken(t *testing.T) {
	engine, root := testEngine()
	root.GET("/private", transport.Query(func(_ transport.Context, _ struct{}) (struct{}, error) {
		return struct{}{}, nil
	}), transport.Auth())

	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/private", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestDecodeError(t *testing.T) {
	got := decodeError(apperr.New(40499, "missing"))
	if got.HTTPStatus != http.StatusNotFound || got.Code != 40499 {
		t.Fatalf("unexpected descriptor: %+v", got)
	}
	wrapped := errors.New("outer")
	if got := decodeError(wrapped); got.Code != 50001 {
		t.Fatalf("unknown errors must map to 50001, got %+v", got)
	}
}
