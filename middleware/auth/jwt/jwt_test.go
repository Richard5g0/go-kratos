package jwt

import (
	"context"
	"testing"

	"github.com/golang-jwt/jwt/v4"
)

func TestJWT(t *testing.T) {
	claims := jwt.MapClaims{}
	ctx := NewContext(context.Background(), claims)
	c, ok := FromContext(ctx)
	if !ok {
		tt.Fatalf("expected true, got %v", ok)
	}
	if c == nil {
			t.Fatalf("expected claims, got nil")
	}
}

func TestJWTClaimsPropagationWithWrappedContext(t *testing.T) {
	claims := &jwt.RegisteredClaims{
		Subject: "user-123",
	}

	// 1. Create context with JWT claims
	ctx := NewContext(context.Background(), claims)

	// 2. Simulate subsequent middleware wrapping the context
	wrappedCtx := context.WithValue(ctx, "other-key", "other-value")

	// 3. Extract claims from the wrapped context
	extractedClaims, ok := FromContext(wrappedCtx)
	if !ok {
		t.Fatal("failed to extract claims from wrapped context")
	}

	if extractedClaims.(*jwt.RegisteredClaims).Subject != claims.Subject {
		t.Errorf("expected subject %s, got %s", claims.Subject, extractedClaims.(*jwt.RegisteredClaims).Subject)
	}
}
