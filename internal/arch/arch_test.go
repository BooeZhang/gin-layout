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

// TestDependencyDirection 用 go list 的输出守住垂直切片的依赖边界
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
	case from == prefix+"modules":
		// 业务侧模块清单只做 import 汇总，不得依赖 bootstrap 或 platform。
		if isInternal(to) && !strings.HasPrefix(to, prefix+"kernel/") && !strings.HasPrefix(to, prefix+"modules/") {
			t.Errorf("%s (module catalog) must not import %s", from, to)
		}
	case strings.HasPrefix(from, prefix+"modules/"):
		// 业务模块之间可以直接协作；Go 编译器负责拒绝循环依赖。
		if strings.HasPrefix(to, prefix+"bootstrap") {
			t.Errorf("%s (module) must not import %s", from, to)
		}
	case strings.HasPrefix(from, prefix+"bootstrap"):
		// 组合根允许 import 所有模块、平台与契约。
	case strings.HasPrefix(from, "gin-layout/cmd/"):
		// 入口允许 import bootstrap。
	default:
		// internal/arch 等测试包不做限制。
	}
}

func isInternal(path string) bool {
	return strings.HasPrefix(path, "gin-layout/internal/")
}
