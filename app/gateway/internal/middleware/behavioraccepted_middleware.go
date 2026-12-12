package middleware

import "context"

const (
	requestIDHeader     = "X-Request-ID"
	traceIDHeader       = "X-Trace-ID"
	clientVersionHeader = "X-Client-Version"
)

// behaviorMetadataKey 是行为请求元数据在 ctx 中的私有键。
type behaviorMetadataKey struct{}

// BehaviorRequestMetadata 是网关为行为事件补充的请求侧信息，下游用于去重与风控。
type BehaviorRequestMetadata struct {
	ClientIP      string
	UserAgent     string
	ClientVersion string
	TraceID       string
}

// BehaviorRequestMetadataFromContext 读取中间件写入的元数据；未经过中间件时返回零值。
func BehaviorRequestMetadataFromContext(ctx context.Context) BehaviorRequestMetadata {
	metadata, _ := ctx.Value(behaviorMetadataKey{}).(BehaviorRequestMetadata)
	return metadata
}
