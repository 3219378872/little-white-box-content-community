package search

import (
	"esx/app/gateway/internal/types"
	"esx/app/search/rpc/searchservice"
	"esx/pkg/errx"

	"esx/pkg/logging"
)

// SearchTags 按关键词联想标签，返回条数受 Limit 约束。
func (l *Logic) SearchTags(req *types.SearchTagsReq) (resp *types.SearchTagsResp, err error) {
	if req == nil || req.Limit <= 0 || req.Limit > maxPageSize {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	keyword, err := searchKeyword(req.Keyword)
	if err != nil {
		return nil, err
	}

	result, err := l.svcCtx.SearchService.SearchTags(l.ctx, &searchservice.SearchTagsReq{
		Keyword: keyword,
		Limit:   req.Limit,
	})
	if err != nil {
		l.Errorw("SearchService.SearchTags RPC failed", logging.Field("err", err.Error()))
		return nil, errx.FromRPCError(err)
	}
	if result == nil {
		l.Error("SearchService.SearchTags returned a nil response")
		return nil, errx.NewWithCode(errx.SystemError)
	}

	return &types.SearchTagsResp{Tags: searchTags(result.Tags)}, nil
}
