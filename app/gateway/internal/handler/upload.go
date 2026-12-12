package handler

import (
	"context"
	"mime/multipart"

	"github.com/cloudwego/hertz/pkg/app"

	"esx/app/gateway/internal/handler/mediaupload"
	"esx/app/gateway/internal/logic/ads"
	"esx/app/gateway/internal/logic/image"
	media "esx/app/gateway/internal/logic/mediaupload"
	"esx/app/gateway/internal/svc"
	"esx/app/gateway/internal/types"
	"esx/pkg/cleanupx"
	"esx/pkg/httpx"
	"esx/pkg/logging"
)

type upload struct {
	file   multipart.File
	header *multipart.FileHeader
	key    string
}

// Close the file before removing its temporary form, including on RPC failure.
func multipartHandler(limit int64, send func(context.Context, *app.RequestContext, upload) (any, error)) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		defer mediaupload.Cleanup(c)
		file, header, key, err := mediaupload.Bind(c, limit)
		if err != nil {
			httpx.ErrorCtx(ctx, c, err)
			return
		}
		defer cleanupx.Close(logging.WithContext(ctx), "uploaded multipart file", file)
		resp, err := send(ctx, c, upload{file, header, key})
		respond(ctx, c, resp, err)
	}
}

func UploadImageHandler(s *svc.ServiceContext) app.HandlerFunc {
	return multipartHandler(mediaupload.ImageLimit, func(ctx context.Context, _ *app.RequestContext, u upload) (any, error) {
		// CORE-023 checks file contents, independent of the declared MIME type.
		return image.New(ctx, s).UploadImageMultipart(u.file, u.header, u.key)
	})
}

func UploadAdAssetHandler(s *svc.ServiceContext) app.HandlerFunc {
	return multipartHandler(ads.MaxAssetBytes, func(ctx context.Context, c *app.RequestContext, u upload) (any, error) {
		req := types.UploadAdAssetReq{Kind: c.Param("kind")}
		return ads.New(ctx, s).UploadAdAsset(&req, u.file, u.header.Filename, u.key)
	})
}

func UploadAudioHandler(s *svc.ServiceContext) app.HandlerFunc {
	return multipartHandler(mediaupload.AudioLimit, func(ctx context.Context, _ *app.RequestContext, u upload) (any, error) {
		return media.Upload(ctx, s, u.file, u.header.Filename, u.key, true)
	})
}

func UploadVideoHandler(s *svc.ServiceContext) app.HandlerFunc {
	return multipartHandler(mediaupload.VideoLimit, func(ctx context.Context, _ *app.RequestContext, u upload) (any, error) {
		return media.Upload(ctx, s, u.file, u.header.Filename, u.key, false)
	})
}
