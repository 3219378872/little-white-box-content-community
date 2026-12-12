package logic

import (
	"esx/app/user/rpc/userservice"
	pb "esx/kitex_gen/search"
	"esx/pkg/errx"

	"esx/pkg/logging"
)

// 搜索用户
func (l *Logic) SearchUsers(in *pb.SearchUsersReq) (*pb.SearchUsersResp, error) {
	if in == nil || !validPage(in.Page, in.PageSize) {
		return nil, errx.NewWithCode(errx.ParamError)
	}
	searchKeyword, err := keyword(in.Keyword)
	if err != nil {
		return nil, err
	}
	if l.svcCtx.UserService == nil {
		return nil, errx.NewWithCode(errx.ServiceUnavailable)
	}
	result, err := l.svcCtx.UserService.SearchUsers(l.ctx, &userservice.SearchUsersReq{
		Keyword: searchKeyword, Page: in.Page, PageSize: in.PageSize,
	})
	if err != nil {
		l.Errorw("search users RPC failed", logging.Field("err", err.Error()))
		return nil, storeError(err)
	}
	if result == nil {
		return nil, errx.NewWithCode(errx.ServiceUnavailable)
	}
	return &pb.SearchUsersResp{Users: userResults(result.Users), Total: result.Total}, nil
}
