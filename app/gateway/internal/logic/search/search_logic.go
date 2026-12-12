package search

import (
	"esx/app/gateway/internal/types"
	"esx/app/search/rpc/searchservice"
	"esx/pkg/errx"

	"esx/pkg/logging"
)

// Search 执行综合搜索；部分索引不可用时由搜索服务标记 Degraded 与缺失类型，网关原样透出。
func (l *Logic) Search(req *types.SearchReq) (resp *types.SearchResp, err error) {
	if req == nil || !validPage(req.Page, req.PageSize) {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	keyword, err := searchKeyword(req.Keyword)
	if err != nil {
		return nil, err
	}

	result, err := l.svcCtx.SearchService.Search(l.ctx, &searchservice.SearchReq{
		Keyword:  keyword,
		Page:     req.Page,
		PageSize: req.PageSize,
	})
	if err != nil {
		l.Errorw("SearchService.Search RPC failed", logging.Field("err", err.Error()))
		return nil, errx.FromRPCError(err)
	}
	if result == nil {
		l.Error("SearchService.Search returned a nil response")
		return nil, errx.NewWithCode(errx.SystemError)
	}

	return &types.SearchResp{
		Posts:            searchPosts(result.Posts),
		Users:            searchUsers(result.Users),
		Tags:             searchTags(result.Tags),
		Degraded:         result.Degraded,
		UnavailableTypes: append([]string(nil), result.UnavailableTypes...),
	}, nil
}
