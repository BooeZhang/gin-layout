package arch

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type listedPackage struct {
	ImportPath string
	Imports    []string
}

// TestDependencyDirection 用 go list 的输出守住模块化脚手架的依赖边界。
func TestDependencyDirection(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	cmd := exec.Command("go", "list", "-json", "./...")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}

	dec := json.NewDecoder(strings.NewReader(string(out)))
	for dec.More() {
		var pkg listedPackage
		if err := dec.Decode(&pkg); err != nil {
			t.Fatalf("decode go list output: %v", err)
		}
		for _, imp := range pkg.Imports {
			if !strings.HasPrefix(imp, "gin-layout/") {
				continue
			}
			assertAllowed(t, pkg.ImportPath, imp)
		}
	}
}

func assertAllowed(t *testing.T, from, to string) {
	t.Helper()
	const prefix = "gin-layout/internal/"

	switch {
	case from == "gin-layout/config":
		t.Errorf("config must not import internal packages, imports %s", to)
	case strings.HasPrefix(from, prefix+"kernel/"):
		if isInternal(to) && !strings.HasPrefix(to, prefix+"kernel/") {
			t.Errorf("%s (kernel) must only import kernel, imports %s", from, to)
		}
	case strings.HasPrefix(from, prefix+"platform/"):
		if isInternal(to) && !strings.HasPrefix(to, prefix+"kernel/") && !strings.HasPrefix(to, prefix+"platform/") {
			t.Errorf("%s (platform) must not import %s", from, to)
		}
	case from == "gin-layout/internal/domain":
		// 注册表允许聚合全部业务模块。
	case strings.HasPrefix(from, prefix+"domain/"):
		if strings.HasPrefix(to, prefix+"platform/") || strings.HasPrefix(to, prefix+"transport/") || strings.HasPrefix(to, prefix+"bootstrap") {
			t.Errorf("%s (domain) must not import %s", from, to)
		}
	case strings.HasPrefix(from, prefix+"transport/"):
		if strings.HasPrefix(to, prefix+"bootstrap") {
			t.Errorf("%s (transport) must not import %s", from, to)
		}
	case strings.HasPrefix(from, prefix+"bootstrap"):
		// 组合根允许 import 所有业务与框架包。
	case strings.HasPrefix(from, "gin-layout/cmd/"):
		// 入口允许 import bootstrap/domain/platform。
	default:
		// internal/arch 等测试包不做限制。
	}
}

func isInternal(path string) bool {
	return strings.HasPrefix(path, "gin-layout/internal/")
}

// TestDomainDoesNotImportGin 防止业务层重新绑定到具体 Web 框架。
func TestDomainDoesNotImportGin(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	cmd := exec.Command("go", "list", "-json", "./internal/domain/...")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list domain: %v", err)
	}
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for dec.More() {
		var pkg listedPackage
		if err := dec.Decode(&pkg); err != nil {
			t.Fatalf("decode: %v", err)
		}
		for _, imp := range pkg.Imports {
			if imp == "github.com/gin-gonic/gin" {
				t.Errorf("%s imports gin; move the handler to internal/transport/http", pkg.ImportPath)
			}
		}
	}
}
