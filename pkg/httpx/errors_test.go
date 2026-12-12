package httpx_test

import (
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"esx/pkg/errx"
	"esx/pkg/httpx"
)

// HTTP and SSE must publish the same business code without leaking causes.
func TestMapErrorPublicEnvelope(t *testing.T) {
	for _, tc := range []struct {
		code   int
		status int
	}{
		{errx.PasswordError, http.StatusUnauthorized},
		{errx.VerifyCodeError, http.StatusBadRequest},
		{errx.VerifyCodeExpired, http.StatusBadRequest},
		{errx.SearchEmpty, http.StatusBadRequest},
		{errx.SearchTimeout, http.StatusGatewayTimeout},
		{errx.LoginRequired, http.StatusUnauthorized},
		{errx.IdempotencyConflict, http.StatusConflict},
		{errx.ContentNotFound, http.StatusNotFound},
	} {
		cause := errx.NewWithCode(tc.code)
		for _, err := range []error{cause, fmt.Errorf("redis: %w", cause)} {
			status, body := httpx.MapError(err)
			require.Equal(t, tc.status, status, "code %d", tc.code)
			require.Equal(t, map[string]any{"code": tc.code, "message": errx.GetMsg(tc.code)}, body)
		}
	}
	status, body := httpx.MapError(io.ErrUnexpectedEOF)
	require.Equal(t, http.StatusBadRequest, status)
	require.Equal(t, map[string]any{"code": errx.ParamError, "message": errx.GetMsg(errx.ParamError)}, body)

	status, body = httpx.MapError(fmt.Errorf("upstream: %w", io.ErrClosedPipe))
	require.Equal(t, http.StatusInternalServerError, status)
	require.Equal(t, map[string]any{"code": errx.SystemError, "message": errx.GetMsg(errx.SystemError)}, body)
}
