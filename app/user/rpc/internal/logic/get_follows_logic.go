package logic

import (
	pb "esx/kitex_gen/user"
	"esx/pkg/errx"
	"esx/pkg/logging"
	"esx/pkg/pageutil"
)

func (l *Logic) GetFollowers(in *pb.GetFollowersReq) (*pb.GetFollowersResp, error) {
	users, total, err := l.followPage(in.UserId, in.Page, in.PageSize, true)
	if err != nil {
		return nil, err
	}
	return &pb.GetFollowersResp{Users: users, Total: total}, nil
}

func (l *Logic) GetFollowing(in *pb.GetFollowingReq) (*pb.GetFollowingResp, error) {
	users, total, err := l.followPage(in.UserId, in.Page, in.PageSize, false)
	if err != nil {
		return nil, err
	}
	return &pb.GetFollowingResp{Users: users, Total: total}, nil
}

// followPage 分页和总数按同一个关系方向读取。
func (l *Logic) followPage(userID int64, page, pageSize int32, followers bool) ([]*pb.UserInfo, int64, error) {
	offset, err := pageutil.PageOffset(page, pageSize)
	if userID <= 0 || err != nil {
		return nil, 0, errx.NewWithCode(errx.ParamError)
	}
	store := l.svcCtx.UserFollowModel
	list, count, direction := store.FindFollowing, store.CountFollowing, "Following"
	if followers {
		list, count, direction = store.FindFollowers, store.CountFollowers, "Followers"
	}
	users, err := list(l.ctx, userID, offset, int64(pageSize))
	if err != nil {
		l.Errorw("UserFollowModel.Find"+direction+" failed", logging.Field("err", err.Error()))
		return nil, 0, errx.NewWithCode(errx.SystemError)
	}
	total, err := count(l.ctx, userID)
	if err != nil {
		l.Errorw("UserFollowModel.Count"+direction+" failed", logging.Field("err", err.Error()))
		return nil, 0, errx.NewWithCode(errx.SystemError)
	}
	result := make([]*pb.UserInfo, 0, len(users))
	for _, user := range users {
		result = append(result, UserProfileToUserInfo(user))
	}
	return result, total, nil
}
