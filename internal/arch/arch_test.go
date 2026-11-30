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

// TestDependencyDirection 用 go list 的输出守住模块化单体的硬边界。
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

	switch {
	case strings.HasPrefix(from, "gin-layout/internal/shared/"):
		if isInternal(to) && !strings.HasPrefix(to, "gin-layout/internal/shared/") {
			t.Errorf("%s must not import outside shared, but imports %s", from, to)
		}
	case strings.HasPrefix(from, "gin-layout/internal/infra/"):
		if isInternal(to) && !strings.HasPrefix(to, "gin-layout/internal/shared/") &&
			!strings.HasPrefix(to, "gin-layout/internal/infra") {
			t.Errorf("%s (infra) may only import shared/infra, but imports %s", from, to)
		}
	case strings.HasPrefix(from, "gin-layout/internal/http/"):
		if from == "gin-layout/internal/http/router" {
			return // 组装层允许 import domain
		}
		if isInternal(to) && strings.HasPrefix(to, "gin-layout/internal/domain/") {
			t.Errorf("%s (http) must not import domain, but imports %s", from, to)
		}
	case strings.HasPrefix(from, "gin-layout/internal/domain/"):
		if strings.HasPrefix(to, "gin-layout/internal/bootstrap") ||
			strings.HasPrefix(to, "gin-layout/internal/http/router") {
			t.Errorf("%s (domain) must not import assembly packages, but imports %s", from, to)
		}
		if other, ok := otherDomain(from, to); ok {
			if !strings.HasSuffix(other, "/api") {
				t.Errorf("%s may only import another domain's api package, but imports %s", from, to)
			}
		}
	}
}

func isInternal(path string) bool {
	return strings.HasPrefix(path, "gin-layout/internal/")
}

// otherDomain 判断 from 是否在 import 另一个 domain 包。
func otherDomain(from, to string) (string, bool) {
	const prefix = "gin-layout/internal/domain/"
	if !strings.HasPrefix(to, prefix) {
		return "", false
	}
	fromDomain, ok := domainSegment(from)
	if !ok {
		return "", false
	}
	toDomain, ok := domainSegment(to)
	if !ok || toDomain == fromDomain {
		return "", false
	}
	return toDomain, true
}

func domainSegment(path string) (string, bool) {
	const prefix = "gin-layout/internal/domain/"
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}
	rest := strings.TrimPrefix(path, prefix)
	if rest == "" {
		return "", false
	}
	return strings.SplitN(rest, "/", 2)[0], true
}
