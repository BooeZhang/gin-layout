// Command scaffold 从 _template 生成单包垂直切片模块, 并把 Definition 注册到 internal/modules/registry.go。
//
// 生成内容:
//   - internal/modules/<pkg>  模型、仓储、服务、DTO、HTTP 适配、路由与迁移
//   - internal/modules/registry.go  业务侧模块清单 (框架层不改动)
//
// 用法: go run ./tools/scaffold -name orders
package main

import (
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func main() {
	name := flag.String("name", "", "module name, e.g. orders")
	flag.Parse()

	raw := *name
	if raw == "" && flag.NArg() > 0 {
		raw = flag.Arg(0)
	}
	pkg := normalize(raw)
	if pkg == "" {
		fatalf("usage: go run ./tools/scaffold -name orders")
	}

	root, err := os.Getwd()
	if err != nil {
		fatalf("get cwd: %v", err)
	}

	template := filepath.Join(root, "tools", "scaffold", "_template")
	target := filepath.Join(root, "internal", "modules", pkg)
	if _, err := os.Stat(target); err == nil {
		fatalf("module directory already exists: %s", target)
	}

	title := camel(pkg)
	if err := copyTemplate(template, target, pkg, title); err != nil {
		fatalf("copy module template: %v", err)
	}
	if err := register(root, pkg); err != nil {
		fatalf("register module: %v", err)
	}

	fmt.Printf("created internal/modules/%s (package %s, type %s)\n", pkg, pkg, title)
	fmt.Println("next: go build ./... && go test ./...")
}

func normalize(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func camel(pkg string) string {
	parts := strings.Split(pkg, "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, "")
}

func copyTemplate(src, dst, pkg, title string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.HasSuffix(path, ".go") {
			text := strings.ReplaceAll(string(data), "package example", "package "+pkg)
			text = strings.ReplaceAll(text, "example", pkg)
			text = strings.ReplaceAll(text, "Example", title)
			formatted, err := format.Source([]byte(text))
			if err != nil {
				return fmt.Errorf("format %s: %w", target, err)
			}
			data = formatted
		}
		return os.WriteFile(target, data, 0o644)
	})
}

func register(root, pkg string) error {
	path := filepath.Join(root, "internal", "modules", "registry.go")
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text := string(content)

	importLine := fmt.Sprintf("\t\"gin-layout/internal/modules/%s\"\n", pkg)
	if !strings.Contains(text, importLine) {
		const marker = "\t// scaffold:imports"
		if !strings.Contains(text, marker) {
			return fmt.Errorf("registry.go is missing %q marker", marker)
		}
		text = strings.Replace(text, marker, importLine+marker, 1)
	}

	definitionLine := fmt.Sprintf("\t%s.Definition,\n", pkg)
	if !strings.Contains(text, definitionLine) {
		const marker = "\t// scaffold:insert"
		if !strings.Contains(text, marker) {
			return fmt.Errorf("registry.go is missing %q marker", marker)
		}
		text = strings.Replace(text, marker, definitionLine+marker, 1)
	}

	formatted, err := format.Source([]byte(text))
	if err != nil {
		return err
	}
	return os.WriteFile(path, formatted, 0o644)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
