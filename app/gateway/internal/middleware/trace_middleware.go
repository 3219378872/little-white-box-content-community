package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
)

// clientIPKey 是客户端 IP 在 ctx 中的私有键。
type clientIPKey struct{}

// ClientIPFromContext 返回中间件提取的客户端 IP；未经过 Trace
// 的上下文返回空串。来源优先级与行为链路一致：X-Forwarded-For 首跳 →
// X-Real-IP → RemoteAddr（生产由 nginx 覆写可信头）。
func ClientIPFromContext(ctx context.Context) string {
	ip, _ := ctx.Value(clientIPKey{}).(string)
	return ip
}

// randomID 生成请求或追踪 ID，随机源失败时返回对应的固定值。
func randomID(fallback string) string {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return fallback
	}
	return hex.EncodeToString(id[:])
}
