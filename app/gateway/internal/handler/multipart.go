package handler

import (
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"

	"github.com/cloudwego/hertz/pkg/app"

	"esx/pkg/errx"
)

const formOverhead = 1 << 20

// Hertz owns the stream. Bound it while parsing, allowing room for headers
// and fields in addition to the file. ReadForm cleans up on parse failure.
func readForm(c *app.RequestContext, limit int64) (*multipart.Form, error) {
	kind, params, err := mime.ParseMediaType(string(c.Request.Header.ContentType()))
	if err != nil || kind != "multipart/form-data" || params["boundary"] == "" {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	body := http.MaxBytesReader(nil, io.NopCloser(c.Request.BodyStream()), limit+formOverhead)
	form, err := multipart.NewReader(body, params["boundary"]).ReadForm(1 << 20)
	if err != nil {
		var max *http.MaxBytesError
		if errors.As(err, &max) {
			return nil, errx.NewWithCode(errx.FileTooLarge)
		}
		return nil, errx.NewWithCode(errx.ParamError)
	}
	return form, nil
}

func openUpload(form *multipart.Form, limit int64) (upload, error) {
	files, keys := form.File["file"], form.Value["idempotencyKey"]
	if len(form.File) != 1 || len(files) != 1 || len(keys) > 1 || files[0].Size == 0 {
		return upload{}, errx.NewWithCode(errx.ParamError)
	}
	header := files[0]
	if header.Size > limit {
		return upload{}, errx.NewWithCode(errx.FileTooLarge)
	}
	file, err := header.Open()
	if err != nil {
		return upload{}, errx.NewWithCode(errx.UploadFailed)
	}
	u := upload{file: file, header: header}
	if len(keys) == 1 {
		u.key = keys[0]
	}
	return u, nil
}
