package testutil

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"

	"google.golang.org/grpc/metadata"
)

// SignedRPCContext signs a grpc-go test call independently of the Kitex transport.
// This keeps wire compatibility tests sensitive to changes in the signing format.
func SignedRPCContext(ctx context.Context, secret, method string, at time.Time) context.Context {
	ts := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(ts + "\x00" + method))
	return metadata.AppendToOutgoingContext(ctx, "x-internal-timestamp", ts, "x-internal-signature", hex.EncodeToString(mac.Sum(nil)))
}
