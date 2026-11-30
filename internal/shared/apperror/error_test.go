package apperror

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorCarriesBusinessMetadata(t *testing.T) {
	err := New(40401, "用户不存在")

	if got := err.Code(); got != 40401 {
		t.Fatalf("Code() = %d, want %d", got, 40401)
	}
	if got := err.Status(); got != 404 {
		t.Fatalf("Status() = %d, want %d", got, 404)
	}
	if got := err.Message(); got != "用户不存在" {
		t.Fatalf("Message() = %q, want %q", got, "用户不存在")
	}
	if got := err.Error(); got != "用户不存在" {
		t.Fatalf("Error() = %q, want %q", got, "用户不存在")
	}
}

func TestStatusIsDerivedFromCode(t *testing.T) {
	cases := []struct {
		code   int
		status int
	}{
		{40001, 400},
		{40107, 401},
		{40301, 403},
		{40402, 404},
		{40905, 409},
		{42212, 422},
		{50001, 500},
	}

	for _, tc := range cases {
		if got := New(tc.code, "x").Status(); got != tc.status {
			t.Errorf("New(%d).Status() = %d, want %d", tc.code, got, tc.status)
		}
	}
}

func TestErrorRemainsIdentifiableWhenWrapped(t *testing.T) {
	target := New(40901, "账号已存在")
	err := fmt.Errorf("create user: %w", target)

	if !errors.Is(err, target) {
		t.Fatal("wrapped error is not identifiable with errors.Is")
	}

	var got *Error
	if !errors.As(err, &got) {
		t.Fatal("wrapped error is not identifiable with errors.As")
	}
	if got != target {
		t.Fatal("errors.As returned a different error value")
	}
}
