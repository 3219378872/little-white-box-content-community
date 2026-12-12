package logic

import (
	pb "esx/kitex_gen/search"
	"esx/pkg/errx"

	"esx/pkg/logging"
)

// 获取热门搜索
func (l *Logic) GetHotSearches(in *pb.GetHotSearchesReq) (*pb.GetHotSearchesResp, error) {
	if in == nil || in.Limit <= 0 || in.Limit > maxPageSize {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	keywords, err := l.svcCtx.Store.HotSearches(l.ctx, in.Limit)
	if err != nil {
		l.Errorw("aggregate hot searches from tags failed", logging.Field("err", err.Error()))
		return nil, storeError(err)
	}
	return &pb.GetHotSearchesResp{Keywords: keywords}, nil
}
