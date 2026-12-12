package handler

import (
	"context"

	"github.com/cloudwego/hertz/pkg/app"

	"esx/app/gateway/internal/svc"
	"esx/pkg/httpx"
)

// Bind the request before constructing any domain logic. Method expressions
// let the compiler check the DTO types selected by the OpenAPI generator.
func bindJSON[Req, Resp, L any](
	s *svc.ServiceContext,
	newLogic func(context.Context, *svc.ServiceContext) *L,
	call func(*L, *Req) (*Resp, error),
) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		var req Req
		if err := httpx.Parse(c, &req); err != nil {
			httpx.ErrorCtx(ctx, c, err)
			return
		}
		resp, err := call(newLogic(ctx, s), &req)
		respond(ctx, c, resp, err)
	}
}

// Operations without a request type ignore the body entirely.
func noParams[Resp, L any](
	s *svc.ServiceContext,
	newLogic func(context.Context, *svc.ServiceContext) *L,
	call func(*L) (*Resp, error),
) app.HandlerFunc {
	return func(ctx context.Context, c *app.RequestContext) {
		resp, err := call(newLogic(ctx, s))
		respond(ctx, c, resp, err)
	}
}

func respond(ctx context.Context, c *app.RequestContext, resp any, err error) {
	if err != nil {
		httpx.ErrorCtx(ctx, c, err)
		return
	}
	httpx.OkJsonCtx(ctx, c, resp)
}
