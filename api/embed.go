// Package api 提供内嵌的 OpenAPI 描述。
package api

import _ "embed"

// OpenAPI 是 api/openapi.yaml 的内容，随二进制发布。
//
//go:embed openapi.yaml
var OpenAPI []byte
