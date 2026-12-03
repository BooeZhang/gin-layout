package jwt

import (
	"testing"

	"gin-layout/config"
)

func TestIssueParseCarriesRoles(t *testing.T) {
	issuer := NewIssuer(config.JWTConfig{
		Secret:         "test-secret",
		AccessExpired:  60,
		RefreshExpired: 120,
	})

	pair, err := issuer.Issue(7, "alice", []string{"ADMIN", "OPERATOR"})
	if err != nil {
		t.Fatalf("issue: %v", err)
	}

	claims, err := issuer.Parse(pair.AccessToken)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != 7 || claims.Subject != "alice" {
		t.Fatalf("claims = %+v", claims)
	}
	if len(claims.Roles) != 2 || claims.Roles[0] != "ADMIN" || claims.Roles[1] != "OPERATOR" {
		t.Fatalf("roles = %v", claims.Roles)
	}
}
