package handler

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/stretchr/testify/require"

	"esx/pkg/errx"
	"esx/pkg/httptestx"
)

func TestUploadLimitsAndCleanup(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	for _, tc := range []struct {
		name        string
		size, limit int
		code        int
	}{
		{"empty", 0, 16, errx.ParamError},
		{"below limit", 15, 16, 0},
		{"at limit excluding form overhead", 16, 16, 0},
		{"file too large", 17, 16, errx.FileTooLarge},
		{"raw stream too large", 2 << 20, 16, errx.FileTooLarge},
		{"spooled file too large", 2 << 20, (2 << 20) - 1, errx.FileTooLarge},
		{"upstream failure after spooling", 2 << 20, 2 << 20, errx.UploadFailed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			part, err := writer.CreateFormFile("file", "x.wav")
			require.NoError(t, err)
			_, err = part.Write(make([]byte, tc.size))
			require.NoError(t, err)
			require.NoError(t, writer.WriteField("idempotencyKey", "stable"))
			require.NoError(t, writer.Close())
			req := httptest.NewRequest("POST", "/", &body)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			rec := httptest.NewRecorder()
			called := false
			h := multipartHandler(int64(tc.limit), func(_ context.Context, _ *app.RequestContext, u upload) (any, error) {
				called = true
				require.Equal(t, int64(tc.size), u.header.Size)
				require.Equal(t, "stable", u.key)
				if tc.code == errx.UploadFailed {
					return nil, errx.NewWithCode(errx.UploadFailed)
				}
				return struct{}{}, nil
			})
			httptestx.Adapt(h)(rec, req)
			require.Equal(t, tc.size > 0 && tc.size <= tc.limit, called)
			if tc.code != 0 {
				require.Equal(t, tc.code, extractBizCode(t, rec.Body.Bytes()))
			} else {
				require.Equal(t, 200, rec.Code)
			}
			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			require.Empty(t, entries)
		})
	}
}
