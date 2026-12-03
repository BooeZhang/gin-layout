package middleware

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

var defaultRedactKeys = []string{
	"password",
	"oldPassword",
	"newPassword",
	"token",
	"accessToken",
	"refreshToken",
	"authorization",
	"cookie",
	"set-cookie",
	"secret",
	"apiKey",
	"api-key",
}

func redactKeySet(extra []string) map[string]struct{} {
	keys := make(map[string]struct{}, len(defaultRedactKeys)+len(extra))
	for _, key := range defaultRedactKeys {
		keys[strings.ToLower(key)] = struct{}{}
	}
	for _, key := range extra {
		keys[strings.ToLower(key)] = struct{}{}
	}
	return keys
}

func redactValue(v any, keys map[string]struct{}) any {
	switch value := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(value))
		for key, item := range value {
			if _, sensitive := keys[strings.ToLower(key)]; sensitive {
				out[key] = "***"
				continue
			}
			out[key] = redactValue(item, keys)
		}
		return out
	case []any:
		out := make([]any, len(value))
		for i, item := range value {
			out[i] = redactValue(item, keys)
		}
		return out
	default:
		return value
	}
}

func decodeJSON(raw []byte, truncated bool, max int, keys map[string]struct{}) any {
	if len(raw) == 0 {
		return nil
	}
	if truncated {
		return map[string]any{
			"raw":       truncateString(string(raw), max),
			"truncated": true,
		}
	}

	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		return truncateString(string(raw), max)
	}
	return redactValue(value, keys)
}

func redactHeaders(header http.Header, keys map[string]struct{}, max int) map[string]any {
	out := make(map[string]any, len(header))
	for key, values := range header {
		if _, sensitive := keys[strings.ToLower(key)]; sensitive {
			out[key] = "***"
			continue
		}
		out[key] = truncateString(strings.Join(values, ", "), max)
	}
	return out
}

func redactQuery(values url.Values, keys map[string]struct{}, max int) map[string]any {
	out := make(map[string]any, len(values))
	for key, items := range values {
		if _, sensitive := keys[strings.ToLower(key)]; sensitive {
			out[key] = "***"
			continue
		}
		out[key] = truncateString(strings.Join(items, ", "), max)
	}
	return out
}

func truncateString(value string, max int) string {
	if max <= 0 || len(value) <= max {
		return value
	}
	return strings.ToValidUTF8(value[:max], "")
}
