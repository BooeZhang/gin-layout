package router

import (
	"flag"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/domain/health"
	"gin-layout/internal/domain/menu"
	"gin-layout/internal/domain/role"
	"gin-layout/internal/domain/sysuser"
)

var updateGolden = flag.Bool("update", false, "update route golden file")

const routesGoldenPath = "testdata/routes.golden"

// TestRoutesGolden 固定对外路由表，防止重构过程中路径/方法发生非预期变化。
func TestRoutesGolden(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := NewAdminRouter(AdminRouterConfig{
		Health: health.NewHandler(nil),
		User:   sysuser.NewHandler(nil),
		Role:   role.NewHandler(nil),
		Menu:   menu.NewHandler(nil),
	})

	engine := gin.New()
	Mount(engine, r)

	var lines []string
	for _, route := range engine.Routes() {
		lines = append(lines, route.Method+" "+route.Path)
	}
	sort.Strings(lines)
	got := strings.Join(lines, "\n") + "\n"

	if *updateGolden {
		if err := os.WriteFile(routesGoldenPath, []byte(got), 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
		return
	}

	wantBytes, err := os.ReadFile(routesGoldenPath)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	want := strings.Split(strings.TrimRight(string(wantBytes), "\n"), "\n")
	gotLines := strings.Split(strings.TrimRight(got, "\n"), "\n")
	if !reflect.DeepEqual(gotLines, want) {
		t.Fatalf("routes changed:\n got: %v\nwant: %v\nrun with -update to accept", gotLines, want)
	}
}
