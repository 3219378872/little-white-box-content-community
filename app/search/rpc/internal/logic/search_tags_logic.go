package logic

import (
	pb "esx/kitex_gen/search"
	"esx/pkg/errx"

	"esx/pkg/logging"
)

// 搜索标签
func (l *Logic) SearchTags(in *pb.SearchTagsReq) (*pb.SearchTagsResp, error) {
	if in == nil || in.Limit <= 0 || in.Limit > maxPageSize {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	searchKeyword, err := keyword(in.Keyword)
	if err != nil {
		return nil, err
	}
	result, err := l.svcCtx.Store.SearchTags(l.ctx, searchKeyword, in.Limit)
	if err != nil {
		l.Errorw("search tags from post index failed", logging.Field("err", err.Error()))
		return nil, storeError(err)
	}
	return &pb.SearchTagsResp{Tags: tagResults(result)}, nil
}
