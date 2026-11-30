package access

import (
	"flag"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"gin-layout/internal/domain/health"
	"gin-layout/internal/http/server"
)

var updateGolden = flag.Bool("update", false, "update route golden file")

const routesGoldenPath = "testdata/routes.golden"

// TestRoutesGolden 固定 access 模块的对外路由表。
func TestRoutesGolden(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	root := server.NewGroup(engine)

	NewModule(ModuleConfig{
		User: NewUserHandler(nil),
		Role: NewRoleHandler(nil),
		Menu: NewMenuHandler(nil),
	}).Mount(root)
	health.NewModule(health.NewHandler(nil)).Mount(root)

	var lines []string
	for _, route := range engine.Routes() {
		lines = append(lines, route.Method+" "+route.Path)
	}
	sort.Strings(lines)
	got := strings.Join(lines, "\n") + "\n"

	if *updateGolden {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatalf("create testdata: %v", err)
		}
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
