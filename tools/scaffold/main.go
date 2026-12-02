// Command scaffold 从 _template 生成业务模块, 并把 Definition 注册到 bootstrap/registry.go。
//
// 生成内容:
//   - internal/domain/<pkg>            领域层: model/repo/service/migrations
//   - internal/transport/http/<pkg>   HTTP 适配层: handler/dto/module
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

	domainTemplate := filepath.Join(root, "internal", "domain", "_template")
	domainTarget := filepath.Join(root, "internal", "domain", pkg)
	httpTemplate := filepath.Join(root, "internal", "transport", "http", "_template")
	httpTarget := filepath.Join(root, "internal", "transport", "http", pkg)

	if _, err := os.Stat(domainTarget); err == nil {
		fatalf("module directory already exists: %s", domainTarget)
	}

	title := camel(pkg)
	if err := copyTemplate(domainTemplate, domainTarget, pkg, title); err != nil {
		fatalf("copy domain template: %v", err)
	}
	if err := copyTemplate(httpTemplate, httpTarget, pkg, title); err != nil {
		fatalf("copy transport template: %v", err)
	}
	if err := register(root, pkg); err != nil {
		fatalf("register module: %v", err)
	}

	fmt.Printf("created internal/domain/%s and internal/transport/http/%s (package %s, type %s)\n", pkg, pkg, pkg, title)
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
			text = strings.ReplaceAll(text, "domainexample", "domain"+pkg)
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
	path := filepath.Join(root, "internal", "bootstrap", "registry.go")
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	text := string(content)

	importLine := fmt.Sprintf("\t\"gin-layout/internal/transport/http/%s\"\n", pkg)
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
