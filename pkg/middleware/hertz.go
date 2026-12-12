package middleware

import (
	"context"
	"errors"
	"esx/pkg/errx"
	"esx/pkg/httpx"
	"esx/pkg/jwtx"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/cloudwego/hertz/pkg/app"
)

const (
	AuthStateHeader        = "X-Auth-State"
	AuthStateAnonymous     = "anonymous"
	AuthStateAuthenticated = "authenticated"
	AuthStateExpired       = "expired"
	AuthStateInvalid       = "invalid"
)

// RequiredAuth 在认证失败时中止请求，不记录可能包含凭证的请求内容。
func RequiredAuth(config jwtx.JwtConfig) app.HandlerFunc {
	return authenticate(config, true)
}

// OptionalAuth 允许匿名访问，响应头仍区分未提供、无效和过期的令牌。
func OptionalAuth(config jwtx.JwtConfig) app.HandlerFunc {
	return authenticate(config, false)
}

func authenticate(config jwtx.JwtConfig, required bool) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		claims, state := readIdentity(string(c.GetHeader("Authorization")), config, required)
		c.Header(AuthStateHeader, state)
		if required && claims == nil {
			httpx.ErrorCtx(ctx, c, errx.NewWithCode(errx.LoginRequired))
			c.Abort()
			return
		}
		c.Next(jwtx.WithClaimsContext(ctx, claims))
	}
}

// 保护路由兼容大小写和多余空格。可选认证沿用精确的 Bearer 前缀。
func readIdentity(header string, config jwtx.JwtConfig, required bool) (*jwtx.Claims, string) {
	var token string
	if required {
		parts := strings.Fields(header)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return nil, AuthStateInvalid
		}
		token = parts[1]
	} else {
		if header == "" {
			return nil, AuthStateAnonymous
		}
		var ok bool
		token, ok = strings.CutPrefix(header, "Bearer ")
		if !ok {
			return nil, AuthStateInvalid
		}
	}
	claims, err := jwtx.ParseToken(token, config)
	if errors.Is(err, jwtx.ErrTokenExpired) {
		return nil, AuthStateExpired
	}
	if err != nil {
		return nil, AuthStateInvalid
	}
	return claims, AuthStateAuthenticated
}

// HertzCORS 为白名单来源（或未启用凭证时的通配）回写 CORS 头，并直接应答预检请求。
func HertzCORS(config CORSConfig) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		origin := string(c.GetHeader("Origin"))
		if origin == "" {
			c.Next(ctx)
			return
		}
		c.Header("Vary", "Origin")
		if slices.Contains(config.AllowOrigins, origin) {
			c.Header("Access-Control-Allow-Origin", origin)
		} else if !config.AllowCredentials && len(config.AllowOrigins) == 1 && config.AllowOrigins[0] == "*" {
			c.Header("Access-Control-Allow-Origin", "*")
		}
		c.Header("Access-Control-Allow-Methods", strings.Join(config.AllowMethods, ", "))
		c.Header("Access-Control-Allow-Headers", strings.Join(config.AllowHeaders, ", "))
		if len(config.ExposeHeaders) > 0 {
			c.Header("Access-Control-Expose-Headers", strings.Join(config.ExposeHeaders, ", "))
		}
		if config.AllowCredentials {
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		if config.MaxAge > 0 {
			c.Header("Access-Control-Max-Age", strconv.Itoa(config.MaxAge))
		}
		if string(c.Method()) == http.MethodOptions {
			c.Status(http.StatusNoContent)
			c.Abort()
			return
		}
		c.Next(ctx)
	}
}
