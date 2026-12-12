package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/ut"

	"esx/pkg/errx"
	"esx/pkg/jwtx"
)

func TestAuthentication(t *testing.T) {
	config := jwtx.JwtConfig{
		AccessSecret: "access-secret", AccessExpire: 60,
		RefreshSecret: "refresh-secret", RefreshExpire: 60,
	}
	access, err := jwtx.GenerateToken(42, "alice", config)
	if err != nil {
		t.Fatal(err)
	}
	refresh, err := jwtx.GenerateRefreshToken(42, "alice", config)
	if err != nil {
		t.Fatal(err)
	}
	expiredConfig := config
	expiredConfig.AccessExpire = -1
	expired, err := jwtx.GenerateToken(42, "alice", expiredConfig)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, header, required, optional string
	}{
		{"missing", "", AuthStateInvalid, AuthStateAnonymous},
		{"access", "Bearer " + access, AuthStateAuthenticated, AuthStateAuthenticated},
		{"lowercase", "bearer " + access, AuthStateAuthenticated, AuthStateInvalid},
		{"scheme", "Token " + access, AuthStateInvalid, AuthStateInvalid},
		{"invalid", "Bearer not-a-token", AuthStateInvalid, AuthStateInvalid},
		{"refresh", "Bearer " + refresh, AuthStateInvalid, AuthStateInvalid},
		{"expired", "Bearer " + expired, AuthStateExpired, AuthStateExpired},
	} {
		for _, route := range []struct {
			name         string
			authenticate app.HandlerFunc
			state        string
			reject       bool
		}{
			{"protected", RequiredAuth(config), tc.required, tc.required != AuthStateAuthenticated},
			{"public", OptionalAuth(config), tc.optional, false},
		} {
			t.Run(route.name+"/"+tc.name, func(t *testing.T) {
				handler := func(ctx context.Context, c *app.RequestContext) {
					id, ok := jwtx.GetOptionalUserIdFromContext(ctx)
					if route.reject || ok != (route.state == AuthStateAuthenticated) || (ok && id != 42) {
						t.Fatalf("unexpected downstream call with id=%d authenticated=%v", id, ok)
					}
					c.Status(http.StatusNoContent)
				}
				resp := performHertz(route.authenticate, handler, http.MethodGet, "/posts",
					ut.Header{Key: "Authorization", Value: tc.header}).Result()
				if got := string(resp.Header.Peek(AuthStateHeader)); got != route.state {
					t.Fatalf("auth state=%q, want %q", got, route.state)
				}
				if route.reject {
					var body struct {
						Code int `json:"code"`
					}
					if resp.StatusCode() != http.StatusUnauthorized || json.Unmarshal(resp.Body(), &body) != nil || body.Code != errx.LoginRequired {
						t.Fatalf("status=%d body=%s", resp.StatusCode(), resp.Body())
					}
				} else if resp.StatusCode() != http.StatusNoContent {
					t.Fatalf("handler did not complete, status=%d", resp.StatusCode())
				}
			})
		}
	}
}
